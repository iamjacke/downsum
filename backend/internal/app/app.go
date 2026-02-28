// Package app contains the application initialization and startup logic.
package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	config "github.com/Jacke/downsum/config"
	migrate "github.com/Jacke/downsum/db"
	_ "github.com/Jacke/downsum/docs" // imported for Swagger UI side effects
	appconfig "github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/embedding"
	"github.com/Jacke/downsum/internal/grpcserver"
	downsubv1 "github.com/Jacke/downsum/internal/grpcserver/pb/downsubv1"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/llm"
	"github.com/Jacke/downsum/internal/logger"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/reranker"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/retrieval"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/setup"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/task"
	"github.com/Jacke/downsum/internal/version"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/Jacke/downsum/internal/workflow"
	"github.com/Jacke/downsum/internal/youtube"
	"github.com/Jacke/downsum/internal/ytdlp"
	"github.com/Jacke/downsum/pkg/citation"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3" // imported for SQLite3 driver registration
	"github.com/redis/go-redis/v9"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// App represents the main application with all its dependencies.
type App struct {
	cfg          *appconfig.Config
	logger       *zap.Logger
	db           *sqlx.DB
	router       *chi.Mux
	server       *http.Server
	grpcServer   *grpc.Server
	grpcListener net.Listener
	pool         *worker.Pool
	s3Client     *s3.Client
	openaiClient *openai.Client
	redisClient  *redis.Client

	// Repositories
	subtitleRepo     repository.SubtitleRepository
	summaryRepo      repository.SummaryRepository
	promptRepo       repository.PromptTemplateRepository
	userRepo         *repository.UserRepository
	userSettingsRepo *repository.UserSettingsRepository
	apiUsageRepo     repository.APIUsageRepository
	rbacRepo         *repository.RBACRepository
	youtubeTokenRepo *repository.YouTubeTokenRepository
	browserTabsRepo  *repository.BrowserTabSnapshotRepository
	chunkRepo        repository.ChunkRepository
	notebookRepo     *repository.NotebookRepository

	// Services
	storageSvc       *storage.StorageService
	statusSvc        *service.StatusService
	userSvc          *service.UserService
	userSettingsSvc  *service.UserSettingsService
	youtubeSvc       *service.YouTubeService
	youtubeTokenSvc  *service.YouTubeTokenService
	playlistSvc      *service.PlaylistService
	subtitleSvc      *service.SubtitleService
	contentSvc       *service.SubtitleContentService
	taskSvc          *task.TaskService
	summarySvc       *service.SummaryService
	providerFactory  *service.ProviderFactory
	tokenCounter     *service.TokenCounter
	chunkingStrategy *service.ChunkingStrategy
	apiUsageLogger   *service.APIUsageLogger

	// RAG Services
	embeddingSvc     *service.EmbeddingService
	ragChunkingSvc   *service.RAGChunkingService
	ragSummarySvc    *service.RAGSummaryService
	hybridSearchSvc  *service.HybridSearchService
	chatSvc          *service.ChatService
	qdrantStore      *storage.QdrantStore
	notebookSvc      *service.NotebookService
	llmRouter        *llm.Router

	// Handlers
	subtitleHandler       *handler.SubtitleHandler
	listHandler           *handler.ListHandler
	statusHandler         *handler.StatusHandler
	summaryHandler        *handler.SummaryHandler
	promptTemplateHandler *handler.PromptTemplateHandler
	adminHandler          *handler.AdminHandler
	userSettingsHandler   *handler.UserSettingsHandler
	authHandler           *handler.AuthHandler
	apiUsageHandler       *handler.APIUsageHandler
	rbacHandler           *handler.RBACHandler
	playlistHandler       *handler.PlaylistHandler
	browserTabsHandler    *handler.BrowserTabsHandler
	ragHandler            *handler.RAGHandler
	sseHandler            *handler.SSEHandler
	chatHandler           *handler.ChatHandler
	workflowHandler       *handler.WorkflowHandler
	notebookHandler       *handler.NotebookHandler

	authConfig *middleware.AuthConfig

	// Lifecycle-managed components (require Stop() on shutdown)
	loggingMiddleware   *middleware.LoggingMiddlewareInstance
	rateLimiter         *middleware.RateLimiter
	staleTaskDetector   *service.StaleTaskDetector
	workflowManager     *workflow.Manager
	statusCleanupCtx    context.Context
	statusCleanupCancel context.CancelFunc
}

