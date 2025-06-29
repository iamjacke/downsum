package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	config "github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/summarizer"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

var (
	SubtitleFiles = []string{"subtitle.txt", "subtitle.srt", "metadata.json"}
)

// Setup runs the migration logic:
// 1. Scans local storage folders
// 2. Lists all S3 objects and groups them by videoID
// 3. Downloads missing or outdated local files from S3
// 4. Updates local metadata and saves to SQLite
func Setup(s3Client *s3.Client, forceUpdate bool, openaiClient *openai.Client, cfg *config.Config) error {
	bucket := cfg.S3.Bucket
	log.Printf("📦 Running metadata migration... %s", bucket)

	localDirs := scanLocalStorage(cfg)
	existingObjects := fetchS3Objects(s3Client, bucket)
	videoMap := groupByVideoID(existingObjects)

	// Создаем подключение к базе и репозиторий заранее
	dbConn, err := sql.Open("sqlite3", cfg.Database.Path)
	if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return err
	}
	defer dbConn.Close()
	sqlxDB := sqlx.NewDb(dbConn, "sqlite3")
	subtitleRepo := repository.NewSQLiteSubtitleRepository(sqlxDB)

	// Initialize services
	storageSvc := storage.NewStorageService(zap.NewNop())
	metadataSvc := service.NewMetadataService(zap.NewNop(), storageSvc)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeouts.Storage)
	defer cancel()

	// Download missing videos from S3
	if err := downloadMissingVideos(s3Client, bucket, videoMap, localDirs, forceUpdate, cfg); err != nil {
		return fmt.Errorf("failed to download videos: %w", err)
	}

	// Sync metadata
	if err := syncMetadata(ctx, subtitleRepo, metadataSvc, false); err != nil {
		log.Printf("❌ Ошибка при синхронизации метаданных: %v", err)
	}

	// Run summarization in background with error handling
	go func() {
		logger, _ := zap.NewDevelopment()
		storageSvc := storage.NewStorageService(
			logger,
		)

		summaryRepo := repository.NewSummaryRepository(sqlxDB)
		promptTemplateRepo := repository.NewPromptTemplateRepository(sqlxDB)

		var summarySvc service.SummaryServiceInterface = service.NewSummaryService(
			summaryRepo,
			subtitleRepo,
			promptTemplateRepo,
			storageSvc,
			openaiClient,
			logger,
			cfg.Prompt.DefaultTemplate,
			service.NewStatusService(logger, storageSvc),
			&http.Client{},
			"",
			"",
		)

		if err := summarizer.SummarizeSubtitlesFromStorage(openaiClient, getStoragePath(cfg), 200, cfg, summarySvc); err != nil {
			log.Printf("Error during summarization: %v", err)
		}
	}()

	return nil
}

// scanLocalStorage builds a set of local video folders in ./storage
func scanLocalStorage(cfg *config.Config) map[string]bool {
	localDirs := map[string]bool{}
	_ = filepath.WalkDir(getStoragePath(cfg), func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == getStoragePath(cfg) || !d.IsDir() {
			return nil
		}
		localDirs[filepath.Base(path)] = true
		return nil
	})
	return localDirs
}

func getStoragePath(cfg *config.Config) string {
	return cfg.Storage.Path
}

// fetchS3Objects retrieves all keys from the S3 bucket
func fetchS3Objects(s3Client *s3.Client, bucket string) map[string]bool {
	existingObjects, err := listObjectsMap(s3Client, bucket, "")
	if err != nil {
		log.Printf("❌ Ошибка при получении всех объектов S3: %v %s", err, bucket)
		return nil
	}
	return existingObjects
}

// groupByVideoID maps S3 keys to video IDs
func groupByVideoID(objects map[string]bool) map[string][]string {
	videoMap := make(map[string][]string)
	for key := range objects {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) == 2 {
			videoMap[parts[0]] = append(videoMap[parts[0]], parts[1])
		}
	}
	return videoMap
}

