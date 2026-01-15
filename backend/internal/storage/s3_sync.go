// Package storage provides file storage functionality for the application.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Jacke/downsum/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"
)

// S3SyncResult contains the results of a sync operation.
type S3SyncResult struct {
	// Upload stats (Local → S3)
	LocalFiles    int
	UploadedFiles int
	SkippedUpload int

	// Download stats (S3 → Local)
	S3Files         int
	DownloadedFiles int
	SkippedDownload int

	// Errors
	FailedFiles int
	Errors      []string

	Duration time.Duration
}

// S3SyncService handles synchronization between local storage and S3.
type S3SyncService struct {
	logger    *zap.Logger
	client    *s3.Client
	bucket    string
	localPath string
}

// S3Config holds S3 connection parameters.
type S3Config struct {
	Region      string
	Bucket      string
	Endpoint    string
	AccessKeyID string
	SecretKey   string
}

// ValidateS3Config checks if all required S3 configuration is present.
func ValidateS3Config() error {
	cfg := config.AppConfig

	if cfg.S3.AccessKeyID == "" {
		return fmt.Errorf("S3_ACCESS_KEY_ID is not set")
	}
	if cfg.S3.SecretKey == "" {
		return fmt.Errorf("S3_SECRET_KEY is not set")
	}
	if cfg.S3.Bucket == "" || cfg.S3.Bucket == "local" {
		return fmt.Errorf("S3_BUCKET is not set or is 'local'")
	}
	if cfg.S3.Region == "" {
		return fmt.Errorf("S3_REGION is not set")
	}

	return nil
}

// NewS3SyncService creates a new S3 sync service using configuration from config.AppConfig.
func NewS3SyncService(logger *zap.Logger) (*S3SyncService, error) {
	cfg := config.AppConfig

	// Validate S3 config
	if err := ValidateS3Config(); err != nil {
		return nil, fmt.Errorf("S3 configuration validation failed: %w", err)
	}

	// Create S3 client
	client, err := createS3ClientFromConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create S3 client: %w", err)
	}

	// Determine local storage path
	backendDir, err := os.Getwd()
	if err != nil {
		backendDir = "."
	}
	localPath := filepath.Join(backendDir, "data", "storage")

	return &S3SyncService{
		logger:    logger,
		client:    client,
		bucket:    cfg.S3.Bucket,
		localPath: localPath,
	}, nil
}

// createS3ClientFromConfig creates an S3 client from the application config.
func createS3ClientFromConfig(cfg *config.Config) (*s3.Client, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(cfg.S3.Region),
		awsconfig.WithCredentialsProvider(credentials.StaticCredentialsProvider{
			Value: aws.Credentials{
				AccessKeyID:     cfg.S3.AccessKeyID,
				SecretAccessKey: cfg.S3.SecretKey,
			},
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	opts := func(o *s3.Options) {
		o.UsePathStyle = true
		if cfg.S3.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.S3.Endpoint)
		}
		o.APIOptions = append(o.APIOptions, removeDisableGzip)
	}

	return s3.NewFromConfig(awsCfg, opts), nil
}

// Sync performs bidirectional synchronization between local storage and S3.
// - Uploads local files that don't exist in S3
// - Downloads S3 files that don't exist locally
func (s *S3SyncService) Sync(ctx context.Context) (*S3SyncResult, error) {
	startTime := time.Now()
	result := &S3SyncResult{}

	s.logger.Info("Starting bidirectional S3 sync",
		zap.String("local_path", s.localPath),
		zap.String("bucket", s.bucket),
	)

	// Ensure local path exists
	if err := os.MkdirAll(s.localPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create local storage directory: %w", err)
	}

	// Step 1: Get all S3 objects
	s3Objects, err := s.listS3Objects(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list S3 objects: %w", err)
	}
	result.S3Files = len(s3Objects)
	s.logger.Info("Found S3 objects", zap.Int("count", len(s3Objects)))

	// Step 2: Get all local files
	localFiles, err := s.listLocalFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to list local files: %w", err)
	}
	result.LocalFiles = len(localFiles)
	s.logger.Info("Found local files", zap.Int("count", len(localFiles)))

	// Step 3: Upload local files that are not in S3
	uploader := manager.NewUploader(s.client)
	for localKey, localSize := range localFiles {
		if s3Size, exists := s3Objects[localKey]; exists {
			if s3Size == localSize {
				result.SkippedUpload++
				continue
			}
		}

		// Upload file
		localPath := filepath.Join(s.localPath, filepath.FromSlash(localKey))
		if err := s.uploadFile(ctx, uploader, localPath, localKey); err != nil {
			result.FailedFiles++
			result.Errors = append(result.Errors, fmt.Sprintf("upload %s: %v", localKey, err))
			s.logger.Error("Failed to upload file", zap.String("file", localKey), zap.Error(err))
		} else {
			result.UploadedFiles++
			s.logger.Info("Uploaded file to S3", zap.String("file", localKey))
		}
	}

	// Step 4: Download S3 files that are not local
	downloader := manager.NewDownloader(s.client)
	for s3Key, s3Size := range s3Objects {
		if localSize, exists := localFiles[s3Key]; exists {
			if localSize == s3Size {
				result.SkippedDownload++
				continue
			}
		}

		// Download file
		localPath := filepath.Join(s.localPath, filepath.FromSlash(s3Key))
		if err := s.downloadFile(ctx, downloader, s3Key, localPath); err != nil {
			result.FailedFiles++
			result.Errors = append(result.Errors, fmt.Sprintf("download %s: %v", s3Key, err))
			s.logger.Error("Failed to download file", zap.String("file", s3Key), zap.Error(err))
		} else {
			result.DownloadedFiles++
			s.logger.Info("Downloaded file from S3", zap.String("file", s3Key))
		}
	}

	result.Duration = time.Since(startTime)

	s.logger.Info("S3 sync completed",
		zap.Int("local_files", result.LocalFiles),
		zap.Int("s3_files", result.S3Files),
		zap.Int("uploaded", result.UploadedFiles),
		zap.Int("downloaded", result.DownloadedFiles),
		zap.Int("skipped_upload", result.SkippedUpload),
		zap.Int("skipped_download", result.SkippedDownload),
		zap.Int("failed", result.FailedFiles),
		zap.Duration("duration", result.Duration),
	)

	return result, nil
}

