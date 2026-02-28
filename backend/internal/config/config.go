// Package config provides application configuration loading and validation.
package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config represents the application configuration
type Config struct {
	App        AppConfig        `yaml:"app"`
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Storage    StorageConfig    `yaml:"storage"`
	Auth       AuthConfig       `yaml:"auth"`
	AI         AIConfig         `yaml:"ai"`
	OpenAI     OpenAIConfig     `yaml:"openai"` // DEPRECATED: kept for backward compatibility
	Anthropic  AnthropicConfig  `yaml:"anthropic"`
	Voyage     VoyageConfig     `yaml:"voyage"`
	RAG        RAGConfig        `yaml:"rag"`
	Worker     WorkerConfig     `yaml:"worker"`
	Prompt     PromptConfig     `yaml:"prompt"`
	YouTube    YouTubeConfig    `yaml:"youtube"`
	Summarizer SummarizerConfig `yaml:"summarizer"`
	CORS       CORSConfig       `yaml:"cors"`
	Google     GoogleConfig     `yaml:"google"`
	RateLimit  RateLimitConfig  `yaml:"rate_limit"`
	S3         S3Config         `yaml:"s3"`
	Redis      RedisConfig      `yaml:"redis"`
	Debug      bool             `yaml:"debug" env:"DEBUG" env-default:"false"`
}

// AppConfig represents application-specific configuration
type AppConfig struct {
	Name    string `yaml:"name" env:"APP_NAME" env-default:"downsum"`
	Version string `yaml:"version" env:"APP_VERSION" env-default:"1.0.0"`
	Env     string `yaml:"env" env:"APP_ENV" env-default:"development"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port            int           `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	Host            string        `yaml:"host" env:"SERVER_HOST" env-default:"localhost"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT" env-default:"5s"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT" env-default:"10s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"SERVER_SHUTDOWN_TIMEOUT" env-default:"15s"`
	FrontendURL     string        `yaml:"frontend_url" env:"FRONTEND_URL" env-default:"http://localhost:5173"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Path string `yaml:"path" env:"DATABASE_PATH" env-default:"data/subtitles.db"`
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	Type     string        `yaml:"type" env:"STORAGE_TYPE" env-default:"local"`
	Path     string        `yaml:"path" env:"STORAGE_PATH" env-default:"data/storage"`
	Endpoint string        `yaml:"endpoint" env:"STORAGE_ENDPOINT"`
	Bucket   string        `yaml:"bucket" env:"STORAGE_BUCKET"`
	Region   string        `yaml:"region" env:"STORAGE_REGION" env-default:"us-east-1"`
	CacheTTL time.Duration `yaml:"cache_ttl" env:"STORAGE_CACHE_TTL" env-default:"24h"`
	Cache    CacheConfig   `yaml:"cache"`
}

// CacheConfig represents cache configuration
type CacheConfig struct {
	Capacity  int `yaml:"capacity" env:"CACHE_CAPACITY" env-default:"1000"`
	MaxSizeMB int `yaml:"max_size_mb" env:"CACHE_MAX_SIZE_MB" env-default:"100"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	SecretKey     string `yaml:"secret_key" env:"JWT_SECRET" env-required:"true"`
	RefreshSecret string `yaml:"refresh_secret" env:"REFRESH_TOKEN_SECRET"`
	TokenTTL      int    `yaml:"token_ttl" env:"AUTH_TOKEN_TTL" env-default:"3600"`
}

// GoogleConfig represents Google OAuth configuration
type GoogleConfig struct {
	ClientID     string `yaml:"client_id" env:"GOOGLE_CLIENT_ID"`
	ClientSecret string `yaml:"client_secret" env:"GOOGLE_CLIENT_SECRET"`
	RedirectURL  string `yaml:"redirect_url" env:"GOOGLE_REDIRECT_URL"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins" env:"CORS_ALLOWED_ORIGINS" env-default:"http://localhost:5173"`
}

// S3Config represents S3/object storage configuration
type S3Config struct {
	Region      string `yaml:"region" env:"S3_REGION" env-default:"us-east-1"`
	Bucket      string `yaml:"bucket" env:"S3_BUCKET"`
	Endpoint    string `yaml:"endpoint" env:"S3_ENDPOINT"`
	AccessKeyID string `yaml:"access_key_id" env:"S3_ACCESS_KEY_ID"`
	SecretKey   string `yaml:"secret_key" env:"S3_SECRET_ACCESS_KEY"`
}

