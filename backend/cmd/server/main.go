package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Jacke/downsub/internal/config"
	db2 "github.com/Jacke/downsub/internal/db"
	"github.com/Jacke/downsub/internal/handler"
	"github.com/Jacke/downsub/internal/logger"
	"github.com/Jacke/downsub/internal/middleware"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/service"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/Jacke/downsub/internal/youtube"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

// @title DownSub API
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

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger, err := logger.NewLogger("info")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Initialize database
	db, err := sqlx.Connect("sqlite3", cfg.Database.Path)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize db.Queries for prompt template repository
	queries := db2.New(db.DB) // db2 is the import alias for "github.com/Jacke/downsub/internal/db"

	// Initialize repositories
	subtitleRepo := repository.NewSQLiteSubtitleRepository(db)
	summaryRepo := repository.NewSummaryRepository(db)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries)

	// Initialize storage service
	storageSvc := storage.NewStorageService(logger)

	// Initialize status service
	statusSvc := service.NewStatusService(logger, storageSvc)

	// Initialize OpenAI client
	openaiClient := openai.NewClient(cfg.OpenAI.APIKey)

	// Initialize services
	var youtubeSvc *service.YouTubeService
	if cfg.YouTube.APIKey != "" {
		youtubeService, err := youtube.NewService(cfg.YouTube.APIKey)
		if err != nil {
			logger.Warn("Failed to create YouTube service, continuing without it",
				zap.Error(err),
				zap.String("reason", "API key validation or connection test failed"))
		} else {
			youtubeSvc = service.NewYouTubeService(youtubeService)
			logger.Info("YouTube service initialized successfully")
		}
	} else {
		logger.Info("YouTube API key not provided, continuing without YouTube service")
	}

	subtitleSvc := service.NewSubtitleService(subtitleRepo, youtubeSvc, cfg, db)
	summarySvc := service.NewSummaryService(summaryRepo, subtitleRepo, promptTemplateRepo, storageSvc, openaiClient, logger, cfg.OpenAI.Model)
	contentSvc := service.NewSubtitleContentService(storageSvc)

	// Initialize worker pool
	pool := worker.NewPool(logger, 5)
	go pool.Start()

	// Initialize user service
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(logger, userRepo)

	// Initialize user settings service
	userSettingsRepo := repository.NewUserSettingsRepository(db)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	// Initialize handlers
	subtitleHandler := handler.NewSubtitleHandler(subtitleRepo, statusSvc, subtitleSvc, contentSvc, cfg, logger, pool)
	summaryHandler := handler.NewSummaryHandler(summarySvc, logger)
	statusHandler := handler.NewStatusHandler(statusSvc, logger)
	adminHandler := handler.NewAdminHandler(subtitleSvc, summarySvc, statusSvc, logger)
	listHandler := handler.NewListHandler(subtitleRepo, statusSvc, cfg, logger)
	authConfig := middleware.NewAuthConfig(
		cfg.GoogleOAuth2.ClientID,
		cfg.GoogleOAuth2.ClientSecret,
		cfg.GoogleOAuth2.RedirectURL,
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
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Register routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes
		r.Get("/list", listHandler.Handle)
		r.Get("/view/{videoID}/{filename}", subtitleHandler.ViewHandler)
		r.Get("/view/{videoID}/summary", subtitleHandler.ViewSummaryHandler)
		r.Get("/fetch/{url}", subtitleHandler.FetchHandler)
		r.Get("/metadata/{videoID}", subtitleHandler.MetadataHandler)

		// Protected routes
		r.Group(func(r chi.Router) {
			// Subtitle routes
			r.Get("/subtitles/{videoID}", subtitleHandler.GetSubtitle)
			r.Delete("/subtitles/{videoID}", subtitleHandler.DeleteSubtitle)

			// Other routes
			summaryHandler.RegisterRoutes(r)
			statusHandler.RegisterRoutes(r)
			adminHandler.RegisterRoutes(r)
			authHandler.RegisterRoutes(r)
		})
	})

	// Start server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	// Channel to listen for errors coming from the listener.
	serverErrors := make(chan error, 1)

	// Start the service listening for requests.
	go func() {
		logger.Info("Server started", zap.String("url", fmt.Sprintf("http://localhost:%d", cfg.Server.Port)))
		serverErrors <- srv.ListenAndServe()
	}()

	// Channel to listen for an interrupt or terminate signal from the OS.
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Blocking main and waiting for shutdown.
	select {
	case err := <-serverErrors:
		logger.Error("Server error", zap.Error(err))
		os.Exit(0)

	case sig := <-shutdown:
		logger.Info("Shutdown signal received", zap.String("signal", sig.String()))

		// Create shutdown context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Attempt graceful shutdown
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("Server shutdown failed", zap.Error(err))
			os.Exit(0)
		}

		logger.Info("Server shutdown completed")
		os.Exit(0)
	}
}