// New creates a new application instance with the given configuration.
func New(configPath string) (*App, error) {
	app := &App{}

	// Load configuration
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Convert to internal config
	app.cfg = convertConfig(cfg)

	// Validate critical secrets
	if err := app.validateSecrets(); err != nil {
		return nil, err
	}

	// Initialize logger
	app.logger, err = logger.NewLogger("info")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Initialize YouTube cookies if provided
	if err := app.initYouTubeCookies(); err != nil {
		app.logger.Warn("Failed to initialize YouTube cookies", zap.Error(err))
	}

	// Initialize OpenAI client
	app.openaiClient = openai.NewClient(cfg.OpenAI.APIKey)

	// Initialize S3 client
	app.s3Client = initS3Client()
	app.logS3Status(cfg)

	// Initialize database
	if err := app.initDatabase(cfg); err != nil {
		return nil, err
	}

	// Initialize repositories
	app.initRepositories()

	// Initialize services
	if err := app.initServices(cfg); err != nil {
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	// Initialize worker pool
	app.initWorkerPool()

	// Initialize workflow manager (durable workflows)
	if err := app.initWorkflowManager(); err != nil {
		// Continue without workflow manager - not critical
		app.logger.Warn("Failed to initialize workflow manager", zap.Error(err))
	}

	// Initialize handlers
	app.initHandlers(cfg)

	// Initialize router
	app.initRouter()

	return app, nil
}

// initYouTubeCookies initializes the cookies file for yt-dlp from an environment variable.
func (app *App) initYouTubeCookies() error {
	cookiesB64 := os.Getenv("YTDL_COOKIES_B64")
	if cookiesB64 == "" {
		app.logger.Info("YTDL_COOKIES_B64 not provided, yt-dlp will work without cookies")
		return nil
	}

	// Decode base64
	cookiesData, err := base64.StdEncoding.DecodeString(cookiesB64)
	if err != nil {
		return fmt.Errorf("failed to decode YTDL_COOKIES_B64: %w", err)
	}

	// Determine cookies file path
	cookiesPath := "/tmp/yt-dlp/youtube_cookies.txt"

	// Ensure directory exists
	cookiesDir := filepath.Dir(cookiesPath)
	if err := os.MkdirAll(cookiesDir, 0755); err != nil {
		return fmt.Errorf("failed to create cookies directory: %w", err)
	}

	// Write cookies file
	if err := os.WriteFile(cookiesPath, cookiesData, 0644); err != nil {
		return fmt.Errorf("failed to write cookies file: %w", err)
	}

	app.logger.Info("YouTube cookies initialized successfully", zap.String("path", cookiesPath))

	return nil
}

// validateSecrets checks that all critical secrets are present.
func (app *App) validateSecrets() error {
	if app.cfg.Auth.SecretKey == "" {
		return fmt.Errorf("JWT_SECRET environment variable is required")
	}

	if len(app.cfg.Auth.SecretKey) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters long for security")
	}

	if app.cfg.Google.ClientID == "" {
		return fmt.Errorf("GOOGLE_CLIENT_ID environment variable is required")
	}

	if app.cfg.Google.ClientSecret == "" {
		return fmt.Errorf("GOOGLE_CLIENT_SECRET environment variable is required")
	}

	if app.cfg.Google.RedirectURL == "" {
		return fmt.Errorf("GOOGLE_REDIRECT_URL environment variable is required")
	}

	return nil
}

// logS3Status logs the S3 storage status.
func (app *App) logS3Status(cfg *config.Config) {
	if app.s3Client != nil {
		app.logger.Info("S3 storage enabled",
			zap.String("bucket", cfg.S3.Bucket),
			zap.String("endpoint", cfg.S3.Endpoint))
	} else {
		app.logger.Warn("S3 storage disabled - running in local-only mode",
			zap.String("reason", "S3 credentials not provided or invalid"))
	}
}

