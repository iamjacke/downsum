package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Jacke/downsub/config"
	"github.com/Jacke/downsub/internal/db"
	appmiddleware "github.com/Jacke/downsub/internal/middleware"
	"github.com/Jacke/downsub/internal/models"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/service"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	i18nerr "github.com/Jacke/downsub/internal/i18n"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/jmoiron/sqlx"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/sashabaranov/go-openai"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

var (
	s3Client *s3.Client
	repo     *repository.SubtitleRepository
	mu       sync.Mutex
)

// Config holds the application configuration
type Config struct {
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	// ... other config fields ...
}

// SubtitleState represents the possible states of subtitle processing
type SubtitleState string

const (
	StateUnknown     SubtitleState = "unknown"
	StateDownloading SubtitleState = "downloading"
	StateSummarizing SubtitleState = "summarizing"
	StateCompleted   SubtitleState = "completed"
	StateError       SubtitleState = "error"
)

// SubtitleProgress represents progress within a specific state
type SubtitleProgress struct {
	State     SubtitleState `json:"state"`
	Progress  uint8         `json:"progress"`
	Error     string        `json:"error,omitempty"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// SubtitleStateManager handles state transitions and progress tracking
type SubtitleStateManager struct {
	states sync.Map // map[string]SubtitleProgress
}

// NewSubtitleStateManager creates a new state manager
func NewSubtitleStateManager() *SubtitleStateManager {
	return &SubtitleStateManager{}
}

// SetState sets the state and progress for a video
func (m *SubtitleStateManager) SetState(videoID string, state SubtitleState, progress uint8, err error) {
	if progress > 100 {
		progress = 100
	}

	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}

	m.states.Store(videoID, SubtitleProgress{
		State:     state,
		Progress:  progress,
		Error:     errMsg,
		UpdatedAt: time.Now(),
	})
}

// GetState returns the current state and progress for a video
func (m *SubtitleStateManager) GetState(videoID string) SubtitleProgress {
	if v, ok := m.states.Load(videoID); ok {
		return v.(SubtitleProgress)
	}
	return SubtitleProgress{
		State:     StateUnknown,
		Progress:  0,
		UpdatedAt: time.Now(),
	}
}

// UpdateProgress updates only the progress for a video
func (m *SubtitleStateManager) UpdateProgress(videoID string, progress uint8) {
	if v, ok := m.states.Load(videoID); ok {
		current := v.(SubtitleProgress)
		m.SetState(videoID, current.State, progress, nil)
	}
}

// ValidateStateTransition checks if a state transition is valid
func (m *SubtitleStateManager) ValidateStateTransition(from, to SubtitleState) bool {
	validTransitions := map[SubtitleState][]SubtitleState{
		StateUnknown:     {StateDownloading, StateError},
		StateDownloading: {StateSummarizing, StateError},
		StateSummarizing: {StateCompleted, StateError},
		StateCompleted:   {StateError},
		StateError:       {StateDownloading},
	}

	if allowed, ok := validTransitions[from]; ok {
		for _, state := range allowed {
			if state == to {
				return true
			}
		}
	}
	return false
}

var stateManager = NewSubtitleStateManager()

// Update the SetSubtitleStatus function to use the new state manager
func SetSubtitleStatus(videoID string, state SubtitleState, progress uint8) {
	stateManager.SetState(videoID, state, progress, nil)
}

// GetSubtitleStatus returns the current state and progress for a video
func GetSubtitleStatus(s service.SubtitleServiceInterface, videoID string) models.SubtitleProcessingStatus {
	state := stateManager.GetState(videoID)
	if state.State == StateUnknown && s.HasSubtitles(context.Background(), videoID) {
		return models.SubtitleProcessingStatus{
			BaseStatus: models.BaseStatus{
				Type:      models.StatusTypeCompleted,
				Progress:  100,
				UpdatedAt: time.Now(),
			},
			VideoID: videoID,
		}
	}
	return models.SubtitleProcessingStatus{
		BaseStatus: models.BaseStatus{
			Type:      models.StatusType(state.State),
			Progress:  state.Progress,
			UpdatedAt: time.Now(),
		},
		VideoID: videoID,
	}
}

// Только обновить прогресс, не меняя статус
func UpdateSubtitleProgress(s service.SubtitleServiceInterface, videoID string, progress uint8) {
	state := stateManager.GetState(videoID)
	stateManager.SetState(videoID, state.State, progress, nil)
}

// Translation map for error messages
var errorTranslations = map[string]map[string]string{
	"bad_request": {
		"en": "Bad request",
		"ru": "Некорректный запрос",
		"es": "Solicitud incorrecta",
	},
	"internal_error": {
		"en": "Internal server error",
		"ru": "Внутренняя ошибка сервера",
		"es": "Error interno del servidor",
	},
}

func translateError(key, lang string) string {
	if m, ok := errorTranslations[key]; ok {
		if msg, ok := m[lang]; ok {
			return msg
		}
	}
	return key
}

// Хелпер для JSON-ответа с локализацией ошибок через i18n
func respondJSONWithLang(w http.ResponseWriter, code int, payload interface{}, localizer *i18n.Localizer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if m, ok := payload.(map[string]string); ok {
		if errMsg, exists := m["error"]; exists {
			m["error"] = localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: errMsg})
		}
	}
	_ = json.NewEncoder(w).Encode(payload)
}

// Старый respondJSON для обратной совместимости
func respondJSON(w http.ResponseWriter, code int, payload interface{}) {
	respondJSONWithLang(w, code, payload, nil)
}

// Хелпер для текстового ответа
func respondText(w http.ResponseWriter, code int, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)
	_, _ = w.Write(data)
}

// Middleware для логирования
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// Middleware для обработки ошибок (заглушка, можно расширить)
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic: %v\n%s", err, debug.Stack())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// App holds the application dependencies
type App struct {
	Config             *config.Config
	Logger             *zap.Logger
	DB                 *sql.DB
	Router             *chi.Mux
	UserRepo           models.UserRepository
	UserSvc            models.UserService
	UserSettingsRepo   models.UserSettingsRepository
	UserSettingsSvc    models.UserSettingsService
	AuthConfig         *appmiddleware.AuthConfig
	SubtitleSvc        service.SubtitleServiceInterface
	SubtitleContentSvc service.SubtitleContentServiceInterface
	StateManager       service.StateManagerInterface
	StatusService      *service.StatusService
	Pool               worker.PoolInterface
	I18nBundle         *i18n.Bundle
	SummaryService     service.SummaryServiceInterface
}

// NewApp создает новый экземпляр App
func NewApp(logger *zap.Logger, subtitleSvc service.SubtitleServiceInterface, stateManager service.StateManagerInterface, pool worker.PoolInterface, i18nBundle *i18n.Bundle, summaryService service.SummaryServiceInterface) *App {
	return &App{
		Logger:         logger,
		SubtitleSvc:    subtitleSvc,
		StateManager:   stateManager,
		Pool:           pool,
		I18nBundle:     i18nBundle,
		SummaryService: summaryService,
	}
}

// Методы App для обработчиков
func (a *App) statusHandler(w http.ResponseWriter, r *http.Request) {
	localizer := i18n.NewLocalizer(a.I18nBundle, appmiddleware.GetLang(r.Context()))
	videoID := chi.URLParam(r, "id")
	status := a.StateManager.GetState(videoID)
	respondJSONWithLang(w, http.StatusOK, status, localizer)
}

func (a *App) fetchHandler(w http.ResponseWriter, r *http.Request) {
	localizer := i18n.NewLocalizer(a.I18nBundle, appmiddleware.GetLang(r.Context()))
	var req struct {
		VideoID string `json:"video_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSONWithLang(w, http.StatusBadRequest, map[string]string{"error": "BadRequest"}, localizer)
		return
	}
	err := validation.ValidateStruct(&req,
		validation.Field(&req.VideoID, validation.Required, validation.Length(5, 64)),
	)
	if err != nil {
		respondJSONWithLang(w, http.StatusBadRequest, map[string]string{"error": "BadRequest"}, localizer)
		return
	}
	task := worker.NewFetchTask(req.VideoID)
	if err := a.Pool.SubmitTask(task); err != nil {
		respondJSONWithLang(w, http.StatusInternalServerError, map[string]string{"error": "InternalError"}, localizer)
		return
	}
	respondJSONWithLang(w, http.StatusAccepted, map[string]interface{}{
		"message": localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: "TaskSubmitted"}),
		"task_id": task.ID,
	}, localizer)
}

