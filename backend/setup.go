package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/models"
	"github.com/Jacke/downsub/summarizer"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/sashabaranov/go-openai"
)

// Setup runs the migration logic:
// 1. Scans local storage folders
// 2. Lists all S3 objects and groups them by videoID
// 3. Downloads missing or outdated local files from S3
// 4. Updates local metadata and saves to SQLite
func setup(s3Client *s3.Client, forceUpdate bool, openaiClient *openai.Client) {
	log.Println("📦 Running metadata migration...")
	bucket := "subs"

	localDirs := scanLocalStorage()
	existingObjects := fetchS3Objects(s3Client, bucket)
	videoMap := groupByVideoID(existingObjects)

	downloadMissingVideos(s3Client, bucket, videoMap, localDirs, forceUpdate)
	syncMetadata(videoMap, forceUpdate)
	summarizer.SummarizeSubtitlesFromStorage(openaiClient, getStoragePath(), 200)
}

// scanLocalStorage builds a set of local video folders in ./storage
func scanLocalStorage() map[string]bool {
	localDirs := map[string]bool{}
	_ = filepath.WalkDir(getStoragePath(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == getStoragePath() || !d.IsDir() {
			return nil
		}
		localDirs[filepath.Base(path)] = true
		return nil
	})
	return localDirs
}

