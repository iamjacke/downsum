package storage

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/Jacke/downsum/internal/config"
	"github.com/qdrant/go-client/qdrant"
	"go.uber.org/zap"
)

// QdrantStore implements VectorStore interface using Qdrant
type QdrantStore struct {
	client     *qdrant.Client
	collection string
	dimensions uint64
	logger     *zap.Logger
}

// NewQdrantStore creates a new Qdrant vector store
func NewQdrantStore(cfg config.QdrantConfig, dimensions int, logger *zap.Logger) (*QdrantStore, error) {
	if cfg.Host == "" {
		cfg.Host = "localhost"
	}

	if cfg.Port == 0 {
		cfg.Port = 6334 // Default gRPC port
	}

	if cfg.Collection == "" {
		cfg.Collection = "subtitle_chunks"
	}

	clientConfig := &qdrant.Config{
		Host: cfg.Host,
		Port: cfg.Port,
	}

	// Add API key if provided (for Qdrant Cloud)
	if cfg.APIKey != "" {
		clientConfig.APIKey = cfg.APIKey
	}

	client, err := qdrant.NewClient(clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Qdrant client: %w", err)
	}

	store := &QdrantStore{
		client:     client,
		collection: cfg.Collection,
		dimensions: uint64(dimensions),
		logger:     logger,
	}

	return store, nil
}

// Initialize creates the collection if it doesn't exist
func (s *QdrantStore) Initialize(ctx context.Context) error {
	// Check if collection exists
	collections, err := s.client.ListCollections(ctx)
	if err != nil {
		return fmt.Errorf("failed to list collections: %w", err)
	}

	// Check if our collection exists
	for _, col := range collections {
		if col == s.collection {
			s.logger.Info("collection already exists", zap.String("collection", s.collection))
			return nil
		}
	}

	// Create collection
	err = s.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: s.collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     s.dimensions,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("failed to create collection: %w", err)
	}

	// Create payload indexes for common filter fields
	indexes := []string{"subtitle_id", "chunk_index", "speaker"}
	for _, field := range indexes {
		_, err = s.client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
			CollectionName: s.collection,
			FieldName:      field,
			FieldType:      qdrant.FieldType_FieldTypeKeyword.Enum(),
		})
		if err != nil {
			s.logger.Warn("failed to create index", zap.String("field", field), zap.Error(err))
		}
	}

	s.logger.Info("collection created", zap.String("collection", s.collection))

	return nil
}

// Upsert stores or updates a single vector
func (s *QdrantStore) Upsert(ctx context.Context, item VectorItem) error {
	return s.BatchUpsert(ctx, []VectorItem{item})
}

// BatchUpsert stores or updates multiple vectors
func (s *QdrantStore) BatchUpsert(ctx context.Context, items []VectorItem) error {
	if len(items) == 0 {
		return nil
	}

	points := make([]*qdrant.PointStruct, len(items))
	for i, item := range items {
		// Sanitize string metadata values to prevent NewValueMap panic on invalid UTF-8
		for k, v := range item.Metadata {
			if s, ok := v.(string); ok && !utf8.ValidString(s) {
				item.Metadata[k] = string([]rune(s)) // strips invalid bytes via rune conversion
			}
		}

		payload := qdrant.NewValueMap(item.Metadata)

		points[i] = &qdrant.PointStruct{
			Id:      qdrant.NewID(item.ID),
			Vectors: qdrant.NewVectors(item.Vector...),
			Payload: payload,
		}
	}

	_, err := s.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: s.collection,
		Points:         points,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert points: %w", err)
	}

	s.logger.Debug("upserted points", zap.Int("count", len(items)))

	return nil
}