func (a *App) getHandler(w http.ResponseWriter, r *http.Request) {
	localizer := i18n.NewLocalizer(a.I18nBundle, appmiddleware.GetLang(r.Context()))
	videoID := chi.URLParam(r, "id")
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "srt"
	}
	subtitle, err := a.SubtitleContentSvc.GetSubtitleContent(videoID, format)
	if err != nil || subtitle == nil {
		respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": "FileNotFound"}, localizer)
		return
	}
	respondText(w, http.StatusOK, "text/plain", subtitle)
}

func (a *App) deleteHandler(w http.ResponseWriter, r *http.Request) {
	localizer := i18n.NewLocalizer(a.I18nBundle, appmiddleware.GetLang(r.Context()))
	videoID := chi.URLParam(r, "id")
	if err := a.SubtitleContentSvc.DeleteSubtitleContent(videoID); err != nil {
		respondJSONWithLang(w, http.StatusInternalServerError, map[string]string{"error": "InternalError"}, localizer)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func listHandler(sv service.SubtitleServiceInterface, bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		subtitles, err := sv.GetSubtitles(r.Context())
		if err != nil {
			// Get logger from context
			logger := r.Context().Value("logger").(*zap.Logger)
			if logger == nil {
				logger = zap.L()
			}

			// Log detailed error in DEV mode
			if os.Getenv("ENV") == "DEV" {
				logger.Error("Failed to list subtitles",
					zap.Error(err),
					zap.String("path", r.URL.Path),
					zap.String("method", r.Method),
					zap.String("remote_addr", r.RemoteAddr),
				)
			}

			respondJSONWithLang(w, http.StatusInternalServerError, map[string]string{
				"error":   "FailedToListSubtitles",
				"details": err.Error(),
			}, localizer)
			return
		}
		respondJSONWithLang(w, http.StatusOK, subtitles, localizer)
	}
}

func viewSubtitleHandler(bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		videoID := chi.URLParam(r, "videoId")
		format := chi.URLParam(r, "format")
		filePath := filepath.Join(storage.GetStoragePath(), videoID, fmt.Sprintf("subtitle.%s", format))

		data, err := os.ReadFile(filePath)
		if err != nil {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileNotFound")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		if len(data) == 0 {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileEmpty")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		respondText(w, http.StatusOK, "text/plain", data)
	}
}

