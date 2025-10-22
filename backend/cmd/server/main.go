package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/Jacke/downsum/config"
	migrate "github.com/Jacke/downsum/db"
	internalconfig "github.com/Jacke/downsum/internal/config"
	db2 "github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/logger"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/Jacke/downsum/internal/youtube"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithymiddleware "github.com/aws/smithy-go/middleware"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/mattn/go-sqlite3"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

// @title DownSum API
// @version 1.0
// @description API for downloading and processing YouTube subtitles
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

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

func removeDisableGzip(stack *smithymiddleware.Stack) error {
	_, err := stack.Finalize.Remove("DisableAcceptEncodingGzip")
	return err
}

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
	if endpoint == "" {
		endpoint = "https://tdutwxpkdtjfmlxkapnx.supabase.co/storage/v1/s3" // default endpoint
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

func main() {
	// Load configuration based on environment
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		env := os.Getenv("APP_ENV")
		if env == "" {
			env = "dev" // default to dev
		}
		configPath = fmt.Sprintf("config/%s.yaml", env)
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Convert config to internal config
	internalCfg := &internalconfig.Config{
		App: internalconfig.AppConfig{
			Name:    "downsub",
			Version: "1.0.0",
			Env:     string(config.GetEnvironment()),
		},
		Server: internalconfig.ServerConfig{
			Port:            cfg.Server.Port,
			Host:            "localhost",
			ReadTimeout:     cfg.Server.ReadTimeout,
			WriteTimeout:    cfg.Server.WriteTimeout,
			ShutdownTimeout: cfg.Server.ShutdownTimeout,
		},
		Database: internalconfig.DatabaseConfig{
			Path: cfg.Database.Path,
		},
		Storage: internalconfig.StorageConfig{
			Type:     "s3",
			Path:     cfg.Storage.Path,
			Endpoint: cfg.S3.Endpoint,
			Bucket:   cfg.S3.Bucket,
			Region:   cfg.S3.Region,
			CacheTTL: cfg.Storage.CacheTTL,
			Cache: struct {
				Capacity  int `yaml:"capacity"`
				MaxSizeMB int `yaml:"max_size_mb"`
			}(cfg.Storage.Cache),
		},
		Auth: internalconfig.AuthConfig{
			SecretKey:          os.Getenv("JWT_SECRET"),
			TokenTTL:           3600,
			GoogleClientID:     cfg.Google.ClientID,
			GoogleClientSecret: cfg.Google.ClientSecret,
			RedirectURL:        cfg.Google.RedirectURL,
		},
		OpenAI: internalconfig.OpenAIConfig{
			APIKey:      cfg.OpenAI.APIKey,
			Model:       "gpt-3.5-turbo",
			Temperature: 0.7,
			MaxTokens:   2000,
		},
		Worker: internalconfig.WorkerConfig{
			MaxWorkers: cfg.Worker.PoolSize,
		},
		Prompt: internalconfig.PromptConfig{
			Template: cfg.Prompt.DefaultTemplate,
		},
		YouTube: internalconfig.YouTubeConfig{
			APIKey: cfg.YouTube.APIKey,
		},
		Summarizer: internalconfig.SummarizerConfig{
			PromptTemplate: cfg.Prompt.DefaultTemplate,
			APIURL:         "https://api.openai.com/v1/chat/completions",
			APIKey:         cfg.OpenAI.APIKey,
		},
		CORS: struct {
			AllowedOrigins []string `yaml:"allowed_origins"`
		}{
			AllowedOrigins: []string{"*"},
		},
		GoogleOAuth2: internalconfig.GoogleOAuth2Config{
			ClientID:     cfg.Google.ClientID,
			ClientSecret: cfg.Google.ClientSecret,
			RedirectURL:  cfg.Google.RedirectURL,
		},
	}

	// Валидация критических секретов
	if internalCfg.Auth.SecretKey == "" {
		log.Fatal("❌ JWT_SECRET environment variable is required")
	}
	if len(internalCfg.Auth.SecretKey) < 32 {
		log.Fatal("❌ JWT_SECRET must be at least 32 characters long for security")
	}

	// Initialize logger
	logger, err := logger.NewLogger("info")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Initialize OpenAI client
	openaiClient := openai.NewClient(cfg.OpenAI.APIKey)

	// Initialize S3 client
	s3Client := initS3Client()

	// Log S3 status
	if s3Client != nil {
		logger.Info("S3 storage enabled",
			zap.String("bucket", cfg.S3.Bucket),
			zap.String("endpoint", cfg.S3.Endpoint))
	} else {
		logger.Warn("S3 storage disabled - running in local-only mode",
			zap.String("reason", "S3 credentials not provided or invalid"))
	}

	// Включаем парсинг storage и импорт в базу
	if err := Setup(s3Client, false, openaiClient, cfg); err != nil {
		log.Fatalf("Setup failed: %v", err)
	}

	// Initialize database
	db, err := db2.InitDB(db2.DatabaseConfig{
		Path: cfg.Database.Path,
	})
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer db.Close()

	migrate.RunMigrations(db)

	// Initialize repositories
	subtitleRepo := repository.NewSQLiteSubtitleRepository(db)
	summaryRepo := repository.NewSummaryRepository(db)
	promptRepo := repository.NewPromptTemplateRepository(db)
	userRepo := repository.NewUserRepository(db)
	userSettingsRepo := repository.NewUserSettingsRepository(db)

	// Initialize services
	storageSvc := storage.NewStorageService(logger)
	statusSvc := service.NewStatusService(logger, storageSvc)
	userService := service.NewUserService(logger, userRepo)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	// Initialize YouTube service
	youtubeSvc, err := youtube.NewService(internalCfg.YouTube.APIKey)
	if err != nil {
		logger.Warn("Failed to create YouTube service, continuing without it",
			zap.Error(err),
			zap.String("reason", "API key validation or connection test failed"))
	} else {
		logger.Info("YouTube service created successfully")
	}

	subtitleSvc := service.NewSubtitleService(
		subtitleRepo,
		service.NewYouTubeService(youtubeSvc),
		internalCfg,
		db,
		storageSvc,
	)

	contentSvc := service.NewSubtitleContentService(storageSvc, subtitleSvc, logger)

	// Initialize HTTP client
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Initialize summary service
	summarySvc := service.NewSummaryService(
		summaryRepo,
		subtitleRepo,
		promptRepo,
		storageSvc,
		openaiClient,
		logger,
		"https://api.openai.com/v1/chat/completions",
		statusSvc,
		httpClient,
		cfg.OpenAI.APIKey,
		"gpt-3.5-turbo",
	)

	// Initialize worker pool
	pool := worker.NewPool(logger, internalCfg.Worker.MaxWorkers)

	// Initialize task handlers
	taskHandlers := worker.NewTaskHandlers(
		logger,
		contentSvc,
		storageSvc,
		statusSvc.GetStateManager(),
	)

	// Register task handlers
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)

	go pool.Start()

	// Initialize handlers
	subtitleHandler := handler.NewSubtitleHandler(
		subtitleRepo,
		statusSvc,
		subtitleSvc,
		contentSvc,
		internalCfg,
		logger,
		pool,
	)
	listHandler := handler.NewListHandler(
		subtitleRepo,
		statusSvc,
		internalCfg,
		logger,
	)
	statusHandler := handler.NewStatusHandler(statusSvc, logger)
	summaryHandler := handler.NewSummaryHandler(summarySvc, logger)
	adminHandler := handler.NewAdminHandler(subtitleSvc, summarySvc, statusSvc, logger)
	userSettingsHandler := handler.NewUserSettingsHandler(nil, logger)
	authConfig := middleware.NewAuthConfig(
		internalCfg.Auth.GoogleClientID,
		internalCfg.Auth.GoogleClientSecret,
		internalCfg.Auth.RedirectURL,
		logger,
		userService,
	)
	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService)

	// Initialize router
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   internalCfg.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Register all routes
	r.Route("/api/v1", func(r chi.Router) {
		// DO NOT REMOVE
		//r.Route("/subtitles", func(r chi.Router) {
		//	r.Get("/", listHandler.Handle)
		//	r.Get("/{videoID}", subtitleHandler.GetSubtitle)
		//	r.Delete("/{videoID}", subtitleHandler.DeleteSubtitle)
		//})
		// r.Route("/subtitles", func(r chi.Router) {
		// 	r.Get("/", listHandler.Handle)
		// 	r.Get("/{videoID}", subtitleHandler.GetSubtitle)
		// 	r.Delete("/{videoID}", subtitleHandler.DeleteSubtitle)
		// })
		// r.Get("/fetch/{url}", subtitleHandler.FetchHandler)
		// r.Get("/list", listHandler.Handle)
		// r.Get("/view/{videoID}/{filename}", subtitleHandler.ViewHandler)
		// r.Get("/view/{videoID}/summary", subtitleHandler.ViewSummaryHandler)

		r.Get("/fetch/{url}", subtitleHandler.FetchHandler)
		r.Get("/list2", listHandler.Handle)
		r.Get("/list", listHandler.HandleWithPagination)
		r.Get("/search", listHandler.SearchHandler)
		r.Get("/view/{videoID}", listHandler.GetByVideoIDHandler)
		r.Get("/view/{videoID}/{filename}", subtitleHandler.ViewHandler)
		r.Get("/view/{videoID}/summary", subtitleHandler.ViewSummaryHandler)
		r.Get("/view/{videoID}/status", statusHandler.Handle)

		// Новые RESTful эндпоинты
		r.Route("/subtitles", func(r chi.Router) {
			r.Get("/", listHandler.Handle)
			// Rate limit: параметры из конфига
			cfgRL := config.AppConfig.RateLimit.SubtitlesFetch
			limiter := middleware.RateLimitMiddleware(&middleware.RateLimiterConfig{
				RequestsPerSecond: float64(cfgRL.Requests) / float64(cfgRL.PerSeconds),
				BurstSize:         cfgRL.Burst,
				IPBased:           true,
				PathBased:         false,
				CleanupInterval:   15 * time.Minute,
			})
			r.With(limiter).Post("/fetch", func(w http.ResponseWriter, req *http.Request) {
				type fetchReq struct {
					URL string `json:"url"`
				}
				var fr fetchReq
				if err := json.NewDecoder(req.Body).Decode(&fr); err != nil || fr.URL == "" {
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}
				// Подменяем path-параметр url и вызываем старый FetchHandler
				ctx := chi.NewRouteContext()
				ctx.URLParams.Add("url", fr.URL)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, ctx))
				subtitleHandler.FetchHandler(w, req)
			})
			r.Get("/{videoID}/files/{filename}", subtitleHandler.ViewHandler)
			r.Get("/{videoID}/summary", subtitleHandler.ViewSummaryHandler)
			r.Get("/{videoID}/status", statusHandler.Handle)
		})
		// subtitleHandler.RegisterRoutes(r)
		// listHandler.RegisterRoutes(r)
		// statusHandler.RegisterRoutes(r)
		// summaryHandler.RegisterRoutes(r)
		// adminHandler.RegisterRoutes(r)
		// userSettingsHandler.RegisterRoutes(r)
		authHandler.RegisterRoutes(r)
		log.Printf("summaryHandler: %v", summaryHandler)
		adminHandler.RegisterRoutes(r)
		userSettingsHandler.RegisterRoutes(r)
		r.Get("/pool", func(w http.ResponseWriter, r *http.Request) {
			queue := pool.GetQueueSnapshot()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"queue": queue,
			})
		})
	})

	// Start server
	port := internalCfg.Server.Port
	if envPort := os.Getenv("SERVER_PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &port)
	}
	addr := fmt.Sprintf(":%d", port)
	if port == 0 {
		addr = ":0"
	}
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  time.Duration(internalCfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(internalCfg.Server.WriteTimeout) * time.Second,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		logger.Fatal("Failed to listen", zap.Error(err))
	}
	actualPort := ln.Addr().(*net.TCPAddr).Port
	logger.Info("Starting server", zap.Int("port", actualPort))

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	logger.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), internalCfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited properly")
}