// AIConfig represents unified AI provider configuration
type AIConfig struct {
	DefaultProvider string              `yaml:"default_provider" env:"AI_DEFAULT_PROVIDER" env-default:"openai"`
	OpenAI          ProviderConfig      `yaml:"openai"`
	OpenRouter      ProviderConfig      `yaml:"openrouter"`
	Summarization   SummarizationConfig `yaml:"summarization"`
}

// ProviderConfig represents configuration for a specific AI provider
type ProviderConfig struct {
	APIKey  string        `yaml:"api_key" env-default:""`
	BaseURL string        `yaml:"base_url" env-default:""`
	Models  []ModelConfig `yaml:"models"`
}

// ModelConfig represents configuration for a specific AI model
type ModelConfig struct {
	Name          string  `yaml:"name"`
	InputPrice    float64 `yaml:"input_price"`
	OutputPrice   float64 `yaml:"output_price"`
	ContextLength int     `yaml:"context_length"`
}

// SummarizationConfig represents summarization-specific configuration
type SummarizationConfig struct {
	DefaultModel string         `yaml:"default_model" env:"AI_DEFAULT_MODEL" env-default:"gpt-3.5-turbo"`
	Temperature  float64        `yaml:"temperature" env:"AI_TEMPERATURE" env-default:"0.7"`
	MaxTokens    int            `yaml:"max_tokens" env:"AI_MAX_TOKENS" env-default:"2000"`
	Chunking     ChunkingConfig `yaml:"chunking"`
}

// ChunkingConfig represents chunking configuration for long content
type ChunkingConfig struct {
	Enabled        bool `yaml:"enabled" env-default:"true"`
	ChunkSize      int  `yaml:"chunk_size" env-default:"3000"`
	ChunkOverlap   int  `yaml:"chunk_overlap" env-default:"200"`
	Threshold      int  `yaml:"threshold" env-default:"4000"`
	MaxConcurrency int  `yaml:"max_concurrency" env-default:"4"`
}

// OpenAIConfig represents OpenAI configuration (DEPRECATED: use AIConfig instead)
type OpenAIConfig struct {
	APIKey      string  `yaml:"api_key" env:"OPENAI_API_KEY"`
	Model       string  `yaml:"model" env-default:"gpt-3.5-turbo"`
	Temperature float64 `yaml:"temperature" env-default:"0.7"`
	MaxTokens   int     `yaml:"max_tokens" env-default:"2000"`
}

// WorkerConfig represents worker configuration
type WorkerConfig struct {
	PoolSize      int           `yaml:"pool_size" env:"WORKER_POOL_SIZE" env-default:"5"`
	MaxWorkers    int           `yaml:"max_workers" env:"WORKER_MAX_WORKERS" env-default:"5"`
	MaxRetries    int           `yaml:"max_retries" env:"WORKER_MAX_RETRIES" env-default:"3"`
	TaskTimeout   time.Duration `yaml:"task_timeout" env:"WORKER_TASK_TIMEOUT" env-default:"5m"`
	RetryPriority string        `yaml:"retry_priority" env:"WORKER_RETRY_PRIORITY" env-default:"normal"`
}

// PromptConfig represents prompt configuration
type PromptConfig struct {
	Template      string `yaml:"template"`
	TemplatesPath string `yaml:"templates_path" env:"PROMPT_TEMPLATES_PATH" env-default:"prompts"`
	Default       string `yaml:"default_template" env:"PROMPT_DEFAULT_TEMPLATE" env-default:"default"`
}

// YouTubeConfig represents YouTube API configuration
type YouTubeConfig struct {
	APIKey       string        `yaml:"api_key" env:"YOUTUBE_API_KEY"`
	MaxRetries   int           `yaml:"max_retries" env:"YOUTUBE_MAX_RETRIES" env-default:"3"`
	BaseTimeout  time.Duration `yaml:"base_timeout" env:"YOUTUBE_BASE_TIMEOUT" env-default:"30s"`
	RetryBackoff time.Duration `yaml:"retry_backoff" env:"YOUTUBE_RETRY_BACKOFF" env-default:"30s"`
}

// RateLimitConfig represents rate limit settings
type RateLimitConfig struct {
	SubtitlesFetch SubtitlesFetchRateLimit `yaml:"subtitles_fetch"`
	BulkSubtitles  BulkSubtitlesRateLimit  `yaml:"bulk_subtitles"`
}