func getVideoSummaryHandler(bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		videoID := chi.URLParam(r, "videoId")
		summaryPath := filepath.Join(storage.GetStoragePath(), videoID, "summary_common.txt")

		data, err := os.ReadFile(summaryPath)
		if err != nil {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileNotFound")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		if len(data) == 0 {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileEmpty")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		summary := string(data)
		respondJSONWithLang(w, http.StatusOK, map[string]interface{}{
			"video_id": videoID,
			"summary":  &summary,
		}, localizer)
	}
}

func metadataHandler(bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		videoID := chi.URLParam(r, "videoId")
		filePath := filepath.Join(storage.GetStoragePath(), videoID, "metadata.json")

		data, err := os.ReadFile(filePath)
		if err != nil {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileNotFound")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		if len(data) == 0 {
			errorMsg := i18nerr.GetErrorMessage(appmiddleware.GetLang(r.Context()), "FileEmpty")
			respondJSONWithLang(w, http.StatusNotFound, map[string]string{"error": errorMsg}, localizer)
			return
		}

		respondText(w, http.StatusOK, "application/json", data)
	}
}

func initOpenAIClient() *openai.Client {
	return openai.NewClient(os.Getenv("OPENAI_API_KEY"))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func adminListHandler(s service.SubtitleServiceInterface, bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		subtitles, err := s.GetSubtitles(r.Context())
		if err != nil {
			respondJSONWithLang(w, http.StatusInternalServerError, map[string]string{"error": "FailedToListSubtitles"}, localizer)
			return
		}
		respondJSONWithLang(w, http.StatusOK, subtitles, localizer)
	}
}

