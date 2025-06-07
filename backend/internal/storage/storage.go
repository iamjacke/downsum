package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go/middleware"
)

var SubtitleFiles = []string{
	"subtitle.txt",
	"subtitle.srt",
	"metadata.json",
}

// Storage defines the interface for file storage operations
type Storage interface {
	// Put stores data at the specified path
	Put(ctx context.Context, path string, data []byte) error

	// Get retrieves data from the specified path
	Get(ctx context.Context, path string) ([]byte, error)

	// GetReader returns a reader for the data at the specified path
	GetReader(ctx context.Context, path string) (io.ReadCloser, error)

	// Delete removes data at the specified path
	Delete(ctx context.Context, path string) error

	// Exists checks if data exists at the specified path
	Exists(ctx context.Context, path string) (bool, error)

	// List lists all files under the specified prefix
	List(ctx context.Context, prefix string) ([]string, error)
}

func listObjectsMap(client *s3.Client, bucket string, prefix string) (map[string]bool, error) {
	ctx := context.TODO()
	existing := make(map[string]bool)

	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range output.Contents {
			existing[aws.ToString(obj.Key)] = true
		}
	}
	return existing, nil
}

func UploadDirectoryToS3(client *s3.Client, bucketName, localDir, s3Prefix string) error {
	uploader := manager.NewUploader(client)

	err := filepath.WalkDir(localDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		relPath, err := filepath.Rel(localDir, path)
		if err != nil {
			return err
		}

		s3Key := filepath.ToSlash(filepath.Join(s3Prefix, relPath))

		_, err = uploader.Upload(context.TODO(), &s3.PutObjectInput{
			Bucket: aws.String(bucketName),
			Key:    aws.String(s3Key),
			Body:   file,
		})
		if err != nil {
			return err
		}

		log.Printf("✅ Uploaded to S3 by bucket/key: %s/%s", bucketName, s3Key)
		return nil
	})

	return err
}

// DeleteS3Prefix deletes all objects with the given prefix from the S3 bucket
func DeleteS3Prefix(ctx context.Context, client *s3.Client, bucket, prefix string) error {
	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return err
		}

		if len(page.Contents) == 0 {
			continue
		}

		var objects []types.ObjectIdentifier
		for _, obj := range page.Contents {
			objects = append(objects, types.ObjectIdentifier{Key: obj.Key})
		}

		_, err = client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(bucket),
			Delete: &types.Delete{
				Objects: objects,
				Quiet:   aws.Bool(true),
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func removeDisableGzip(stack *middleware.Stack) error {
	// Remove middleware with identifier "DisableAcceptEncodingGzip"
	_, err := stack.Finalize.Remove("DisableAcceptEncodingGzip")
	return err
}

func InitS3Client() *s3.Client {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"), // use region as AWS CLI
		config.WithCredentialsProvider(credentials.StaticCredentialsProvider{
			Value: aws.Credentials{
				AccessKeyID:     "629f5a4c022d2920a13548f798245084",
				SecretAccessKey: "c80791acaecee6ba2acd02fbe845afc9e7404eef40b5897cd0cd537819413767",
			},
		}),
	)
	if err != nil {
		log.Fatalf("❌ Load config error: %v", err)
	}
	cfg.APIOptions = nil

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String("https://tdutwxpkdtjfmlxkapnx.supabase.co/storage/v1/s3")
		o.APIOptions = nil
		o.ClientLogMode = aws.ClientLogMode(0)
		o.APIOptions = append(o.APIOptions, removeDisableGzip)
	})
	return client
}

func GetStoragePath() string {
	if custom := os.Getenv("STORAGE_PATH"); custom != "" {
		return custom
	}

	root, err := os.Getwd()
	if err != nil {
		log.Fatal("Cannot get working directory:", err)
	}
	return filepath.Join(root, "../storage")
}