// SubtitlesFetchRateLimit represents rate limit for subtitle fetching
type SubtitlesFetchRateLimit struct {
	Requests   int `yaml:"requests" env-default:"5"`
	PerSeconds int `yaml:"per_seconds" env-default:"600"`
	Burst      int `yaml:"burst" env-default:"5"`
}

// BulkSubtitlesRateLimit represents rate limit for bulk operations
type BulkSubtitlesRateLimit struct {
	MaxPerHour int `yaml:"max_per_hour" env:"RATE_LIMIT_BULK_MAX_PER_HOUR" env-default:"200"`
}

// SummarizerConfig represents summarizer configuration
type SummarizerConfig struct {
	PromptTemplate string `yaml:"prompt_template"`
	APIURL         string `yaml:"api_url" env:"SUMMARIZER_API_URL"`
	APIKey         string `yaml:"api_key" env:"SUMMARIZER_API_KEY"`
}

// AnthropicConfig represents Anthropic (Claude) provider configuration.
type AnthropicConfig struct {
	APIKey string `yaml:"api_key" env:"ANTHROPIC_API_KEY"`
	Model  string `yaml:"model" env:"ANTHROPIC_MODEL" env-default:"claude-sonnet-4-6"`
}

// VoyageConfig represents Voyage AI embedding provider configuration.
type VoyageConfig struct {
	APIKey   string `yaml:"api_key" env:"VOYAGE_API_KEY"`
	ModelPro  string `yaml:"model_pro" env:"VOYAGE_MODEL_PRO" env-default:"voyage-3"`
	ModelFree string `yaml:"model_free" env:"VOYAGE_MODEL_FREE" env-default:"voyage-3-lite"`
}

// RedisConfig represents Redis connection configuration.
// Redis is optional — if Addr is empty the Redis client will not be created
// and any features that depend on it (e.g. embedding cache) will fall back
// to in-memory caching.
type RedisConfig struct {
	Addr     string `yaml:"addr" env:"REDIS_ADDR" env-default:""`
	Password string `yaml:"password" env:"REDIS_PASSWORD"`
	DB       int    `yaml:"db" env:"REDIS_DB" env-default:"0"`
}

// RAGConfig represents RAG (Retrieval-Augmented Generation) configuration
type RAGConfig struct {
	Enabled     bool              `yaml:"enabled" env:"RAG_ENABLED" env-default:"false"`
	VectorStore VectorStoreConfig `yaml:"vector_store"`
	Embedding   EmbeddingConfig   `yaml:"embedding"`
	Chunking    RAGChunkingConfig `yaml:"chunking"`
	Retrieval   RetrievalConfig   `yaml:"retrieval"`
	Tiers       TiersConfig       `yaml:"tiers"`
}

// VectorStoreConfig represents vector database configuration
type VectorStoreConfig struct {
	Type   string       `yaml:"type" env:"VECTOR_STORE_TYPE" env-default:"qdrant"`
	Qdrant QdrantConfig `yaml:"qdrant"`
}

// QdrantConfig represents Qdrant-specific configuration
type QdrantConfig struct {
	Host       string `yaml:"host" env:"QDRANT_HOST" env-default:"localhost"`
	Port       int    `yaml:"port" env:"QDRANT_PORT" env-default:"6334"`
	GRPCPort   int    `yaml:"grpc_port" env:"QDRANT_GRPC_PORT" env-default:"6334"`
	Collection string `yaml:"collection" env:"QDRANT_COLLECTION" env-default:"subtitle_chunks"`
	APIKey     string `yaml:"api_key" env:"QDRANT_API_KEY"`
}

// EmbeddingConfig represents embedding generation configuration
type EmbeddingConfig struct {
	Provider   string               `yaml:"provider" env:"EMBEDDING_PROVIDER" env-default:"openai"`
	Model      string               `yaml:"model" env:"EMBEDDING_MODEL" env-default:"text-embedding-3-small"`
	Dimensions int                  `yaml:"dimensions" env:"EMBEDDING_DIMENSIONS" env-default:"1536"`
	BatchSize  int                  `yaml:"batch_size" env:"EMBEDDING_BATCH_SIZE" env-default:"100"`
	APIKey     string               `yaml:"api_key" env:"EMBEDDING_API_KEY"`
	BaseURL    string               `yaml:"base_url" env:"EMBEDDING_BASE_URL"`
	Cache      EmbeddingCacheConfig `yaml:"cache"`
}