// initDatabase initializes the database and runs migrations.
func (app *App) initDatabase(cfg *config.Config) error {
	// Run storage scan and import into the database
	if err := setup.Setup(app.s3Client, false, app.openaiClient, cfg); err != nil {
		return fmt.Errorf("setup failed: %w", err)
	}

	// Initialize database connection
	db, err := db.InitDB(db.DatabaseConfig{
		Path: cfg.Database.Path,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	app.db = db

	// Run migrations
	migrate.RunMigrations(db)

	return nil
}

// initRepositories initializes all repositories.
func (app *App) initRepositories() {
	app.subtitleRepo = repository.NewSQLiteSubtitleRepository(app.db)
	app.summaryRepo = repository.NewSummaryRepository(app.db)
	app.promptRepo = repository.NewPromptTemplateRepository(app.db)
	app.userRepo = repository.NewUserRepository(app.db)
	app.userSettingsRepo = repository.NewUserSettingsRepository(app.db)
	app.apiUsageRepo = repository.NewAPIUsageRepository(app.db)
	app.rbacRepo = repository.NewRBACRepository(app.db)
	app.youtubeTokenRepo = repository.NewYouTubeTokenRepository(app.db)
	app.browserTabsRepo = repository.NewBrowserTabSnapshotRepository(app.db)
	app.chunkRepo = repository.NewChunkRepository(app.db)
	app.notebookRepo = repository.NewNotebookRepository(app.db)
}

// initServices initializes all services.
func (app *App) initServices(cfg *config.Config) error {
	app.storageSvc = storage.NewStorageService(app.logger)
	app.statusSvc = service.NewStatusService(app.logger, app.storageSvc)

	// Initialize Redis client (optional — if addr is empty, Redis is disabled).
	app.initRedis(cfg)

	// Start status cleanup goroutine to prevent memory leaks from unbounded status maps
	app.statusCleanupCtx, app.statusCleanupCancel = context.WithCancel(context.Background())
	go app.statusSvc.CleanupOldStatuses(app.statusCleanupCtx, 24*time.Hour)

	app.logger.Info("Started status cleanup goroutine", zap.Duration("max_age", 24*time.Hour))

	app.userSvc = service.NewUserService(app.logger, app.userRepo)
	app.userSettingsSvc = service.NewUserSettingsService(app.logger, app.userSettingsRepo)

	// Initialize YouTube service
	ytSvc, err := youtube.NewService(app.cfg.YouTube.APIKey)
	if err != nil {
		app.logger.Warn("Failed to create YouTube service, continuing without it",
			zap.Error(err),
			zap.String("reason", "API key validation or connection test failed"))
	} else {
		app.logger.Info("YouTube service created successfully")
	}

	app.youtubeSvc = service.NewYouTubeService(ytSvc)

	// Initialize YouTube Token Service (for user OAuth tokens)
	app.youtubeTokenSvc = service.NewYouTubeTokenService(
		app.youtubeTokenRepo,
		app.cfg.Google.ClientID,
		app.cfg.Google.ClientSecret,
		app.cfg.Google.RedirectURL,
		app.logger,
	)

	// Initialize Playlist Service
	app.playlistSvc = service.NewPlaylistService(
		app.youtubeTokenSvc,
		app.logger,
	)

	// Initialize SubtitleContentService first (subSvc set later via setter to break cycle)
	app.contentSvc = service.NewSubtitleContentService(app.storageSvc, nil, app.logger)

	// Initialize SubtitleService with contentSvc
	app.subtitleSvc = service.NewSubtitleService(
		app.subtitleRepo,
		app.contentSvc,
		app.youtubeSvc,
		app.cfg,
		app.db,
		app.storageSvc,
		app.logger,
	)

	// Complete the circular dependency via setter (same contentSvc instance).
	app.contentSvc.SetSubtitleSvc(app.subtitleSvc)

	// Optionally wire yt-dlp fetcher as the primary subtitle source.
	app.initYtdlpFetcher(cfg)

	// Initialize AI services
	app.providerFactory = service.NewProviderFactory(&app.cfg.AI, app.logger)

	app.tokenCounter, err = service.NewTokenCounter()
	if err != nil {
		app.logger.Error("failed to create token counter", zap.Error(err))
		return fmt.Errorf("failed to create token counter: %w", err)
	}

	app.chunkingStrategy = service.NewChunkingStrategy(
		app.tokenCounter,
		app.cfg.AI.Summarization.Chunking,
		app.logger,
	)
	app.apiUsageLogger = service.NewAPIUsageLogger(app.apiUsageRepo, app.logger)

	// Initialize summary service with new provider abstraction
	app.summarySvc = service.NewSummaryService(
		app.summaryRepo,
		app.subtitleRepo,
		app.promptRepo,
		app.storageSvc,
		app.providerFactory,
		app.tokenCounter,
		app.chunkingStrategy,
		app.apiUsageLogger,
		app.logger,
		app.cfg.AI,
		app.statusSvc,
	)

	// Initialize RAG services (if enabled)
	app.initRAGServices(cfg)

	// Initialize Notebook service if not already initialized by RAG services
	if app.notebookSvc == nil {
		app.notebookSvc = service.NewNotebookService(
			app.logger,
			app.notebookRepo,
			nil, // No embedding service when RAG is disabled
		)
		app.logger.Info("Notebook service initialized (without RAG)")
	}

	return nil
}

// initRAGServices initializes RAG services.
func (app *App) initRAGServices(cfg *config.Config) {
	if !cfg.RAG.Enabled {
		app.logger.Info("RAG services disabled in configuration")
		return
	}

	app.logger.Info("initializing RAG services")

	// Initialize Embedding Service
	var err error

	app.embeddingSvc, err = service.NewEmbeddingService(cfg.RAG.Embedding, app.logger)
	if err != nil {
		// Continue without embedding service - some RAG features may still work
		app.logger.Error("failed to create embedding service, RAG will be limited",
			zap.Error(err),
			zap.String("provider", cfg.RAG.Embedding.Provider))
	} else {
		app.logger.Info("embedding service initialized",
			zap.String("provider", app.embeddingSvc.GetProviderName()),
			zap.String("model", app.embeddingSvc.GetModel()),
			zap.Int("dimensions", app.embeddingSvc.GetDimensions()),
		)

		// When using Voyage provider, optionally wrap with Redis-backed cache.
		if strings.ToLower(cfg.RAG.Embedding.Provider) == "voyage" && app.redisClient != nil {
			voyageCfg := embedding.VoyageConfig{
				APIKey:     cfg.RAG.Embedding.APIKey,
				Model:      cfg.RAG.Embedding.Model,
				Dimensions: cfg.RAG.Embedding.Dimensions,
				BatchSize:  cfg.RAG.Embedding.BatchSize,
			}
			if voyageProvider, vErr := embedding.NewVoyageProvider(voyageCfg, app.logger); vErr == nil {
				cachedProvider := embedding.NewCachedProvider(voyageProvider, app.redisClient, app.logger)
				app.embeddingSvc.SetProvider(cachedProvider)
				app.logger.Info("Voyage embedding provider wired with Redis cache")
			} else {
				app.logger.Warn("failed to create voyage embedding provider for Redis cache", zap.Error(vErr))
			}
		}
	}

	// Initialize Qdrant Store (if embedding service is available)
	if app.embeddingSvc != nil && cfg.RAG.VectorStore.Type == "qdrant" {
		app.qdrantStore, err = storage.NewQdrantStore(
			cfg.RAG.VectorStore.Qdrant,
			app.embeddingSvc.GetDimensions(),
			app.logger,
		)
		if err != nil {
			app.logger.Error("failed to create Qdrant store, vector search will be disabled",
				zap.Error(err),
				zap.String("host", cfg.RAG.VectorStore.Qdrant.Host),
				zap.Int("port", cfg.RAG.VectorStore.Qdrant.Port))
		} else {
			// Initialize collection
			if err := app.qdrantStore.Initialize(context.Background()); err != nil {
				app.logger.Error("failed to initialize Qdrant collection", zap.Error(err))
			} else {
				app.logger.Info("Qdrant store initialized",
					zap.String("host", cfg.RAG.VectorStore.Qdrant.Host),
					zap.Int("port", cfg.RAG.VectorStore.Qdrant.Port),
					zap.String("collection", cfg.RAG.VectorStore.Qdrant.Collection))
			}
		}
	}

	// Initialize RAG Chunking Service
	app.ragChunkingSvc = service.NewRAGChunkingService(
		app.tokenCounter,
		app.chunkRepo,
		app.logger,
	)

	// Enable semantic chunking if embedding service is available
	if app.embeddingSvc != nil {
		app.ragChunkingSvc.SetEmbeddingService(app.embeddingSvc)

		if cfg.RAG.Chunking.SemanticThreshold > 0 {
			app.ragChunkingSvc.SetSemanticThreshold(float32(cfg.RAG.Chunking.SemanticThreshold))
		}

		app.logger.Info("RAG chunking service initialized with semantic chunking")
	} else {
		app.logger.Info("RAG chunking service initialized (semantic chunking disabled)")
	}

	// Initialize RAG Summary Service
	var vectorStore storage.VectorStore
	if app.qdrantStore != nil {
		vectorStore = app.qdrantStore
	}

	// Initialize Hybrid Search Service first (needed for RAG fallback)
	hybridConfig := service.DefaultHybridSearchConfig()
	app.hybridSearchSvc = service.NewHybridSearchService(
		app.embeddingSvc,
		vectorStore,
		app.chunkRepo,
		app.logger,
		hybridConfig,
	)
	app.logger.Info("Hybrid search service initialized")

	app.ragSummarySvc = service.NewRAGSummaryService(
		app.embeddingSvc,
		app.ragChunkingSvc,
		vectorStore,
		app.subtitleRepo,
		app.summaryRepo,
		app.chunkRepo,
		app.storageSvc,
		app.providerFactory,
		app.tokenCounter,
		app.apiUsageLogger,
		app.logger,
		cfg.RAG,
		cfg.AI,
	)
	// Set hybrid search for BM25 fallback
	app.ragSummarySvc.SetHybridSearchService(app.hybridSearchSvc)
	app.logger.Info("RAG summary service initialized with BM25 fallback")

	// Build and wire LLM router (optional — only when Anthropic key is configured).
	app.llmRouter = app.buildLLMRouter(cfg)
	if app.llmRouter != nil {
		app.ragSummarySvc.SetLLMRouter(app.llmRouter)
		app.logger.Info("LLM router wired into RAG summary service")
	}

	// Wire the hierarchical RAG pipeline (optional — requires Qdrant + embedding).
	var hierRetriever *retrieval.HierarchicalRetriever

	var adaptiveReranker reranker.Reranker

	var budgetMgr *retrieval.BudgetManager

	if app.qdrantStore != nil && app.embeddingSvc != nil {
		vecAdapter := service.NewQdrantVectorSearchAdapter(app.qdrantStore)
		hierRetriever = retrieval.NewHierarchicalRetriever(vecAdapter, app.embeddingSvc)

		voyageReranker := reranker.NewVoyageReranker(reranker.VoyageRerankerConfig{
			APIKey: cfg.Voyage.APIKey,
			Model:  "rerank-2.5",
		})
		adaptiveReranker = reranker.NewAdaptiveReranker(voyageReranker)
		budgetMgr = retrieval.DefaultBudgetManager()

		citFetcher := service.NewChunkCitationFetcher(app.chunkRepo, app.subtitleRepo)
		citResolver := citation.NewResolver(citFetcher)

		app.ragSummarySvc.SetHierarchicalPipeline(hierRetriever, adaptiveReranker, budgetMgr, citResolver)
		app.logger.Info("Hierarchical RAG pipeline wired (L1→L2→L3 + AdaptiveReranker + CitationResolver)")
	}

	// Initialize Chat service
	app.chatSvc = service.NewChatService(
		app.hybridSearchSvc,
		app.chunkRepo,
		app.subtitleRepo,
		app.providerFactory,
		app.tokenCounter,
		app.apiUsageLogger,
		app.logger,
		cfg.AI,
		cfg.RAG,
	)
	app.logger.Info("Chat service initialized")

	// Initialize Notebook service
	app.notebookSvc = service.NewNotebookService(
		app.logger,
		app.notebookRepo,
		app.embeddingSvc,
	)
	// Set vector store for embedding storage
	if app.qdrantStore != nil {
		app.notebookSvc.SetVectorStore(app.qdrantStore)
		app.logger.Info("Notebook service initialized with vector store")
	} else {
		app.logger.Info("Notebook service initialized (without vector store)")
	}

	// Set AI provider factory for RAG queries
	if app.providerFactory != nil {
		app.notebookSvc.SetProviderFactory(app.providerFactory)
		app.logger.Info("Notebook service initialized with AI provider factory")
	}

	// Wire hierarchical retriever into notebook service for L1→L2→L3 queries
	if hierRetriever != nil {
		app.notebookSvc.SetHierarchicalRetriever(hierRetriever)
		app.logger.Info("Notebook service wired with hierarchical retriever")
	}

	// Wire reranker + budget manager into notebook service
	if adaptiveReranker != nil {
		app.notebookSvc.SetReranker(adaptiveReranker)
		app.logger.Info("Notebook service wired with adaptive reranker")
	}

	if budgetMgr != nil {
		app.notebookSvc.SetBudgetManager(budgetMgr)
		app.logger.Info("Notebook service wired with budget manager")
	}

	// Wire LLM router into notebook service for intelligent provider routing
	if app.llmRouter != nil {
		app.notebookSvc.SetLLMRouter(app.llmRouter)
		app.logger.Info("Notebook service wired with LLM router")
	}
}

// buildLLMRouter constructs an LLM router with all configured providers.
// Returns nil when no LLM provider keys are present so callers gracefully
// degrade to the existing ProviderFactory path.
func (app *App) buildLLMRouter(cfg *config.Config) *llm.Router {
	routerCfg := llm.RouterConfig{
		Rules: llm.DefaultTierRules(),
	}

	// Anthropic / Claude
	if cfg.Anthropic.APIKey != "" {
		routerCfg.Anthropic = &llm.AnthropicConfig{
			APIKey: cfg.Anthropic.APIKey,
			Model:  cfg.Anthropic.Model,
		}
	}

	// OpenAI (reuse existing key from AI config)
	if cfg.AI.OpenAI.APIKey != "" {
		routerCfg.OpenAI = &llm.OpenAILLMConfig{
			APIKey:  cfg.AI.OpenAI.APIKey,
			BaseURL: cfg.AI.OpenAI.BaseURL,
			Model:   "gpt-4-turbo",
		}
	}

	if routerCfg.Anthropic == nil && routerCfg.OpenAI == nil && routerCfg.Gemini == nil {
		app.logger.Info("no LLM router providers configured — using ProviderFactory for generation")
		return nil
	}

	router, err := llm.NewRouter(routerCfg, app.logger)
	if err != nil {
		app.logger.Warn("failed to create LLM router, falling back to ProviderFactory", zap.Error(err))
		return nil
	}

	app.logger.Info("LLM router created")

	return router
}

// initRedis initializes the optional Redis client for embedding caching.
// If cfg.Redis.Addr is empty, Redis is disabled and app.redisClient remains nil.
func (app *App) initRedis(cfg *config.Config) {
	if cfg.Redis.Addr == "" {
		app.logger.Info("Redis disabled (REDIS_ADDR not set) — using in-memory embedding cache")
		return
	}

	app.redisClient = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	// Quick connectivity check.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := app.redisClient.Ping(ctx).Err(); err != nil {
		app.logger.Warn("Redis ping failed — disabling Redis embedding cache",
			zap.String("addr", cfg.Redis.Addr),
			zap.Error(err),
		)

		app.redisClient = nil
	} else {
		app.logger.Info("Redis connected", zap.String("addr", cfg.Redis.Addr))
	}
}

// initYtdlpFetcher wires a yt-dlp Fetcher into the SubtitleContentService when
// the ytdlp section of the config has enabled=true.
// The cookies file path is resolved in order:
//  1. cfg.Ytdlp.CookiesFile (yaml / YTDLP_COOKIES_FILE env var)
//  2. /tmp/yt-dlp/youtube_cookies.txt when YTDL_COOKIES_B64 was provided
//     (written by initYouTubeCookies earlier in startup).
func (app *App) initYtdlpFetcher(cfg *config.Config) {
	if !cfg.Ytdlp.Enabled {
		app.logger.Info("yt-dlp fetcher disabled in config")
		return
	}

	cookiesFile := cfg.Ytdlp.CookiesFile
	if cookiesFile == "" && os.Getenv("YTDL_COOKIES_B64") != "" {
		cookiesFile = "/tmp/yt-dlp/youtube_cookies.txt"
	}

	timeout := time.Duration(cfg.Ytdlp.TimeoutSeconds) * time.Second

	fetcher := ytdlp.New(ytdlp.Config{
		BinaryPath:  cfg.Ytdlp.BinaryPath,
		CookiesFile: cookiesFile,
		ProxyURL:    cfg.Ytdlp.ProxyURL,
		Timeout:     timeout,
	}, app.logger)

	app.contentSvc.SetYtdlpFetcher(fetcher)

	app.logger.Info("yt-dlp fetcher configured",
		zap.String("binary", cfg.Ytdlp.BinaryPath),
		zap.Bool("cookies", cookiesFile != ""),
		zap.Bool("proxy", cfg.Ytdlp.ProxyURL != ""))
}

// initWorkerPool initializes the worker pool and registers task handlers.
func (app *App) initWorkerPool() {
	app.pool = worker.NewPool(app.logger, app.cfg.Worker.MaxWorkers)

	// Initialize TaskService to encapsulate worker pool operations
	app.taskSvc = task.NewTaskService(app.pool, app.logger)

	// Initialize task handlers - use RAG-enabled handlers if RAG services are available
	var taskHandlers *worker.TaskHandlers
	if app.ragSummarySvc != nil {
		taskHandlers = worker.NewTaskHandlersWithRAG(
			app.logger,
			app.contentSvc,
			app.subtitleRepo,
			app.summarySvc,
			app.ragSummarySvc,
			app.userSettingsSvc,
			app.storageSvc,
			app.statusSvc.GetStateManager(),
			app.pool,
		)

		// Register RAG task handlers
		app.pool.RegisterHandler(string(worker.TaskTypeRAGProcess), taskHandlers.HandleRAGProcessTask)
		app.pool.RegisterHandler(string(worker.TaskTypeBaseSummary), taskHandlers.HandleBaseSummaryTask)
		app.pool.RegisterHandler(string(worker.TaskTypeDeepSummary), taskHandlers.HandleDeepSummaryTask)

		app.logger.Info("RAG task handlers registered")
	} else {
		taskHandlers = worker.NewTaskHandlers(
			app.logger,
			app.contentSvc,
			app.subtitleRepo,
			app.summarySvc,
			app.userSettingsSvc,
			app.storageSvc,
			app.statusSvc.GetStateManager(),
			app.pool,
		)
	}

	// Register common task handlers
	app.pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)
	app.pool.RegisterHandler(string(worker.TaskTypeSummary), taskHandlers.HandleSummaryTask)

	// Start worker pool
	go app.pool.Start()

	// Initialize and start stale task detector
	app.initStaleTaskDetector()
}

