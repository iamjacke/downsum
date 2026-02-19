package storage

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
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

func listObjectsMap(ctx context.Context, client *s3.Client, bucket string, prefix string) (map[string]bool, error) {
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

func UploadDirectoryToS3(ctx context.Context, client *s3.Client, bucketName, localDir, s3Prefix string) error {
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

		_, err = uploader.Upload(ctx, &s3.PutObjectInput{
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

func deleteS3Prefix(ctx context.Context, client *s3.Client, bucket, prefix string) error {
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

// S3DeleterAdapter wraps an S3 client to implement the S3Deleter interface.
// This allows the StorageService to use the existing deleteS3Prefix function.
type S3DeleterAdapter struct {
	client *s3.Client
}

// NewS3DeleterAdapter creates a new S3DeleterAdapter with the given S3 client.
func NewS3DeleterAdapter(client *s3.Client) *S3DeleterAdapter {
	return &S3DeleterAdapter{client: client}
}

// DeletePrefix deletes all objects with the given prefix from S3.
func (a *S3DeleterAdapter) DeletePrefix(ctx context.Context, bucket, prefix string) error {
	return deleteS3Prefix(ctx, a.client, bucket, prefix)
}

func removeDisableGzip(stack *middleware.Stack) error {
	// Remove the middleware with identifier "DisableAcceptEncodingGzip"
	_, err := stack.Finalize.Remove("DisableAcceptEncodingGzip")
	return err
}

func InitS3Client() *s3.Client {
	accessKeyID := os.Getenv("S3_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("S3_SECRET_ACCESS_KEY")
	region := os.Getenv("S3_REGION")
	endpoint := os.Getenv("S3_ENDPOINT")

	if region == "" {
		region = "us-east-1"
	}

	if accessKeyID == "" || secretAccessKey == "" {
		log.Printf("⚠️ S3 credentials not configured (S3_ACCESS_KEY_ID, S3_SECRET_ACCESS_KEY)")
		return nil
	}

	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.StaticCredentialsProvider{
			Value: aws.Credentials{
				AccessKeyID:     accessKeyID,
				SecretAccessKey: secretAccessKey,
			},
		}),
	)
	if err != nil {
		log.Printf("❌ Load S3 config error: %v", err)
		return nil
	}
	cfg.APIOptions = nil

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
		o.APIOptions = nil
		o.ClientLogMode = aws.ClientLogMode(0)
		o.APIOptions = append(o.APIOptions, removeDisableGzip)
	})
	return client
}