// EmbeddingCacheConfig represents embedding cache configuration
type EmbeddingCacheConfig struct {
	Enabled bool          `yaml:"enabled" env-default:"true"`
	MaxSize int           `yaml:"max_size" env-default:"10000"`
	TTL     time.Duration `yaml:"ttl" env-default:"24h"`
}

// RAGChunkingConfig represents RAG-specific chunking configuration
type RAGChunkingConfig struct {
	Strategy           string  `yaml:"strategy" env:"RAG_CHUNKING_STRATEGY" env-default:"sliding_window"`
	ChunkSize          int     `yaml:"chunk_size" env:"RAG_CHUNK_SIZE" env-default:"500"`
	ChunkOverlap       int     `yaml:"chunk_overlap" env:"RAG_CHUNK_OVERLAP" env-default:"100"`
	PreserveTimestamps bool    `yaml:"preserve_timestamps" env-default:"true"`
	PreserveSpeakers   bool    `yaml:"preserve_speakers" env-default:"true"`
	SemanticThreshold  float64 `yaml:"semantic_threshold" env-default:"0.8"`
}

// RetrievalConfig represents RAG retrieval configuration
type RetrievalConfig struct {
	TopK              int     `yaml:"top_k" env:"RAG_TOP_K" env-default:"10"`
	MinRelevanceScore float64 `yaml:"min_relevance_score" env:"RAG_MIN_RELEVANCE" env-default:"0.7"`
	ReRankingEnabled  bool    `yaml:"reranking_enabled" env-default:"false"`
}

// TiersConfig represents summary tier configuration
type TiersConfig struct {
	Base TierConfig `yaml:"base"`
	Deep TierConfig `yaml:"deep"`
}

// TierConfig represents configuration for a specific summary tier
type TierConfig struct {
	AutoGenerate bool          `yaml:"auto_generate" env-default:"true"`
	CacheTTL     time.Duration `yaml:"cache_ttl" env-default:"168h"`
	OutputFormat string        `yaml:"output_format" env-default:"json"`
}

var globalConfig *Config

// Environment represents the application environment
type Environment string

const (
	// Development is the development environment identifier.
	Development Environment = "development"
	// Production is the production environment identifier.
	Production Environment = "production"
)

// GetEnvironment returns the current environment
func GetEnvironment() Environment {
	if env := os.Getenv("APP_ENV"); env != "" {
		return Environment(env)
	}

	return Development
}

// LoadConfig loads the configuration from a file using cleanenv
func LoadConfig(path string) (*Config, error) {
	// If path is not specified, use environment-specific config
	if path == "" {
		env := GetEnvironment()
		switch env {
		case Production:
			path = "config/prod.yaml"
		default:
			path = "config/dev.yaml"
		}
	}

	config := &Config{}

	// Read config from YAML file and override with env vars
	if err := cleanenv.ReadConfig(path, config); err != nil {
		return nil, fmt.Errorf("error reading config: %w", err)
	}

	// Apply environment variable overrides for nested configs that cleanenv doesn't handle well
	applyEnvOverrides(config)

	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("error validating config: %w", err)
	}

	globalConfig = config

	return config, nil
}

// applyEnvOverrides applies environment variable overrides for nested configs
func applyEnvOverrides(config *Config) {
	// OpenAI API key (can be set via env)
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		config.OpenAI.APIKey = apiKey
		if config.AI.OpenAI.APIKey == "" {
			config.AI.OpenAI.APIKey = apiKey
		}

		if config.RAG.Embedding.APIKey == "" {
			config.RAG.Embedding.APIKey = apiKey
		}
	}

	// OpenRouter API key
	if apiKey := os.Getenv("OPENROUTER_API_KEY"); apiKey != "" {
		config.AI.OpenRouter.APIKey = apiKey
	}

	// Google OAuth
	if clientID := os.Getenv("GOOGLE_CLIENT_ID"); clientID != "" {
		config.Google.ClientID = clientID
	}

	if clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET"); clientSecret != "" {
		config.Google.ClientSecret = clientSecret
	}

	if redirectURL := os.Getenv("GOOGLE_REDIRECT_URL"); redirectURL != "" {
		config.Google.RedirectURL = redirectURL
	}

	// S3 credentials
	if accessKey := os.Getenv("S3_ACCESS_KEY_ID"); accessKey != "" {
		config.S3.AccessKeyID = accessKey
	}

	if secretKey := os.Getenv("S3_SECRET_ACCESS_KEY"); secretKey != "" {
		config.S3.SecretKey = secretKey
	}

	if endpoint := os.Getenv("S3_ENDPOINT"); endpoint != "" {
		config.S3.Endpoint = endpoint
	}

	// Qdrant
	if apiKey := os.Getenv("QDRANT_API_KEY"); apiKey != "" {
		config.RAG.VectorStore.Qdrant.APIKey = apiKey
	}

	// Anthropic
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		config.Anthropic.APIKey = apiKey
	}

	if model := os.Getenv("ANTHROPIC_MODEL"); model != "" {
		config.Anthropic.Model = model
	}

	// Voyage AI
	if apiKey := os.Getenv("VOYAGE_API_KEY"); apiKey != "" {
		config.Voyage.APIKey = apiKey
	}
}

