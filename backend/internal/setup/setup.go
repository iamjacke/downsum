// Package setup provides migration and initialization logic for the application.
package setup

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	config "github.com/Jacke/downsum/config"
	internalconfig "github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/youtube"
	"github.com/Jacke/downsum/summarizer"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

// SubtitleFiles lists the standard subtitle file names expected per video directory.
var SubtitleFiles = []string{"subtitle.txt", "subtitle.srt", "metadata.json"}

// Setup runs the migration logic:
// 1. Scans local storage folders
// 2. Lists all S3 objects and groups them by videoID (if S3 available)
// 3. Downloads missing or outdated local files from S3 (if S3 available)
// 4. Updates local metadata and saves to SQLite
func Setup(s3Client *s3.Client, forceUpdate bool, openaiClient *openai.Client, cfg *config.Config) error {
	bucket := cfg.S3.Bucket

	log.Printf("📦 Running metadata migration...")

	if s3Client != nil {
		log.Printf("📦 S3 bucket: %s", bucket)
	} else {
		log.Printf("📦 Running in local-only mode (S3 not available)")
	}

	log.Printf("sqlite %s", cfg.Database.Path)

	// Create context with timeout for S3 operations
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeouts.Storage)
	defer cancel()

	localDirs := scanLocalStorage(cfg)
	existingObjects := fetchS3Objects(ctx, s3Client, bucket)
	videoMap := groupByVideoID(existingObjects)

	// Create the database connection and repository in advance
	dbConn, err := sql.Open("sqlite3", cfg.Database.Path)
	if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return err
	}

	defer func() { _ = dbConn.Close() }()

	sqlxDB := sqlx.NewDb(dbConn, "sqlite3")
	subtitleRepo := repository.NewSQLiteSubtitleRepository(sqlxDB)

	// Import local data into the database
	if err := importLocalStorageToDB(cfg, subtitleRepo); err != nil {
		log.Printf("Error importing local storage into database: %v", err)
		return err
	}

	// Initialize services
	storageSvc := storage.NewStorageService(zap.NewNop())

	ytSvc, _ := youtube.NewService(cfg.YouTube.APIKey)

	youtubeService := service.NewYouTubeService(ytSvc)
	metadataSvc := service.NewMetadataService(zap.NewNop(), storageSvc, youtubeService)
	subtitleContentSvc := service.NewSubtitleContentService(storageSvc, nil, zap.NewNop())

	// Download missing videos from S3 (if S3 available)
	if s3Client != nil {
		if err := downloadMissingVideos(s3Client, bucket, videoMap, localDirs, forceUpdate, cfg); err != nil {
			log.Printf("⚠️ Failed to download videos from S3: %v", err)
			// Do not abort execution, continue with local data
		}
	} else {
		log.Printf("📦 Skipping S3 download (S3 not available)")
	}

	// Sync metadata only if S3 is available
	if s3Client != nil {
		if err := syncMetadata(ctx, subtitleRepo, metadataSvc, subtitleContentSvc, storageSvc, false); err != nil {
			log.Printf("❌ Error during metadata synchronization: %v", err)
		}
	} else {
		log.Printf("📦 Skipping metadata sync (S3 not available)")
	}

	// Run summarization in background with error handling
	go func() {
		logger, _ := zap.NewDevelopment()

		storageSvc := storage.NewStorageService(logger)

		summaryRepo := repository.NewSummaryRepository(sqlxDB)
		promptTemplateRepo := repository.NewPromptTemplateRepository(sqlxDB)

		var summarySvc service.SummaryServiceInterface = service.NewSummaryService(
			summaryRepo,
			subtitleRepo,
			promptTemplateRepo,
			storageSvc,
			nil, // providerFactory
			nil, // tokenCounter
			nil, // chunkingStrategy
			nil, // apiUsageLogger
			logger,
			internalconfig.AIConfig{},
			service.NewStatusService(logger, storageSvc),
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
func fetchS3Objects(ctx context.Context, s3Client *s3.Client, bucket string) map[string]bool {
	if s3Client == nil {
		// If S3 is not used, return an empty map
		return map[string]bool{}
	}

	existingObjects, err := listObjectsMap(ctx, s3Client, bucket, "")
	if err != nil {
		log.Printf("❌ Error retrieving all S3 objects: %v %s", err, bucket)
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
	_ map[string]bool,
	forceUpdate bool,
	cfg *config.Config,
) error {
	if s3Client == nil {
		log.Printf("📦 S3 client is nil, skipping download")
		return nil
	}

	const maxWorkers = 8 // limit the number of parallel tasks

	sem := make(chan struct{}, maxWorkers)

	var wg sync.WaitGroup

	var errs []error

	var mu sync.Mutex

	for videoID, files := range videoMap {
		localPath := filepath.Join(getStoragePath(cfg), videoID)

		_, err := os.Stat(localPath)
		if os.IsNotExist(err) || forceUpdate {
			log.Printf("⬇️ Downloading %s from S3...", videoID)

			if err := os.MkdirAll(localPath, os.ModePerm); err != nil {
				mu.Lock()

				errs = append(errs, fmt.Errorf("failed to create directory %s: %w", localPath, err))
				mu.Unlock()

				continue
			}

			for _, file := range files {
				wg.Add(1)

				sem <- struct{}{} // block if there are too many workers

				go func(videoID, file, localPath string) {
					defer wg.Done()
					defer func() { <-sem }()

					dlCtx, dlCancel := context.WithTimeout(context.Background(), cfg.Timeouts.Download)
					defer dlCancel()

					key := fmt.Sprintf("%s/%s", videoID, file)
					outPath := filepath.Join(localPath, file)

					select {
					case <-dlCtx.Done():
						mu.Lock()

						errs = append(errs, fmt.Errorf("timeout downloading %s", key))
						mu.Unlock()

						return
					default:
					}

					resp, err := s3Client.GetObject(dlCtx, &s3.GetObjectInput{
						Bucket: aws.String(bucket),
						Key:    aws.String(key),
					})
					if err != nil {
						mu.Lock()

						errs = append(errs, fmt.Errorf("failed to download %s: %w", key, err))
						mu.Unlock()

						return
					}

					defer func() { _ = resp.Body.Close() }()

					data, err := io.ReadAll(resp.Body)
					if err != nil {
						mu.Lock()

						errs = append(errs, fmt.Errorf("error reading data %s: %w", key, err))
						mu.Unlock()

						return
					}

					if err := os.WriteFile(outPath, data, 0o644); err != nil {
						mu.Lock()

						errs = append(errs, fmt.Errorf("error writing file %s: %w", outPath, err))
						mu.Unlock()

						return
					}

					log.Printf("✅ Downloaded: %s", outPath)
				}(videoID, file, localPath)
			}
		}
	}

	wg.Wait()

	if len(errs) > 0 {
		return fmt.Errorf("encountered %d errors during download: %v", len(errs), errs)
	}

	return nil
}

// syncMetadata loads metadata from local storage, converts and saves to DB
func syncMetadata(
	ctx context.Context,
	repo model.SubtitleRepository,
	metadataSvc *service.MetadataService,
	subtitleContentSvc *service.SubtitleContentService,
	storageSvc storage.Storage,
	_ bool,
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
			go func(s *model.Subtitle) {
				subCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
				defer cancel()

				videoID := s.VideoID

				var needMetaUpdate bool

				// Check and auto-download subtitle.txt/srt
				for _, fname := range []string{"subtitle.txt", "subtitle.srt"} {
					path := filepath.Join(videoID, fname)

					exists, _ := storageSvc.FileExists(subCtx, path)
					if !exists {
						_, err := subtitleContentSvc.DownloadAndSaveSubtitle(subCtx, videoID, strings.TrimPrefix(filepath.Ext(fname), "."))
						if err != nil {
							log.Printf("❌ Failed to download %s for %s: %v", fname, videoID, err)
						} else {
							log.Printf("✅ Automatically downloaded %s for %s", fname, videoID)

							needMetaUpdate = true
						}
					}
				}

				// Check and recreate metadata.json
				metaPath := filepath.Join(videoID, "metadata.json")

				metaExists, _ := storageSvc.FileExists(subCtx, metaPath)

				var meta model.SubtitleInfo

				if metaExists {
					data, err := storageSvc.GetFile(subCtx, metaPath)
					if err != nil || json.Unmarshal(data, &meta) != nil {
						log.Printf("invalid metadata.json for %s, recreating", videoID)

						_, err := metadataSvc.FetchAndSaveMetadata(subCtx, videoID, true)
						if err != nil {
							log.Printf("❌ Failed to recreate metadata.json for %s: %v", videoID, err)
						} else {
							log.Printf("✅ Recreated metadata.json for %s", videoID)

							needMetaUpdate = true
						}
					}
				} else {
					_, err := metadataSvc.FetchAndSaveMetadata(subCtx, videoID, true)
					if err != nil {
						log.Printf("❌ Failed to create metadata.json for %s: %v", videoID, err)
					} else {
						log.Printf("✅ Created metadata.json for %s", videoID)

						needMetaUpdate = true
					}
				}

				// If there were changes — update the database record
				if needMetaUpdate {
					meta, err := metadataSvc.FetchAndSaveMetadata(subCtx, videoID, false)
					if err == nil {
						s.Title = meta.Title
						s.Author = meta.Author
						s.AuthorURL = meta.AuthorURL
						s.URL = meta.URL
						s.Thumbnail = meta.Thumbnail

						_ = repo.Update(ctx, s)
					}
				}

				metaChan <- struct {
					subtitle *model.Subtitle
					err      error
				}{s, nil}
			}(sub)
		}
	}

	// Collect results
	var errs []error

	for i := 0; i < len(subtitles); i++ {
		result := <-metaChan
		if result.err != nil {
			errs = append(errs, result.err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during metadata sync: %v", errs)
	}

	return nil
}

// listObjectsMap returns a map of all objects in the bucket
func listObjectsMap(ctx context.Context, client *s3.Client, bucket string, prefix string) (map[string]bool, error) {
	result := make(map[string]bool)

	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, obj := range page.Contents {
			result[*obj.Key] = true
		}
	}

	return result, nil
}

// importLocalStorageToDB imports all local videos from storage into the database if they are not present
func importLocalStorageToDB(cfg *config.Config, subtitleRepo model.SubtitleRepository) error {
	storagePath := getStoragePath(cfg)

	entries, err := os.ReadDir(storagePath)
	if err != nil {
		if os.IsNotExist(err) {
			if mkErr := os.MkdirAll(storagePath, os.ModePerm); mkErr != nil {
				return fmt.Errorf("failed to create storage dir: %w", mkErr)
			}

			return nil
		}

		return fmt.Errorf("failed to read storage dir: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		videoID := entry.Name()
		videoDir := filepath.Join(storagePath, videoID)
		metaPath := filepath.Join(videoDir, "metadata.json")

		metaData, err := os.ReadFile(metaPath)
		if err != nil {
			log.Printf("metadata.json not found for %s, skipping", videoID)
			continue
		}

		var meta struct {
			VideoID   string `json:"videoId"`
			Title     string `json:"title"`
			Author    string `json:"author"`
			AuthorURL string `json:"authorUrl"`
			Thumbnail string `json:"thumbnail"`
			URL       string `json:"url"`
		}

		if err := json.Unmarshal(metaData, &meta); err != nil {
			log.Printf("invalid metadata.json for %s: %v", videoID, err)
			continue
		}

		// Check for the presence of files
		files := []string{"subtitle.txt", "subtitle.srt"}
		allFilesExist := true

		for _, fname := range files {
			if _, err := os.Stat(filepath.Join(videoDir, fname)); err != nil {
				log.Printf("%s missing for %s", fname, videoID)

				allFilesExist = false
			}
		}

		if !allFilesExist {
			continue
		}

		// Check whether the record already exists in the database
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		found, err := subtitleRepo.GetByVideoID(ctx, videoID)
		if err == nil && found != nil {
			continue // already exists
		}

		sub := &model.Subtitle{
			VideoID:   meta.VideoID,
			Title:     meta.Title,
			Author:    meta.Author,
			AuthorURL: meta.AuthorURL,
			Thumbnail: meta.Thumbnail,
			URL:       meta.URL,
			AddedAt:   time.Now().Format(time.RFC3339),
			Files:     nil, // files can be added here if needed
		}

		if err := subtitleRepo.Create(ctx, sub); err != nil {
			log.Printf("failed to insert subtitle %s: %v", videoID, err)
		}
	}

	return nil
}
