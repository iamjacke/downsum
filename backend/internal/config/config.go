package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	App        AppConfig        `yaml:"app"`
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Storage    StorageConfig    `yaml:"storage"`
	Auth       AuthConfig       `yaml:"auth"`
	AI         AIConfig         `yaml:"ai"`     // NEW: Unified AI provider config
	OpenAI     OpenAIConfig     `yaml:"openai"` // DEPRECATED: kept for backward compatibility
	RAG        RAGConfig        `yaml:"rag"`    // RAG configuration
	Worker     WorkerConfig     `yaml:"worker"`
	Prompt     PromptConfig     `yaml:"prompt"`
	YouTube    YouTubeConfig    `yaml:"youtube"`
	Summarizer SummarizerConfig `yaml:"summarizer"`
	CORS       struct {
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"cors"`
	GoogleOAuth2 GoogleOAuth2Config `yaml:"google_oauth2"`
	RateLimit    RateLimitConfig    `yaml:"rate_limit"`
}

// AppConfig represents application-specific configuration
type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Env     string `yaml:"env"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port            int           `yaml:"port"`
	Host            string        `yaml:"host"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Path string `yaml:"path"`
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	Type     string        `yaml:"type"` // "local" or "s3"
	Path     string        `yaml:"path"`
	Endpoint string        `yaml:"endpoint"`
	Bucket   string        `yaml:"bucket"`
	Region   string        `yaml:"region"`
	CacheTTL time.Duration `yaml:"cache_ttl"`
	Cache    struct {
		Capacity  int `yaml:"capacity"`
		MaxSizeMB int `yaml:"max_size_mb"`
	} `yaml:"cache"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	SecretKey          string `yaml:"secret_key"`
	TokenTTL           int    `yaml:"token_ttl"`
	GoogleClientID     string `yaml:"google_client_id"`
	GoogleClientSecret string `yaml:"google_client_secret"`
	RedirectURL        string `yaml:"redirect_url"`
}

// AIConfig represents unified AI provider configuration
type AIConfig struct {
	DefaultProvider string              `yaml:"default_provider"`
	OpenAI          ProviderConfig      `yaml:"openai"`
	OpenRouter      ProviderConfig      `yaml:"openrouter"`
	Summarization   SummarizationConfig `yaml:"summarization"`
}

// ProviderConfig represents configuration for a specific AI provider
type ProviderConfig struct {
	APIKey  string        `yaml:"api_key"`
	BaseURL string        `yaml:"base_url"`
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
	DefaultModel string         `yaml:"default_model"`
	Temperature  float64        `yaml:"temperature"`
	MaxTokens    int            `yaml:"max_tokens"`
	Chunking     ChunkingConfig `yaml:"chunking"`
}

// ChunkingConfig represents chunking configuration for long content
type ChunkingConfig struct {
	Enabled        bool `yaml:"enabled"`
	ChunkSize      int  `yaml:"chunk_size"`
	ChunkOverlap   int  `yaml:"chunk_overlap"`
	Threshold      int  `yaml:"threshold"`
	MaxConcurrency int  `yaml:"max_concurrency"`
}

// OpenAIConfig represents OpenAI configuration (DEPRECATED: use AIConfig instead)
type OpenAIConfig struct {
	APIKey      string  `yaml:"api_key"`
	Model       string  `yaml:"model"`
	Temperature float64 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
}

// WorkerConfig represents worker configuration
type WorkerConfig struct {
	MaxWorkers    int    `yaml:"max_workers"`
	RetryPriority string `yaml:"retry_priority"` // "normal", "high", or "adaptive"
}

// PromptConfig represents prompt configuration
type PromptConfig struct {
	Template string `yaml:"template"`
}

// YouTubeConfig represents YouTube API configuration
type YouTubeConfig struct {
	APIKey       string `yaml:"api_key"`
	MaxRetries   int    `yaml:"max_retries"`
	BaseTimeout  int    `yaml:"base_timeout"`
	RetryBackoff int    `yaml:"retry_backoff"`
}

// RateLimitConfig represents rate limit settings
type RateLimitConfig struct {
	BulkSubtitles struct {
		MaxPerHour int `yaml:"max_per_hour"`
	} `yaml:"bulk_subtitles"`
}

// GoogleOAuth2Config represents Google OAuth2 configuration
type GoogleOAuth2Config struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

// SummarizerConfig represents summarizer configuration
type SummarizerConfig struct {
	PromptTemplate string `yaml:"prompt_template"`
	APIURL         string `yaml:"api_url"`
	APIKey         string `yaml:"api_key"`
}

