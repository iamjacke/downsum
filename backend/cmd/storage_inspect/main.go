// Command storage_inspect lists objects stored in a Supabase S3-compatible bucket.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	// Load environment variables from .env.root
	endpoint := os.Getenv("SUPABASE_ENDPOINT")
	accessKey := os.Getenv("SUPABASE_ACCESS_KEY")
	secretKey := os.Getenv("SUPABASE_SECRET_KEY")
	region := os.Getenv("SUPABASE_REGION")
	bucket := os.Getenv("SUPABASE_BUCKET")

	if endpoint == "" || accessKey == "" || secretKey == "" {
		log.Fatal("Required environment variables: SUPABASE_ENDPOINT, SUPABASE_ACCESS_KEY, SUPABASE_SECRET_KEY")
	}

	if region == "" {
		region = "us-east-1"
	}

	if bucket == "" {
		bucket = "subs"
	}

	// Create S3 client using the pattern from storage/storage.go
	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.StaticCredentialsProvider{
			Value: aws.Credentials{
				AccessKeyID:     accessKey,
				SecretAccessKey: secretKey,
			},
		}),
	)
	if err != nil {
		log.Fatalf("failed to load AWS config: %v", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(endpoint)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Printf("Connecting to Supabase Storage at %s", endpoint)

	// List buckets
	bucketsResp, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		log.Printf("Could not list buckets: %v (continuing anyway)", err)
	} else {
		fmt.Println("\n=== Buckets ===")

		for _, b := range bucketsResp.Buckets {
			fmt.Printf("  %s (created: %s)\n", *b.Name, b.CreationDate.Format(time.RFC3339))
		}
	}

	// List objects in the bucket
	fmt.Printf("\n=== Objects in bucket '%s' ===\n", bucket)

	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
	})

	totalObjects := 0
	totalSize := int64(0)
	videoIDs := make(map[string]int)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			log.Printf("Failed to list objects: %v", err)
			return
		}

		for _, obj := range page.Contents {
			totalObjects++
			totalSize += *obj.Size

			// Extract video ID from path (format: videoID/filename)
			key := *obj.Key
			if len(key) > 11 {
				videoID := key[:11] // YouTube video IDs are 11 chars
				videoIDs[videoID]++
			}

			fmt.Printf("  %s (%.2f KB, modified: %s)\n",
				key,
				float64(*obj.Size)/1024,
				obj.LastModified.Format("2006-01-02 15:04:05"),
			)
		}
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("  Total objects: %d\n", totalObjects)
	fmt.Printf("  Total size: %.2f MB\n", float64(totalSize)/(1024*1024))
	fmt.Printf("  Unique video IDs: %d\n", len(videoIDs))

	if len(videoIDs) > 0 {
		fmt.Printf("\n=== Video IDs (Top 10) ===\n")

		count := 0
		for vid, files := range videoIDs {
			if count >= 10 {
				break
			}

			fmt.Printf("  %s (%d files)\n", vid, files)

			count++
		}
	}
}