// Delete removes a vector by ID
func (s *QdrantStore) Delete(ctx context.Context, id string) error {
	_, err := s.client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: s.collection,
		Points: &qdrant.PointsSelector{
			PointsSelectorOneOf: &qdrant.PointsSelector_Points{
				Points: &qdrant.PointsIdsList{
					Ids: []*qdrant.PointId{qdrant.NewID(id)},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete point: %w", err)
	}

	return nil
}

// DeleteByFilter removes vectors matching a filter
func (s *QdrantStore) DeleteByFilter(ctx context.Context, filter map[string]interface{}) error {
	qdrantFilter := s.buildFilter(filter)
	if qdrantFilter == nil {
		return fmt.Errorf("filter is required for delete by filter")
	}

	_, err := s.client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: s.collection,
		Points: &qdrant.PointsSelector{
			PointsSelectorOneOf: &qdrant.PointsSelector_Filter{
				Filter: qdrantFilter,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete by filter: %w", err)
	}

	return nil
}

// Search performs a similarity search
func (s *QdrantStore) Search(ctx context.Context, query []float32, topK int, filter map[string]interface{}) ([]SearchResult, error) {
	if topK <= 0 {
		topK = 10
	}

	queryPoints := &qdrant.QueryPoints{
		CollectionName: s.collection,
		Query:          qdrant.NewQuery(query...),
		Limit:          qdrant.PtrOf(uint64(topK)),
		WithPayload:    qdrant.NewWithPayload(true),
	}

	// Add filter if provided
	if len(filter) > 0 {
		queryPoints.Filter = s.buildFilter(filter)
	}

	results, err := s.client.Query(ctx, queryPoints)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	searchResults := make([]SearchResult, len(results))
	for i, point := range results {
		metadata := make(map[string]interface{})

		if point.Payload != nil {
			for key, value := range point.Payload {
				metadata[key] = s.valueToInterface(value)
			}
		}

		searchResults[i] = SearchResult{
			ID:       s.pointIDToString(point.Id),
			Score:    point.Score,
			Metadata: metadata,
		}
	}

	return searchResults, nil
}

// SearchWithShouldFilter performs similarity search with an OR (Should) filter.
//
// The baseFilter is applied as Must conditions. The shouldKey/shouldValues pair
// creates a nested OR block (Should) so that results must match the base
// conditions AND at least one of the shouldValues for shouldKey.
func (s *QdrantStore) SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
	baseFilter map[string]interface{}, shouldKey string, shouldValues []string) ([]SearchResult, error) {
	if topK <= 0 {
		topK = 10
	}

	queryPoints := &qdrant.QueryPoints{
		CollectionName: s.collection,
		Query:          qdrant.NewQuery(query...),
		Limit:          qdrant.PtrOf(uint64(topK)),
		WithPayload:    qdrant.NewWithPayload(true),
	}

	// Build Must conditions from baseFilter.
	mustConditions := make([]*qdrant.Condition, 0, len(baseFilter)+1)
	for key, value := range baseFilter {
		switch v := value.(type) {
		case string:
			mustConditions = append(mustConditions, qdrant.NewMatch(key, v))
		case int:
			mustConditions = append(mustConditions, qdrant.NewMatchInt(key, int64(v)))
		case int64:
			mustConditions = append(mustConditions, qdrant.NewMatchInt(key, v))
		case float64:
			mustConditions = append(mustConditions, qdrant.NewMatchInt(key, int64(v)))
		case bool:
			mustConditions = append(mustConditions, qdrant.NewMatchBool(key, v))
		}
	}

	// Build Should conditions (OR) for the given key and append as a nested
	// filter inside Must so that the overall query reads:
	//   Must(base conditions) AND Must(OR(shouldValues))
	if len(shouldValues) > 0 {
		shouldConditions := make([]*qdrant.Condition, len(shouldValues))
		for i, val := range shouldValues {
			shouldConditions[i] = qdrant.NewMatch(shouldKey, val)
		}

		mustConditions = append(mustConditions, &qdrant.Condition{
			ConditionOneOf: &qdrant.Condition_Filter{
				Filter: &qdrant.Filter{
					Should: shouldConditions,
				},
			},
		})
	}

	queryPoints.Filter = &qdrant.Filter{
		Must: mustConditions,
	}

	results, err := s.client.Query(ctx, queryPoints)
	if err != nil {
		return nil, fmt.Errorf("failed to search with should filter: %w", err)
	}

	searchResults := make([]SearchResult, len(results))
	for i, point := range results {
		metadata := make(map[string]interface{})

		if point.Payload != nil {
			for key, value := range point.Payload {
				metadata[key] = s.valueToInterface(value)
			}
		}

		searchResults[i] = SearchResult{
			ID:       s.pointIDToString(point.Id),
			Score:    point.Score,
			Metadata: metadata,
		}
	}

	return searchResults, nil
}

// Get retrieves a vector by ID
func (s *QdrantStore) Get(ctx context.Context, id string) (*VectorItem, error) {
	points, err := s.client.Get(ctx, &qdrant.GetPoints{
		CollectionName: s.collection,
		Ids:            []*qdrant.PointId{qdrant.NewID(id)},
		WithPayload:    qdrant.NewWithPayload(true),
		WithVectors:    qdrant.NewWithVectors(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get point: %w", err)
	}

	if len(points) == 0 {
		return nil, nil // Not found
	}

	point := points[0]
	metadata := make(map[string]interface{})

	if point.Payload != nil {
		for key, value := range point.Payload {
			metadata[key] = s.valueToInterface(value)
		}
	}

	var vector []float32

	if point.Vectors != nil {
		if v := point.Vectors.GetVector(); v != nil {
			vector = v.Data //nolint:staticcheck // deprecated in points.proto but no migration path yet
		}
	}

	return &VectorItem{
		ID:       s.pointIDToString(point.Id),
		Vector:   vector,
		Metadata: metadata,
	}, nil
}

// Close closes the connection to Qdrant
func (s *QdrantStore) Close() error {
	return s.client.Close()
}

// buildFilter converts a map filter to Qdrant filter
func (s *QdrantStore) buildFilter(filter map[string]interface{}) *qdrant.Filter {
	if len(filter) == 0 {
		return nil
	}

	conditions := make([]*qdrant.Condition, 0, len(filter))
	for key, value := range filter {
		switch v := value.(type) {
		case string:
			conditions = append(conditions, qdrant.NewMatch(key, v))
		case int:
			conditions = append(conditions, qdrant.NewMatchInt(key, int64(v)))
		case int64:
			conditions = append(conditions, qdrant.NewMatchInt(key, v))
		case float64:
			// For numeric range, you'd need different handling
			conditions = append(conditions, qdrant.NewMatchInt(key, int64(v)))
		case bool:
			conditions = append(conditions, qdrant.NewMatchBool(key, v))
		}
	}

	if len(conditions) == 0 {
		return nil
	}

	return &qdrant.Filter{
		Must: conditions,
	}
}

// pointIDToString converts a Qdrant point ID to string
func (s *QdrantStore) pointIDToString(id *qdrant.PointId) string {
	if id == nil {
		return ""
	}

	if uuid := id.GetUuid(); uuid != "" {
		return uuid
	}

	if num := id.GetNum(); num != 0 {
		return fmt.Sprintf("%d", num)
	}

	return ""
}

// valueToInterface converts Qdrant value to Go interface
func (s *QdrantStore) valueToInterface(value *qdrant.Value) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.Kind.(type) {
	case *qdrant.Value_StringValue:
		return v.StringValue
	case *qdrant.Value_IntegerValue:
		return v.IntegerValue
	case *qdrant.Value_DoubleValue:
		return v.DoubleValue
	case *qdrant.Value_BoolValue:
		return v.BoolValue
	case *qdrant.Value_ListValue:
		if v.ListValue != nil {
			list := make([]interface{}, len(v.ListValue.Values))
			for i, item := range v.ListValue.Values {
				list[i] = s.valueToInterface(item)
			}

			return list
		}
	case *qdrant.Value_StructValue:
		if v.StructValue != nil {
			m := make(map[string]interface{})
			for k, val := range v.StructValue.Fields {
				m[k] = s.valueToInterface(val)
			}

			return m
		}
	}

	return nil
}