func adminSummarizeHandler(s service.SubtitleServiceInterface, pool *worker.Pool, maxRetries int, bundle *i18n.Bundle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		localizer := i18n.NewLocalizer(bundle, appmiddleware.GetLang(r.Context()))
		videoID := chi.URLParam(r, "videoId")
		err := pool.SubmitTask(&worker.Task{
			ID:         fmt.Sprintf("summary_%s", videoID),
			Type:       "summary",
			Data:       map[string]interface{}{"videoID": videoID},
			Priority:   worker.PriorityNormal,
			MaxRetries: maxRetries,
		})
		if err != nil {
			respondJSONWithLang(w, http.StatusInternalServerError, map[string]string{"error": "FailedToSubmitSummaryTask"}, localizer)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}
}

// Обновляем setupRouter для использования App и middleware
func (app *App) setupRouter() *chi.Mux {
	r := chi.NewRouter()

	// Add middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Add logger to context
			ctx := context.WithValue(r.Context(), "logger", app.Logger)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(appmiddleware.ErrorHandlerMiddleware(app.Logger))
	r.Use(appmiddleware.CORSMiddleware(appmiddleware.DefaultCORSConfig()))
	r.Use(appmiddleware.RequestID())
	r.Use(app.AuthConfig.AuthMiddleware())

	// Add custom request logging middleware in DEV mode
	if os.Getenv("ENV") == "DEV" {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				start := time.Now()
				ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

				defer func() {
					app.Logger.Info("Request completed",
						zap.String("method", r.Method),
						zap.String("path", r.URL.Path),
						zap.String("remote_addr", r.RemoteAddr),
						zap.Int("status", ww.Status()),
						zap.Int("bytes", ww.BytesWritten()),
						zap.Duration("duration", time.Since(start)),
						zap.String("user_agent", r.UserAgent()),
					)
				}()

				next.ServeHTTP(ww, r)
			})
		})
	}

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes
		r.Get("/", app.statusHandler)
		r.Post("/fetch", app.fetchHandler)
		r.Get("/subtitle/{videoID}", app.getHandler)
		r.Delete("/subtitle/{videoID}", app.deleteHandler)
		r.Get("/list", listHandler(app.SubtitleSvc, app.I18nBundle))
		r.Get("/view/{videoID}", viewSubtitleHandler(app.I18nBundle))
		r.Get("/summary/{videoID}", getVideoSummaryHandler(app.I18nBundle))
		r.Get("/metadata/{videoID}", metadataHandler(app.I18nBundle))

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(app.AuthConfig.RequireAuth())
			r.Get("/admin/list", adminListHandler(app.SubtitleSvc, app.I18nBundle))

			// Type assert the pool
			pool, ok := app.Pool.(*worker.Pool)
			if !ok {
				app.Logger.Error("Failed to type assert Pool")
				return
			}
			r.Post("/admin/summarize/{videoID}", adminSummarizeHandler(app.SubtitleSvc, pool, 3, app.I18nBundle))
		})
	})

	return r
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", config.AppConfig.Database.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Run migrations
	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	// Create migrations table if it doesn't exist
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get list of applied migrations
	rows, err := db.Query("SELECT name FROM migrations")
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("failed to scan migration name: %w", err)
		}
		applied[name] = true
	}

	// Read migration files
	files, err := os.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Sort files by name to ensure correct order
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	// Apply migrations
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		if applied[file.Name()] {
			continue
		}

		// Read migration file
		content, err := os.ReadFile(filepath.Join("migrations", file.Name()))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file.Name(), err)
		}

		// Split into up and down migrations
		parts := strings.Split(string(content), "-- +goose Down")
		if len(parts) != 2 {
			return fmt.Errorf("invalid migration file %s: missing -- +goose Down separator", file.Name())
		}

		// Extract up migration
		upMigration := strings.TrimSpace(strings.TrimPrefix(parts[0], "-- +goose Up"))

		// Start transaction
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for %s: %w", file.Name(), err)
		}

		// Execute migration
		if _, err := tx.Exec(upMigration); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
		}

		// Record migration
		if _, err := tx.Exec("INSERT INTO migrations (name) VALUES (?)", file.Name()); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", file.Name(), err)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", file.Name(), err)
		}
	}

	return nil
}