// listLocalFiles returns a map of local file paths (relative) to their sizes.
func (s *S3SyncService) listLocalFiles() (map[string]int64, error) {
	files := make(map[string]int64)

	err := filepath.WalkDir(s.localPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(s.localPath, path)
		if err != nil {
			return err
		}

		// Skip hidden files and special paths
		if relPath == "" || relPath == "." || strings.HasPrefix(relPath, ".") {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		// Convert to forward slashes for S3 key compatibility
		s3Key := filepath.ToSlash(relPath)
		files[s3Key] = info.Size()

		return nil
	})

	return files, err
}

// listS3Objects returns a map of S3 object keys to their sizes.
func (s *S3SyncService) listS3Objects(ctx context.Context, prefix string) (map[string]int64, error) {
	objects := make(map[string]int64)

	paginator := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range output.Contents {
			key := aws.ToString(obj.Key)
			// Skip directory markers
			if strings.HasSuffix(key, "/") {
				continue
			}
			objects[key] = aws.ToInt64(obj.Size)
		}
	}

	return objects, nil
}

// uploadFile uploads a single file to S3.
func (s *S3SyncService) uploadFile(ctx context.Context, uploader *manager.Uploader, localPath, s3Key string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	contentType := detectContentType(s3Key)

	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(s3Key),
		Body:        file,
		ContentType: aws.String(contentType),
	})

	return err
}

// downloadFile downloads a single file from S3.
func (s *S3SyncService) downloadFile(ctx context.Context, downloader *manager.Downloader, s3Key, localPath string) error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Download
	_, err = downloader.Download(ctx, file, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	})

	return err
}

// downloadFileWithReader downloads using GetObject (alternative method).
func (s *S3SyncService) downloadFileWithReader(ctx context.Context, s3Key, localPath string) error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Get object from S3
	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	})
	if err != nil {
		return fmt.Errorf("failed to get object: %w", err)
	}
	defer output.Body.Close()

	// Create local file
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy content
	_, err = io.Copy(file, output.Body)
	return err
}

// detectContentType returns the content type based on file extension.
func detectContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".json":
		return "application/json"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".srt":
		return "text/plain; charset=utf-8"
	case ".vtt":
		return "text/vtt"
	default:
		return "application/octet-stream"
	}
}

// PrintResult prints the sync result to stdout.
func (r *S3SyncResult) PrintResult() {
	fmt.Println("\n========== S3 Bidirectional Sync Result ==========")
	fmt.Println()
	fmt.Println("Local Storage:")
	fmt.Printf("  Total files:      %d\n", r.LocalFiles)
	fmt.Printf("  Uploaded to S3:   %d\n", r.UploadedFiles)
	fmt.Printf("  Already in S3:    %d\n", r.SkippedUpload)
	fmt.Println()
	fmt.Println("S3 Storage:")
	fmt.Printf("  Total files:      %d\n", r.S3Files)
	fmt.Printf("  Downloaded:       %d\n", r.DownloadedFiles)
	fmt.Printf("  Already local:    %d\n", r.SkippedDownload)
	fmt.Println()
	fmt.Printf("Failed:             %d\n", r.FailedFiles)
	fmt.Printf("Duration:           %s\n", r.Duration.Round(time.Millisecond))

	if len(r.Errors) > 0 {
		fmt.Println("\nErrors:")
		for i, err := range r.Errors {
			if i >= 10 {
				fmt.Printf("  ... and %d more errors\n", len(r.Errors)-10)
				break
			}
			fmt.Printf("  - %s\n", err)
		}
	}

	if r.FailedFiles == 0 {
		fmt.Println("\n✅ Sync completed successfully!")
	} else {
		fmt.Printf("\n⚠️  Sync completed with %d errors\n", r.FailedFiles)
	}
	fmt.Println("===================================================")
}

// IsSuccess returns true if the sync completed without errors.
func (r *S3SyncResult) IsSuccess() bool {
	return r.FailedFiles == 0
}
