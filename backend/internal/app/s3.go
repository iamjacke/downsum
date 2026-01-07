package app

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithymiddleware "github.com/aws/smithy-go/middleware"
)

// removeDisableGzip удаляет middleware, который отключает gzip сжатие.
func removeDisableGzip(stack *smithymiddleware.Stack) error {
	_, err := stack.Finalize.Remove("DisableAcceptEncodingGzip")
	return err
}

// initS3Client инициализирует S3 клиент на основе переменных окружения.
// Возвращает nil если S3 credentials не предоставлены (опционально).
func initS3Client() *s3.Client {
	// Получаем S3 credentials из переменных окружения
	accessKeyID := os.Getenv("S3_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("S3_SECRET_ACCESS_KEY")
	region := os.Getenv("S3_REGION")
	endpoint := os.Getenv("S3_ENDPOINT")

	// Валидация обязательных переменных - теперь S3 опционально
	if accessKeyID == "" || secretAccessKey == "" {
		log.Println("⚠️ S3 credentials not provided. Running in local-only mode. Set S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY to enable S3 sync")
		return nil
	}
	if region == "" {
		region = "us-east-1" // default region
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
		log.Printf("❌ Failed to load S3 config: %v. Running in local-only mode", err)
		return nil
	}
	cfg.APIOptions = nil

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(endpoint)
		o.ClientLogMode = aws.ClientLogMode(0)
		o.APIOptions = append(o.APIOptions, removeDisableGzip)
	})

	log.Println("✅ S3 client initialized successfully")
	return client
}