// initStaleTaskDetector initializes the stale task detector service
func (app *App) initStaleTaskDetector() {
	// Create repository adapter
	repoAdapter := NewStaleSubtitleRepositoryAdapter(app.subtitleRepo)

	// Create detector with default config
	config := service.DefaultStaleTaskDetectorConfig()

	app.staleTaskDetector = service.NewStaleTaskDetector(
		config,
		app.pool, // *worker.Pool implements WorkerPoolChecker
		repoAdapter,
		app.logger,
	)

	// Start the detector
	app.staleTaskDetector.Start()
	app.logger.Info("Stale task detector initialized and started")
}

// initWorkflowManager initializes the durable workflow engine.
func (app *App) initWorkflowManager() error {
	// Create workflow manager with all dependencies
	manager, err := workflow.NewManager(
		app.logger,
		workflow.Config{
			DatabasePath:    "storage/workflows.db",
			WorkflowWorkers: 4,
			ActivityWorkers: 8,
			StoragePath:     app.cfg.Storage.Path,
			ContentService:  app.contentSvc,
		},
		app.embeddingSvc,
		app.ragSummarySvc,
		app.ragChunkingSvc,
		app.providerFactory,
		app.notebookSvc,
	)
	if err != nil {
		return fmt.Errorf("failed to create workflow manager: %w", err)
	}

	app.workflowManager = manager

	// Start the workflow engine
	ctx := context.Background()
	if err := app.workflowManager.Start(ctx); err != nil {
		return fmt.Errorf("failed to start workflow manager: %w", err)
	}

	app.logger.Info("Workflow manager initialized and started")

	return nil
}