// GetConfig returns the global configuration instance
func GetConfig() *Config {
	return globalConfig
}

// GetDescription returns a description of all configuration options
func GetDescription() string {
	var cfg Config

	help, _ := cleanenv.GetDescription(&cfg, nil)

	return help
}

// MinJWTSecretLength is the minimum required length for JWT secrets
const MinJWTSecretLength = 32

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.App.Name == "" {
		return fmt.Errorf("app name is required")
	}

	if config.Server.Port <= 0 {
		return fmt.Errorf("invalid server port")
	}

	if config.Database.Path == "" {
		return fmt.Errorf("database path is required")
	}

	if config.Storage.Type == "" {
		return fmt.Errorf("storage type is required")
	}

	if config.Auth.SecretKey == "" {
		return fmt.Errorf("auth secret key is required (set JWT_SECRET env var)")
	}

	// Validate JWT secret strength
	if err := validateJWTSecret(config.Auth.SecretKey, config.App.Env); err != nil {
		return fmt.Errorf("JWT secret validation failed: %w", err)
	}

	// Validate AI configuration if present
	if config.AI.DefaultProvider != "" {
		if config.AI.DefaultProvider != "openai" && config.AI.DefaultProvider != "openrouter" {
			return fmt.Errorf("invalid AI provider: %s (must be 'openai' or 'openrouter')", config.AI.DefaultProvider)
		}

		// Validate that the default provider has an API key
		switch config.AI.DefaultProvider {
		case "openai":
			if config.AI.OpenAI.APIKey == "" && config.OpenAI.APIKey == "" {
				return fmt.Errorf("OPENAI_API_KEY is required when using openai provider")
			}
		case "openrouter":
			if config.AI.OpenRouter.APIKey == "" {
				return fmt.Errorf("OPENROUTER_API_KEY is required when using openrouter provider")
			}
		}
	}

	return nil
}

// validateJWTSecret validates the JWT secret for security requirements
func validateJWTSecret(secret string, env string) error {
	// Check minimum length
	if len(secret) < MinJWTSecretLength {
		return fmt.Errorf("JWT secret must be at least %d characters (got %d)", MinJWTSecretLength, len(secret))
	}

	// In production, enforce stronger requirements
	isProduction := env == "production" || env == "PROD" || env == string(Production)
	if isProduction {
		// Check for weak/common secrets
		weakSecrets := []string{
			"secret",
			"password",
			"changeme",
			"your-secret-key",
			"jwt-secret",
			"super-secret",
		}
		for _, weak := range weakSecrets {
			if secret == weak || secret == weak+weak {
				return fmt.Errorf("JWT secret is too weak for production")
			}
		}

		// Check entropy (must have variety of characters)
		if !hasMinimumEntropy(secret) {
			return fmt.Errorf("JWT secret lacks sufficient entropy for production (use a mix of characters)")
		}
	}

	return nil
}

// hasMinimumEntropy checks if the secret has sufficient character variety
func hasMinimumEntropy(secret string) bool {
	var hasLower, hasUpper, hasDigit, hasSpecial bool

	charSet := make(map[rune]bool)

	for _, c := range secret {
		charSet[c] = true

		switch {
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}

	// Require at least 3 character classes
	classCount := 0

	if hasLower {
		classCount++
	}

	if hasUpper {
		classCount++
	}

	if hasDigit {
		classCount++
	}

	if hasSpecial {
		classCount++
	}

	// Also require at least 12 unique characters to prevent repetition attacks
	return classCount >= 3 && len(charSet) >= 12
}

// Embedding returns the RAG embedding config (helper method)
func (c *Config) Embedding() EmbeddingConfig {
	return c.RAG.Embedding
}