// fetchS3Objects retrieves all keys from the S3 bucket
func fetchS3Objects(s3Client *s3.Client, bucket string) map[string]bool {
	existingObjects, err := listObjectsMap(s3Client, bucket, "")
	if err != nil {
		log.Printf("❌ Ошибка при получении всех объектов S3: %v", err)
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
) {
	const maxWorkers = 8 // ограничиваем количество параллельных задач
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for videoID, files := range videoMap {
		localPath := filepath.Join(getStoragePath(), videoID)
		_, err := os.Stat(localPath)
		if os.IsNotExist(err) || forceUpdate {
			log.Printf("⬇️ Загрузка %s из S3...", videoID)
			if err := os.MkdirAll(localPath, os.ModePerm); err != nil {
				log.Printf("❌ Не удалось создать директорию %s: %v", localPath, err)
				continue
			}

			for _, file := range files {
				wg.Add(1)
				sem <- struct{}{} // блокируем если воркеров много
				go func(videoID, file, localPath string) {
					defer wg.Done()
					defer func() { <-sem }()

					key := fmt.Sprintf("%s/%s", videoID, file)
					outPath := filepath.Join(localPath, file)
					resp, err := s3Client.GetObject(context.Background(), &s3.GetObjectInput{
						Bucket: aws.String(bucket),
						Key:    aws.String(key),
					})
					if err != nil {
						log.Printf("⚠️ Не удалось скачать %s: %v", key, err)
						return
					}
					defer resp.Body.Close()

					data, err := io.ReadAll(resp.Body)
					if err != nil {
						log.Printf("❌ Ошибка чтения данных %s: %v", key, err)
						return
					}
					if err := os.WriteFile(outPath, data, 0o644); err != nil {
						log.Printf("❌ Ошибка записи файла %s: %v", outPath, err)
						return
					}
					log.Printf("✅ Скачан: %s", outPath)
				}(videoID, file, localPath)
			}
		}
	}
	wg.Wait()
}

// syncMetadata loads metadata from local storage, converts and saves to DB
func syncMetadata(videoMap map[string][]string, forceUpdate bool) {
	const maxWorkers = 8
	type metaResult struct {
		Sub *models.Subtitle
		Err error
	}

	metaChan := make(chan *metaResult, maxWorkers*2)
	var wg sync.WaitGroup

	// 1. Чтение метаданных (параллельно)
	for videoID := range videoMap {
		wg.Add(1)
		go func(videoID string) {
			defer wg.Done()
			path := filepath.Join(getStoragePath(), videoID)
			log.Printf("🔍 Updating metadata for %s...", videoID)
			meta, err := FetchAndSaveMetadata(videoID, path, forceUpdate)
			if err != nil {
				log.Printf("⚠️ Failed to update metadata for %s: %v", videoID, err)
				metaChan <- &metaResult{nil, err}
				return
			}
			sub := &models.Subtitle{
				VideoID:   meta.VideoID,
				Title:     repository.NewNullString(meta.Title),
				AddedAt:   meta.AddedAt,
				Author:    meta.Author,
				AuthorURL: meta.AuthorURL,
				URL:       meta.URL,
				Thumbnail: meta.Thumbnail,
			}
			metaChan <- &metaResult{sub, nil}
		}(videoID)
	}

	// 2. Один воркер для записи в БД (последовательно!)
	go func() {
		wg.Wait()
		close(metaChan)
	}()

	for res := range metaChan {
		if res.Err != nil || res.Sub == nil {
			continue
		}
		log.Printf("Save subtitles %v", res.Sub)
		if err := repo.SaveSubtitle(context.Background(), res.Sub); err != nil {
			log.Printf("❌ Ошибка при сохранении субтитров в SQLite: %v", err)
		}
	}
}

func uploadIfNotExists(client *s3.Client, bucket string, videoID string, existing map[string]bool, forced bool) {
	dirPath := filepath.Join(getStoragePath(), videoID)
	const maxWorkers = 8
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for _, file := range SubtitleFiles {
		fullPath := filepath.Join(dirPath, file)

		if _, err := os.Stat(fullPath); err != nil {
			log.Printf("⚠️ Локальный файл не найден: %s", fullPath)
			continue
		}

		key := fmt.Sprintf("%s/%s", videoID, file)

		if !forced && existing[key] {
			log.Printf("ℹ️ Уже загружен в S3: %s", key)
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(fullPath, key string) {
			defer wg.Done()
			defer func() { <-sem }()

			content, err := os.ReadFile(fullPath)
			if err != nil {
				log.Printf("❌ Ошибка при чтении файла %s: %v", fullPath, err)
				return
			}

			_, err = client.PutObject(context.Background(), &s3.PutObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(key),
				Body:   bytes.NewReader(content),
			})
			if err != nil {
				log.Printf("❌ Не удалось загрузить %s: %v", key, err)
			} else {
				log.Printf("✅ Загружено: %s", key)
			}
		}(fullPath, key)
	}
	wg.Wait()
}

// RestoreStorageFromS3 downloads missing folders/files from S3 into local storage and updates/creates metadata in DB.
// Steps:
//  1. Synchronize local storage structure with S3 (download missing directories/files).
//  2. Update/create metadata in DB using repo.SaveSubtitle.
//
// All concurrency, logging, context, and error handling are managed inside.
func RestoreStorageFromS3(
	ctx context.Context,
	s3Client *s3.Client,
	repo *repository.SubtitleRepository,
	bucket string,
	storagePath string,
	maxConcurrency int,
	timeoutPerFolder time.Duration, // per-folder timeout
) error {
	// --- Step 1: List S3 structure ---
	existingObjects, err := listObjectsMap(s3Client, bucket, "")
	if err != nil {
		log.Printf("❌ Ошибка при получении объектов S3: %v", err)
		return err
	}
	// Group S3 keys by videoID (first path part)
	videoMap := make(map[string][]string)
	for key := range existingObjects {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) == 2 {
			videoMap[parts[0]] = append(videoMap[parts[0]], parts[1])
		}
	}

	// --- Step 2: Scan local storage for existing directories ---
	localDirs := map[string]bool{}
	_ = filepath.WalkDir(storagePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == storagePath || !d.IsDir() {
			return nil
		}
		localDirs[filepath.Base(path)] = true
		return nil
	})

	// --- Step 3: Synchronize storage structure (download missing folders/files) ---
	type folderSyncResult struct {
		VideoID string
		Err     error
	}
	folderCh := make(chan string)
	resultCh := make(chan folderSyncResult)
	var wg sync.WaitGroup

	// Worker pool for concurrency
	for i := 0; i < maxConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for videoID := range folderCh {
				select {
				case <-ctx.Done():
					resultCh <- folderSyncResult{videoID, ctx.Err()}
					continue
				default:
				}
				// Per-folder timeout context
				folderCtx, cancel := context.WithTimeout(ctx, timeoutPerFolder)
				defer cancel()
				localPath := filepath.Join(storagePath, videoID)
				// Download if missing
				if _, err := os.Stat(localPath); os.IsNotExist(err) {
					if err := os.MkdirAll(localPath, os.ModePerm); err != nil {
						log.Printf("❌ Не удалось создать директорию %s: %v", localPath, err)
						resultCh <- folderSyncResult{videoID, err}
						continue
					}
					files := videoMap[videoID]
					for _, file := range files {
						key := fmt.Sprintf("%s/%s", videoID, file)
						outPath := filepath.Join(localPath, file)
						resp, err := s3Client.GetObject(folderCtx, &s3.GetObjectInput{
							Bucket: aws.String(bucket),
							Key:    aws.String(key),
						})
						if err != nil {
							log.Printf("⚠️ Не удалось скачать %s: %v", key, err)
							resultCh <- folderSyncResult{videoID, err}
							continue
						}
						func() {
							defer resp.Body.Close()
							data, err := io.ReadAll(resp.Body)
							if err != nil {
								log.Printf("❌ Ошибка чтения данных %s: %v", key, err)
								resultCh <- folderSyncResult{videoID, err}
								return
							}
							if err := os.WriteFile(outPath, data, 0o644); err != nil {
								log.Printf("❌ Ошибка записи файла %s: %v", outPath, err)
								resultCh <- folderSyncResult{videoID, err}
								return
							}
							log.Printf("✅ Скачан: %s", outPath)
						}()
					}
				}
				// If already exists, skip (or could check for missing files)
				resultCh <- folderSyncResult{videoID, nil}
			}
		}()
	}
	// Feed videoIDs to folderCh
	go func() {
		for videoID := range videoMap {
			folderCh <- videoID
		}
		close(folderCh)
	}()
	// Collect results
	go func() {
		wg.Wait()
		close(resultCh)
	}()
	var syncErrs []error
	for res := range resultCh {
		if res.Err != nil {
			log.Printf("❌ Ошибка синхронизации папки %s: %v", res.VideoID, res.Err)
			syncErrs = append(syncErrs, res.Err)
		}
	}
	if len(syncErrs) > 0 {
		return fmt.Errorf("ошибки при синхронизации storage: %v", syncErrs)
	}

	// --- Step 4: Update/Create metadata in DB ---
	type metaResult struct {
		Sub     *models.Subtitle
		VideoID string
		Err     error
	}
	metaCh := make(chan string)
	dbResCh := make(chan metaResult)
	var metaWG sync.WaitGroup
	// Metadata fetch workers
	for i := 0; i < maxConcurrency; i++ {
		metaWG.Add(1)
		go func() {
			defer metaWG.Done()
			for videoID := range metaCh {
				select {
				case <-ctx.Done():
					dbResCh <- metaResult{nil, videoID, ctx.Err()}
					continue
				default:
				}
				path := filepath.Join(storagePath, videoID)
				meta, err := FetchAndSaveMetadata(videoID, path, false)
				if err != nil {
					log.Printf("⚠️ Failed to update metadata for %s: %v", videoID, err)
					dbResCh <- metaResult{nil, videoID, err}
					continue
				}
				sub := &models.Subtitle{
					VideoID:   meta.VideoID,
					Title:     repository.NewNullString(meta.Title),
					AddedAt:   meta.AddedAt,
					Author:    meta.Author,
					AuthorURL: meta.AuthorURL,
					URL:       meta.URL,
					Thumbnail: meta.Thumbnail,
				}
				dbResCh <- metaResult{sub, videoID, nil}
			}
		}()
	}
	// Feed videoIDs
	go func() {
		for videoID := range videoMap {
			metaCh <- videoID
		}
		close(metaCh)
	}()
	// Close dbResCh after workers
	go func() {
		metaWG.Wait()
		close(dbResCh)
	}()
	var metaErrs []error
	for res := range dbResCh {
		if res.Err != nil || res.Sub == nil {
			if res.Err != nil {
				log.Printf("❌ Ошибка метаданных для %s: %v", res.VideoID, res.Err)
				metaErrs = append(metaErrs, res.Err)
			}
			continue
		}
		if err := repo.SaveSubtitle(ctx, res.Sub); err != nil {
			log.Printf("❌ Ошибка при сохранении субтитров в SQLite: %v", err)
			metaErrs = append(metaErrs, err)
		} else {
			log.Printf("✅ Сохранены субтитры: %s", res.Sub.VideoID)
		}
	}
	if len(metaErrs) > 0 {
		return fmt.Errorf("ошибки при обновлении метаданных: %v", metaErrs)
	}
	return nil
}