func initI18n() *i18n.Bundle {
	b := i18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	languages := []string{"en", "ru", "es"}
	for _, lang := range languages {
		b.MustLoadMessageFile(fmt.Sprintf("active.%s.yaml", lang))
	}
	return b
}

func main() {
	// Initialize logger based on environment
	var logConfig zap.Config
	if os.Getenv("ENV") == "PROD" {
		logConfig = zap.NewProductionConfig()
	} else {
		logConfig = zap.NewDevelopmentConfig()
		logConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		// Enable more verbose logging in DEV mode
		logConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		logConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		logConfig.EncoderConfig.EncodeDuration = zapcore.StringDurationEncoder
	}

	logger, err := logConfig.Build()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Initialize database
	dbConn, err := initDB()
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer dbConn.Close()

	// Convert *sql.DB to *sqlx.DB
	sqlxDB := sqlx.NewDb(dbConn, "sqlite3")

	// Initialize storage
	localStorage := storage.NewLocalStorage(storage.GetStoragePath())

	// Initialize OpenAI client
	openAIClient := initOpenAIClient()

	// Initialize repositories
	queries := db.New(sqlxDB)
	subtitleRepo := repository.NewSubtitleRepository(sqlxDB)
	summaryRepo := repository.NewSummaryRepository(sqlxDB)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries)

	// Initialize services
	subtitleService := service.NewSubtitleService(
		subtitleRepo,
		summaryRepo,
		promptTemplateRepo,
		localStorage,
		logger,
	)

	summaryService := service.NewSummaryService(
		summaryRepo,
		subtitleRepo,
		promptTemplateRepo,
		localStorage,
		openAIClient,
		logger,
		cfg.Prompt.DefaultTemplate,
	)

	// Initialize state manager
	stateManager := service.NewSubtitleStateManager()

	// Initialize worker pool
	pool := worker.NewPool(logger, cfg.Worker.PoolSize)
	pool.Start()
	defer pool.GracefulStop()

	// Initialize i18n bundle
	i18nBundle := initI18n()

	// Initialize application
	app := NewApp(
		logger,
		subtitleService,
		stateManager,
		pool,
		i18nBundle,
		summaryService,
	)

	// Initialize router
	router := app.setupRouter()

	// Start server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	// Channel to listen for errors coming from the server
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("Starting server", zap.Int("port", cfg.Server.Port))
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for an interrupt or terminate signal from the OS
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Blocking main and waiting for shutdown
	select {
	case err := <-serverErrors:
		logger.Error("Server error", zap.Error(err))

	case sig := <-shutdown:
		logger.Info("Start shutdown", zap.String("signal", sig.String()))

		// Give outstanding requests a deadline for completion
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		// Asking listener to shut down and shed load
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("Graceful shutdown did not complete", zap.Error(err))
			if err := server.Close(); err != nil {
				logger.Error("Could not stop server", zap.Error(err))
			}
		}
	}
}