// RAGConfig represents RAG (Retrieval-Augmented Generation) configuration
type RAGConfig struct {
	Enabled     bool              `yaml:"enabled"`
	VectorStore VectorStoreConfig `yaml:"vector_store"`
	Embedding   EmbeddingConfig   `yaml:"embedding"`
	Chunking    RAGChunkingConfig `yaml:"chunking"`
	Retrieval   RetrievalConfig   `yaml:"retrieval"`
	Tiers       TiersConfig       `yaml:"tiers"`
}

// VectorStoreConfig represents vector database configuration
type VectorStoreConfig struct {
	Type   string       `yaml:"type"` // "qdrant" or "pgvector"
	Qdrant QdrantConfig `yaml:"qdrant"`
}

// QdrantConfig represents Qdrant-specific configuration
type QdrantConfig struct {
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	GRPCPort   int    `yaml:"grpc_port"`
	Collection string `yaml:"collection"`
	APIKey     string `yaml:"api_key"` // Optional for cloud Qdrant
}

// EmbeddingConfig represents embedding generation configuration
type EmbeddingConfig struct {
	Provider   string              `yaml:"provider"`   // "openai" or "local"
	Model      string              `yaml:"model"`      // e.g., "text-embedding-3-small"
	Dimensions int                 `yaml:"dimensions"` // e.g., 1536
	BatchSize  int                 `yaml:"batch_size"` // Max texts per batch
	APIKey     string              `yaml:"api_key"`    // API key (can use ${ENV_VAR} syntax)
	BaseURL    string              `yaml:"base_url"`   // Custom base URL (optional)
	Cache      EmbeddingCacheConfig `yaml:"cache"`      // Cache configuration
}

// EmbeddingCacheConfig represents embedding cache configuration
type EmbeddingCacheConfig struct {
	Enabled  bool          `yaml:"enabled"`   // Enable caching (default: true)
	MaxSize  int           `yaml:"max_size"`  // Max number of embeddings to cache (default: 10000)
	TTL      time.Duration `yaml:"ttl"`       // Cache TTL (default: 24h)
}

// RAGChunkingConfig represents RAG-specific chunking configuration
type RAGChunkingConfig struct {
	Strategy           string  `yaml:"strategy"`            // "sliding_window", "semantic", "sentence"
	ChunkSize          int     `yaml:"chunk_size"`          // tokens per chunk
	ChunkOverlap       int     `yaml:"chunk_overlap"`       // overlap tokens
	PreserveTimestamps bool    `yaml:"preserve_timestamps"` // Keep timestamp info
	PreserveSpeakers   bool    `yaml:"preserve_speakers"`   // Keep speaker info
	SemanticThreshold  float64 `yaml:"semantic_threshold"`  // Similarity threshold for semantic chunking (0.0-1.0)
}

// RetrievalConfig represents RAG retrieval configuration
type RetrievalConfig struct {
	TopK              int     `yaml:"top_k"`               // chunks to retrieve
	MinRelevanceScore float64 `yaml:"min_relevance_score"` // minimum similarity
	ReRankingEnabled  bool    `yaml:"reranking_enabled"`   // use reranking model
}

// TiersConfig represents summary tier configuration
type TiersConfig struct {
	Base TierConfig `yaml:"base"`
	Deep TierConfig `yaml:"deep"`
}

// TierConfig represents configuration for a specific summary tier
type TierConfig struct {
	AutoGenerate bool          `yaml:"auto_generate"` // Generate automatically
	CacheTTL     time.Duration `yaml:"cache_ttl"`     // Cache duration
	OutputFormat string        `yaml:"output_format"` // "json" or "markdown"
}

var globalConfig *Config

// Environment represents the application environment
type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

// GetEnvironment returns the current environment
func GetEnvironment() Environment {
	if env := os.Getenv("APP_ENV"); env != "" {
		return Environment(env)
	}
	return Development
}

// LoadConfig loads the configuration from a file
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

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	config := &Config{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}

	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("error validating config: %w", err)
	}

	globalConfig = config
	return config, nil
}

// GetConfig returns the global configuration instance
func GetConfig() *Config {
	return globalConfig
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
		return fmt.Errorf("auth secret key is required")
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
			if config.AI.OpenAI.APIKey == "" {
				return fmt.Errorf("openai api key is required when using openai provider")
			}
		case "openrouter":
			if config.AI.OpenRouter.APIKey == "" {
				return fmt.Errorf("openrouter api key is required when using openrouter provider")
			}
		}
	} else if config.OpenAI.APIKey == "" {
		// Fallback to old OpenAI config for backward compatibility
		return fmt.Errorf("openai api key is required")
	}

	// YouTube API key is optional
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