// initHandlers initializes all HTTP handlers.
func (app *App) initHandlers(cfg *config.Config) {
	app.subtitleHandler = handler.NewSubtitleHandler(
		app.subtitleRepo,
		app.statusSvc,
		app.subtitleSvc,
		app.taskSvc,
		app.cfg,
		app.logger,
	)

	app.listHandler = handler.NewListHandler(
		app.subtitleRepo,
		app.statusSvc,
		app.cfg,
		app.logger,
	)

	app.statusHandler = handler.NewStatusHandler(app.statusSvc, app.logger)
	app.summaryHandler = handler.NewSummaryHandler(app.summarySvc, app.pool, app.storageSvc, app.logger)
	// Set retry priority from config (defaults to "normal" if not set)
	if app.cfg.Worker.RetryPriority != "" {
		app.summaryHandler.SetRetryPriority(app.cfg.Worker.RetryPriority)
	}

	promptTemplateSvc := service.NewPromptTemplateService(app.promptRepo)
	app.promptTemplateHandler = handler.NewPromptTemplateHandler(promptTemplateSvc, app.logger)
	app.adminHandler = handler.NewAdminHandler(app.subtitleSvc, app.summarySvc, app.statusSvc, app.logger)
	app.userSettingsHandler = handler.NewUserSettingsHandler(app.userSettingsSvc, app.logger)
	app.apiUsageHandler = handler.NewAPIUsageHandler(app.apiUsageLogger, app.logger)
	app.rbacHandler = handler.NewRBACHandler(app.rbacRepo, app.userRepo, app.logger)
	app.browserTabsHandler = handler.NewBrowserTabsHandler(app.browserTabsRepo, app.logger)

	app.authConfig = middleware.NewAuthConfig(
		app.cfg.Google.ClientID,
		app.cfg.Google.ClientSecret,
		app.cfg.Google.RedirectURL,
		app.logger,
		app.userSvc,
	)
	app.authConfig.JWTSecret = app.cfg.Auth.SecretKey
	// Set RBAC checker for permission-based middleware
	app.authConfig.SetRBACChecker(app.rbacRepo)

	app.authHandler = handler.NewAuthHandler(app.authConfig, app.logger, app.userSettingsSvc, app.subtitleRepo, cfg.Auth.SecretKey, cfg.Auth.RefreshSecret, app.youtubeTokenSvc)
	app.playlistHandler = handler.NewPlaylistHandler(app.playlistSvc, app.youtubeTokenSvc, app.logger)

	// Initialize RAG handler (if RAG services are available)
	if app.ragSummarySvc != nil {
		app.ragHandler = handler.NewRAGHandler(
			app.ragSummarySvc,
			app.hybridSearchSvc,
			app.chunkRepo,
			app.pool,
			app.logger,
		)
		app.logger.Info("RAG handler initialized")

		// Initialize SSE handler for streaming summaries
		app.sseHandler = handler.NewSSEHandler(app.ragSummarySvc, app.logger)
		app.logger.Info("SSE handler initialized")
	}

	// Initialize Chat handler (if chat service is available)
	if app.chatSvc != nil {
		app.chatHandler = handler.NewChatHandler(
			app.chatSvc,
			app.logger,
		)
		app.logger.Info("Chat handler initialized")
	}

	// Initialize Workflow handler (if workflow manager is available)
	if app.workflowManager != nil {
		app.workflowHandler = handler.NewWorkflowHandler(
			app.workflowManager,
			app.logger,
		)
		// Set notebook service for source tracking
		if app.notebookSvc != nil {
			app.workflowHandler.SetNotebookService(app.notebookSvc)
		}

		app.logger.Info("Workflow handler initialized")
	}

	// Initialize Notebook handler
	app.notebookHandler = handler.NewNotebookHandler(
		app.notebookSvc,
		app.logger,
	)
	// Set workflow manager if available
	if app.workflowManager != nil {
		app.notebookHandler.SetWorkflowManager(app.workflowManager)
	}

	app.logger.Info("Notebook handler initialized")
}