// downloadMissingVideos pulls video folders from S3 into ./storage if missing or forced
func downloadMissingVideos(
	s3Client *s3.Client,
	bucket string,
	videoMap map[string][]string,
	localDirs map[string]bool,
	forceUpdate bool,
	cfg *config.Config,
) error {
	const maxWorkers = 8 // ограничиваем количество параллельных задач
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var errors []error
	var mu sync.Mutex

	for videoID, files := range videoMap {
		localPath := filepath.Join(getStoragePath(cfg), videoID)
		_, err := os.Stat(localPath)
		if os.IsNotExist(err) || forceUpdate {
			log.Printf("⬇️ Загрузка %s из S3...", videoID)
			if err := os.MkdirAll(localPath, os.ModePerm); err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("failed to create directory %s: %w", localPath, err))
				mu.Unlock()
				continue
			}

			for _, file := range files {
				wg.Add(1)
				sem <- struct{}{} // блокируем если воркеров много
				go func(videoID, file, localPath string) {
					defer wg.Done()
					defer func() { <-sem }()

					ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeouts.Download)
					defer cancel()

					key := fmt.Sprintf("%s/%s", videoID, file)
					outPath := filepath.Join(localPath, file)

					select {
					case <-ctx.Done():
						mu.Lock()
						errors = append(errors, fmt.Errorf("timeout downloading %s", key))
						mu.Unlock()
						return
					default:
					}

					resp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
						Bucket: aws.String(bucket),
						Key:    aws.String(key),
					})
					if err != nil {
						mu.Lock()
						errors = append(errors, fmt.Errorf("failed to download %s: %w", key, err))
						mu.Unlock()
						return
					}
					defer resp.Body.Close()

					data, err := io.ReadAll(resp.Body)
					if err != nil {
						mu.Lock()
						errors = append(errors, fmt.Errorf("error reading data %s: %w", key, err))
						mu.Unlock()
						return
					}

					if err := os.WriteFile(outPath, data, 0o644); err != nil {
						mu.Lock()
						errors = append(errors, fmt.Errorf("error writing file %s: %w", outPath, err))
						mu.Unlock()
						return
					}
					log.Printf("✅ Скачан: %s", outPath)
				}(videoID, file, localPath)
			}
		}
	}
	wg.Wait()

	if len(errors) > 0 {
		return fmt.Errorf("encountered %d errors during download: %v", len(errors), errors)
	}
	return nil
}

// syncMetadata loads metadata from local storage, converts and saves to DB
func syncMetadata(
	ctx context.Context,
	repo model.SubtitleRepository,
	metadataSvc *service.MetadataService,
	forceUpdate bool,
) error {
	// Get all subtitles from the database
	subtitles, err := repo.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get subtitles: %w", err)
	}

	// Create a channel to receive results
	metaChan := make(chan struct {
		subtitle *model.Subtitle
		err      error
	})

	// Process each subtitle
	for _, sub := range subtitles {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Use a separate goroutine for each subtitle
			go func(s *model.Subtitle) {
				// Create a new context with timeout for each subtitle
				subCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()

				// Fetch and save metadata
				meta, err := metadataSvc.FetchAndSaveMetadata(subCtx, s.VideoID, forceUpdate)
				if err != nil {
					metaChan <- struct {
						subtitle *model.Subtitle
						err      error
					}{nil, fmt.Errorf("failed to fetch metadata for %s: %w", s.VideoID, err)}
					return
				}

				// Update subtitle with new metadata
				s.Title = meta.Title
				s.Author = meta.Author
				s.AuthorURL = meta.AuthorURL
				s.URL = meta.URL
				s.Thumbnail = meta.Thumbnail

				// Save updated subtitle
				if err := repo.Update(ctx, s); err != nil {
					metaChan <- struct {
						subtitle *model.Subtitle
						err      error
					}{nil, fmt.Errorf("failed to update subtitle %s: %w", s.VideoID, err)}
					return
				}

				metaChan <- struct {
					subtitle *model.Subtitle
					err      error
				}{s, nil}
			}(sub)
		}
	}

	// Collect results
	var errors []error
	for i := 0; i < len(subtitles); i++ {
		result := <-metaChan
		if result.err != nil {
			errors = append(errors, result.err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors during metadata sync: %v", errors)
	}

	return nil
}

// listObjectsMap returns a map of all objects in the bucket
func listObjectsMap(client *s3.Client, bucket string, prefix string) (map[string]bool, error) {
	result := make(map[string]bool)
	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.Background())
		if err != nil {
			return nil, err
		}
		for _, obj := range page.Contents {
			result[*obj.Key] = true
		}
	}
	return result, nil
}
