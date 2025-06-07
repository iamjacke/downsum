package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Jacke/downsub/config"
	"github.com/Jacke/downsub/internal/app"
	"github.com/Jacke/downsub/internal/db"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/service"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Initialize database
	dbConfig := db.DatabaseConfig{
		Path: cfg.Database.Path,
	}
	dbConn, err := db.InitDB(dbConfig)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer dbConn.Close()

	// Initialize storage
	localStorage := storage.NewLocalStorage(cfg.Storage.Path)

	// Initialize OpenAI client
	openAIClient := initOpenAIClient(cfg.OpenAI.APIKey)

	// Initialize repositories
	queries := db.New(dbConn)
	subtitleRepo := repository.NewSubtitleRepository(dbConn)
	summaryRepo := repository.NewSummaryRepository(dbConn)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries)

	// Initialize services
	subtitleService := service.NewSubtitleService(
		subtitleRepo,
		summaryRepo,
		promptTemplateRepo,
		localStorage,
		logger,
	)

	summaryService := service.NewSummaryService(
		summaryRepo,
		subtitleRepo,
		promptTemplateRepo,
		localStorage,
		openAIClient,
		logger,
		cfg.Prompt.DefaultTemplate,
	)

	// Initialize worker pool
	pool := worker.NewPool(logger, cfg.Worker.PoolSize)
	pool.Start()
	defer pool.GracefulStop()

	// Initialize state manager
	stateManager := service.NewSubtitleStateManager()

	// Initialize i18n bundle
	i18nBundle := initI18n()

	// Initialize application
	application := app.NewApp(
		logger,
		subtitleService,
		stateManager,
		pool,
		i18nBundle,
		summaryService,
	)

	// Initialize router
	router := application.SetupRouter()

	// Start server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Channel to listen for errors coming from the server
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("Starting server", zap.Int("port", cfg.Server.Port))
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for an interrupt or terminate signal from the OS
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Blocking main and waiting for shutdown
	select {
	case err := <-serverErrors:
		logger.Error("Server error", zap.Error(err))

	case sig := <-shutdown:
		logger.Info("Start shutdown", zap.String("signal", sig.String()))

		// Give outstanding requests a deadline for completion
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		// Asking listener to shut down and shed load
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("Graceful shutdown did not complete", zap.Error(err))
			if err := server.Close(); err != nil {
				logger.Error("Could not stop server", zap.Error(err))
			}
		}
	}
}

func initOpenAIClient(apiKey string) *openai.Client {
	return openai.NewClient(apiKey)
}

func initI18n() *i18n.Bundle {
	b := i18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	languages := []string{"en", "ru", "es"}
	for _, lang := range languages {
		b.MustLoadMessageFile(fmt.Sprintf("active.%s.yaml", lang))
	}
	return b
}