// initRouter initializes the router and registers all routes.
func (app *App) initRouter() {
	app.router = chi.NewRouter()

	// Middleware
	app.router.Use(chimiddleware.Logger)
	app.router.Use(chimiddleware.Recoverer)

	// Configure CORS to allow Chrome Extensions dynamically and configured web origins
	app.router.Use(cors.Handler(cors.Options{
		AllowedOrigins: app.cfg.CORS.AllowedOrigins,
		AllowOriginFunc: func(_ *http.Request, origin string) bool {
			// Allow all chrome extensions
			if strings.HasPrefix(origin, "chrome-extension://") {
				return true
			}
			// Also allow origins from configuration
			for _, o := range app.cfg.CORS.AllowedOrigins {
				if o == "*" || o == origin {
					return true
				}
			}

			return false
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "Cookie", "Set-Cookie", "X-Requested-With"},
		ExposedHeaders:   []string{"Link", "Set-Cookie"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Register routes
	registerRoutes(app)
}

func (app *App) startGRPCServer() error {
	port := 50051
	if envPort := os.Getenv("DOWNSUB_GRPC_PORT"); envPort != "" {
		if _, err := fmt.Sscanf(envPort, "%d", &port); err != nil {
			return fmt.Errorf("invalid DOWNSUB_GRPC_PORT: %w", err)
		}
	}

	addr := fmt.Sprintf("0.0.0.0:%d", port)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen for gRPC: %w", err)
	}

	app.grpcListener = ln

	apiKey := os.Getenv("GRPC_API_KEY")

	if apiKey == "" {
		app.logger.Warn("GRPC_API_KEY not set — gRPC server is unauthenticated")
	}

	app.grpcServer = grpc.NewServer(
		grpc.UnaryInterceptor(grpcserver.APIKeyInterceptor(apiKey)),
	)

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = os.Getenv("ENV")
	}

	if env == "" {
		env = "unknown"
	}

	downsubv1.RegisterDownsubServiceServer(app.grpcServer, grpcserver.NewServer(
		app.summarySvc,
		app.subtitleSvc,
		app.contentSvc,
		app.storageSvc,
		app.logger,
		port,
		env,
	))
	reflection.Register(app.grpcServer)

	app.logger.Info("Starting gRPC server",
		zap.Int("port", port),
		zap.String("version", version.Detail()),
	)

	go func() {
		if err := app.grpcServer.Serve(ln); err != nil {
			app.logger.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()

	return nil
}

// Run starts the HTTP server and handles graceful shutdown.
func (app *App) Run() error {
	// Determine port
	port := app.cfg.Server.Port
	if envPort := os.Getenv("SERVER_PORT"); envPort != "" {
		_, _ = fmt.Sscanf(envPort, "%d", &port)
	}

	addr := fmt.Sprintf(":%d", port)
	if port == 0 {
		addr = ":0"
	}

	// Create server
	app.server = &http.Server{
		Addr:         addr,
		Handler:      app.router,
		ReadTimeout:  time.Duration(app.cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(app.cfg.Server.WriteTimeout) * time.Second,
	}

	// Start listening
	ln, err := net.Listen("tcp", app.server.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	actualPort := ln.Addr().(*net.TCPAddr).Port
	app.logger.Info("Starting server", zap.Int("port", actualPort))

	// Start server in goroutine
	go func() {
		if err := app.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			app.logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	if err := app.startGRPCServer(); err != nil {
		_ = app.Shutdown()
		return err
	}

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	return app.Shutdown()
}

// Shutdown performs a graceful shutdown of the application.
func (app *App) Shutdown() error {
	app.logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), app.cfg.Server.ShutdownTimeout)
	defer cancel()

	// Shutdown HTTP server
	if err := app.server.Shutdown(ctx); err != nil {
		app.logger.Error("Server forced to shutdown", zap.Error(err))
		return err
	}

	// Shutdown gRPC server
	if app.grpcServer != nil {
		app.grpcServer.GracefulStop()
	}

	if app.grpcListener != nil {
		_ = app.grpcListener.Close()
	}

	// Graceful stop worker pool
	app.pool.GracefulStop()

	// Stop lifecycle-managed components to prevent goroutine leaks
	if app.staleTaskDetector != nil {
		app.staleTaskDetector.Stop()
		app.logger.Info("Stopped stale task detector")
	}

	// Stop workflow manager
	if app.workflowManager != nil {
		if err := app.workflowManager.Stop(ctx); err != nil {
			app.logger.Warn("Error stopping workflow manager", zap.Error(err))
		} else {
			app.logger.Info("Stopped workflow manager")
		}
	}

	if app.statusCleanupCancel != nil {
		app.statusCleanupCancel()
		app.logger.Info("Stopped status cleanup goroutine")
	}

	if app.rateLimiter != nil {
		app.rateLimiter.Stop()
		app.logger.Info("Stopped rate limiter")
	}

	if app.loggingMiddleware != nil {
		app.loggingMiddleware.Stop()
		app.logger.Info("Stopped logging middleware")
	}

	// Close embedding service (stops cache cleanup goroutine)
	if app.embeddingSvc != nil {
		app.embeddingSvc.Close()
		app.logger.Info("Stopped embedding cache cleanup goroutine")
	}

	// Close database
	if app.db != nil {
		_ = app.db.Close()
	}

	// Sync logger
	if app.logger != nil {
		_ = app.logger.Sync()
	}

	app.logger.Info("Server exited properly")

	return nil
}

// GetRouter returns the application router (used for testing).
func (app *App) GetRouter() *chi.Mux {
	return app.router
}

// GetDB returns the database connection (used for testing).
func (app *App) GetDB() *sqlx.DB {
	return app.db
}

// convertConfig converts the external config into the internal appconfig type.
func convertConfig(cfg *config.Config) *appconfig.Config {
	aiConfig := cfg.AI
	if aiConfig.OpenAI.APIKey == "" {
		aiConfig.OpenAI.APIKey = cfg.OpenAI.APIKey
	}

	if aiConfig.DefaultProvider == "" {
		switch {
		case aiConfig.OpenRouter.APIKey != "":
			aiConfig.DefaultProvider = "openrouter"
		case aiConfig.OpenAI.APIKey != "":
			aiConfig.DefaultProvider = "openai"
		}
	}

	if aiConfig.Summarization.DefaultModel == "" {
		aiConfig.Summarization.DefaultModel = "gpt-3.5-turbo"
	}

	return &appconfig.Config{
		Anthropic: cfg.Anthropic,
		Voyage:    cfg.Voyage,
		App: appconfig.AppConfig{
			Name:    "downsub",
			Version: version.Get(),
			Env:     string(config.GetEnvironment()),
		},
		Server: appconfig.ServerConfig{
			Port:            cfg.Server.Port,
			Host:            "localhost",
			ReadTimeout:     cfg.Server.ReadTimeout,
			WriteTimeout:    cfg.Server.WriteTimeout,
			ShutdownTimeout: cfg.Server.ShutdownTimeout,
		},
		Database: appconfig.DatabaseConfig{
			Path: cfg.Database.Path,
		},
		Storage: appconfig.StorageConfig{
			Type:     "s3",
			Path:     cfg.Storage.Path,
			Endpoint: cfg.S3.Endpoint,
			Bucket:   cfg.S3.Bucket,
			Region:   cfg.S3.Region,
			CacheTTL: cfg.Storage.CacheTTL,
			Cache: appconfig.CacheConfig{
				Capacity:  cfg.Storage.Cache.Capacity,
				MaxSizeMB: cfg.Storage.Cache.MaxSizeMB,
			},
		},
		Auth: appconfig.AuthConfig{
			SecretKey:     cfg.Auth.SecretKey,
			RefreshSecret: cfg.Auth.RefreshSecret,
			TokenTTL:      cfg.Auth.TokenTTL,
		},
		Google: appconfig.GoogleConfig{
			ClientID:     cfg.Google.ClientID,
			ClientSecret: cfg.Google.ClientSecret,
			RedirectURL:  cfg.Google.RedirectURL,
		},
		OpenAI: appconfig.OpenAIConfig{
			APIKey:      cfg.OpenAI.APIKey,
			Model:       "gpt-3.5-turbo",
			Temperature: 0.7,
			MaxTokens:   2000,
		},
		AI: aiConfig,
		Worker: appconfig.WorkerConfig{
			MaxWorkers: cfg.Worker.PoolSize,
		},
		Prompt: appconfig.PromptConfig{
			Template: cfg.Prompt.DefaultTemplate,
		},
		YouTube: appconfig.YouTubeConfig{
			APIKey: cfg.YouTube.APIKey,
		},
		Summarizer: appconfig.SummarizerConfig{
			PromptTemplate: cfg.Prompt.DefaultTemplate,
			APIURL:         "https://api.openai.com/v1/chat/completions",
			APIKey:         cfg.OpenAI.APIKey,
		},
		CORS: appconfig.CORSConfig{
			AllowedOrigins: []string{
				"http://localhost:5173",
				"http://localhost:8080",
				"http://127.0.0.1:5173",
				"http://127.0.0.1:8080",
				"https://downsum-production.up.railway.app",
			},
		},
		S3: appconfig.S3Config{
			Region:      cfg.S3.Region,
			Bucket:      cfg.S3.Bucket,
			Endpoint:    cfg.S3.Endpoint,
			AccessKeyID: cfg.S3.AccessKeyID,
			SecretKey:   cfg.S3.SecretKey,
		},
		RateLimit: appconfig.RateLimitConfig{
			SubtitlesFetch: appconfig.SubtitlesFetchRateLimit{
				Requests:   cfg.RateLimit.SubtitlesFetch.Requests,
				PerSeconds: cfg.RateLimit.SubtitlesFetch.PerSeconds,
				Burst:      cfg.RateLimit.SubtitlesFetch.Burst,
			},
			BulkSubtitles: appconfig.BulkSubtitlesRateLimit{
				MaxPerHour: cfg.RateLimit.BulkSubtitles.MaxPerHour,
			},
		},
	}
}
