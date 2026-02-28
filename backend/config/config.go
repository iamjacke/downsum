// Package config provides application configuration loading and validation.
package config

import (
	"os"
	"regexp"
	"strconv"
	"time"

	appconfig "github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/errors"
	"gopkg.in/yaml.v3"
)

// Environment represents the application environment
type Environment string

const (
	// EnvironmentDevelopment represents development environment
	EnvironmentDevelopment Environment = "DEV"
	// EnvironmentProduction represents production environment
	EnvironmentProduction Environment = "PROD"
)

// GetEnvironment returns the current environment
func GetEnvironment() Environment {
	env := os.Getenv("APP_ENV")

	if env == string(EnvironmentDevelopment) {
		return EnvironmentDevelopment
	}

	return EnvironmentProduction
}

// IsDevelopment returns true if the current environment is development
func IsDevelopment() bool {
	return GetEnvironment() == EnvironmentDevelopment
}

// Config contains all application settings
type Config struct {
	// Server settings
	Server struct {
		Port            int           `yaml:"port" env:"SERVER_PORT"`
		ReadTimeout     time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT"`
		WriteTimeout    time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT"`
		ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT"`
		FrontendURL     string        `yaml:"frontend_url" env:"FRONTEND_URL"`
	} `yaml:"server"`

	// Database settings
	Database struct {
		Host     string `yaml:"host" env:"DB_HOST"`
		Port     string `yaml:"port" env:"DB_PORT"`
		User     string `yaml:"user" env:"DB_USER"`
		Password string `yaml:"password" env:"DB_PASSWORD"`
		Name     string `yaml:"name" env:"DB_NAME"`
		SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE"`
		Path     string `yaml:"path" env:"DB_PATH"`
	} `yaml:"database"`

	// Storage settings
	Storage struct {
		Path     string        `yaml:"path" env:"STORAGE_PATH"`
		CacheTTL time.Duration `yaml:"cache_ttl" env:"CACHE_TTL"`
		Cache    struct {
			Capacity  int `yaml:"capacity" env:"CACHE_CAPACITY"`
			MaxSizeMB int `yaml:"max_size_mb" env:"CACHE_MAX_SIZE_MB"`
		} `yaml:"cache"`
	} `yaml:"storage"`

	// Auth settings
	Auth struct {
		SecretKey     string `yaml:"secret_key" env:"JWT_SECRET"`
		RefreshSecret string `yaml:"refresh_secret" env:"REFRESH_TOKEN_SECRET"`
		TokenTTL      int    `yaml:"token_ttl" env:"TOKEN_TTL"`
	} `yaml:"auth"`

	// Worker settings
	Worker struct {
		PoolSize   int `yaml:"pool_size" env:"WORKER_POOL_SIZE"`
		MaxRetries int `yaml:"max_retries" env:"WORKER_MAX_RETRIES"`
	} `yaml:"worker"`

	// S3 settings
	S3 struct {
		Region      string `yaml:"region" env:"S3_REGION"`
		Bucket      string `yaml:"bucket" env:"S3_BUCKET"`
		Endpoint    string `yaml:"endpoint" env:"S3_ENDPOINT"`
		AccessKeyID string `yaml:"access_key_id" env:"S3_ACCESS_KEY_ID"`
		SecretKey   string `yaml:"secret_key" env:"S3_SECRET_KEY"`
	} `yaml:"s3"`

	// OpenAI settings
	OpenAI struct {
		APIKey string `yaml:"api_key" env:"OPENAI_API_KEY"`
	} `yaml:"openai"`

	// Anthropic settings
	Anthropic appconfig.AnthropicConfig `yaml:"anthropic"`

	// Voyage AI settings
	Voyage appconfig.VoyageConfig `yaml:"voyage"`

	// Redis settings (optional, for embedding cache)
	Redis appconfig.RedisConfig `yaml:"redis"`

	// AI settings
	AI appconfig.AIConfig `yaml:"ai"`

	// RAG settings
	RAG appconfig.RAGConfig `yaml:"rag"`

	// Google OAuth2 settings
	Google struct {
		ClientID     string `yaml:"client_id" env:"GOOGLE_CLIENT_ID"`
		ClientSecret string `yaml:"client_secret" env:"GOOGLE_CLIENT_SECRET"`
		RedirectURL  string `yaml:"redirect_url" env:"GOOGLE_REDIRECT_URL"`
	} `yaml:"google"`

	// YouTube settings
	YouTube struct {
		APIKey       string        `yaml:"api_key" env:"YOUTUBE_API_KEY"`
		MaxRetries   int           `yaml:"max_retries" env:"YOUTUBE_MAX_RETRIES"`
		BaseTimeout  time.Duration `yaml:"base_timeout" env:"YOUTUBE_BASE_TIMEOUT"`
		RetryBackoff time.Duration `yaml:"retry_backoff" env:"YOUTUBE_RETRY_BACKOFF"`
	} `yaml:"youtube"`

	// LLM settings
	LLM struct {
		MaxTokensPerChunk int `yaml:"max_tokens_per_chunk" env:"MAX_TOKENS_PER_CHUNK"`
	} `yaml:"llm"`

	// Prompt settings
	Prompt struct {
		TemplatesPath   string `yaml:"templates_path" env:"PROMPT_TEMPLATES_PATH"`
		DefaultTemplate string `yaml:"default_template" env:"DEFAULT_PROMPT_TEMPLATE"`
	} `yaml:"prompt"`

	// Timeouts
	Timeouts struct {
		Default  time.Duration `yaml:"default_timeout" env:"DEFAULT_TIMEOUT"`
		LLM      time.Duration `yaml:"llm_timeout" env:"LLM_TIMEOUT"`
		Storage  time.Duration `yaml:"storage_timeout" env:"STORAGE_TIMEOUT"`
		Metadata time.Duration `yaml:"metadata_timeout" env:"METADATA_TIMEOUT"`
		Download time.Duration `yaml:"download_timeout" env:"DOWNLOAD_TIMEOUT"`
		Upload   time.Duration `yaml:"upload_timeout" env:"UPLOAD_TIMEOUT"`
		Summary  time.Duration `yaml:"summary_timeout" env:"SUMMARY_TIMEOUT"`
		Retry    time.Duration `yaml:"retry_timeout" env:"RETRY_TIMEOUT"`
		MaxRetry time.Duration `yaml:"max_retry_timeout" env:"MAX_RETRY_TIMEOUT"`
	} `yaml:"timeouts"`

	// Debug mode
	Debug bool `yaml:"debug" env:"DEBUG"`

	// RateLimit settings
	RateLimit struct {
		SubtitlesFetch struct {
			Requests   int `yaml:"requests"`
			PerSeconds int `yaml:"per_seconds"`
			Burst      int `yaml:"burst"`
		} `yaml:"subtitles_fetch"`
		BulkSubtitles struct {
			MaxPerHour int `yaml:"max_per_hour" env:"BULK_SUBTITLES_PER_HOUR"`
		} `yaml:"bulk_subtitles"`
		// Additional endpoints can be added here following the same pattern
	} `yaml:"rate_limit"`

	// Ytdlp settings for the yt-dlp based subtitle fetcher
	Ytdlp struct {
		Enabled        bool   `yaml:"enabled"`
		BinaryPath     string `yaml:"binary_path"`
		CookiesFile    string `yaml:"cookies_file"`
		ProxyURL       string `yaml:"proxy_url"`
		TimeoutSeconds int    `yaml:"timeout_seconds"`
	} `yaml:"ytdlp"`
}

// AppConfig is the global configuration instance
var AppConfig = &Config{}

// LoadConfig loads configuration from a YAML file and environment variables
func LoadConfig(path string) (*Config, error) {
	// Read YAML file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.NewStorageError("failed to read config file", err)
	}

	// Replace environment variables in YAML content
	data = []byte(expandEnvVars(string(data)))

	// Parse YAML
	if err := yaml.Unmarshal(data, AppConfig); err != nil {
		return nil, errors.NewValidationError("failed to parse config file", err)
	}

	// Override with environment variables
	if err := loadFromEnv(AppConfig); err != nil {
		return nil, err
	}

	// Validate configuration
	if err := validateConfig(AppConfig); err != nil {
		return nil, err
	}

	return AppConfig, nil
}

// loadFromEnv loads configuration from environment variables.
//
//nolint:unparam
func loadFromEnv(cfg *Config) error {
	// Server settings
	if port := os.Getenv("SERVER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Server.Port = p
		}
	}

	cfg.Server.FrontendURL = getEnv("FRONTEND_URL", cfg.Server.FrontendURL)

	// Database settings
	cfg.Database.Host = getEnv("DB_HOST", cfg.Database.Host)
	cfg.Database.Port = getEnv("DB_PORT", cfg.Database.Port)
	cfg.Database.User = getEnv("DB_USER", cfg.Database.User)
	cfg.Database.Password = getEnv("DB_PASSWORD", cfg.Database.Password)
	cfg.Database.Name = getEnv("DB_NAME", cfg.Database.Name)
	cfg.Database.SSLMode = getEnv("DB_SSL_MODE", cfg.Database.SSLMode)
	cfg.Database.Path = getEnv("DB_PATH", cfg.Database.Path)

	// Storage settings
	cfg.Storage.Path = getEnv("STORAGE_PATH", cfg.Storage.Path)

	if ttl := os.Getenv("CACHE_TTL"); ttl != "" {
		if d, err := time.ParseDuration(ttl); err == nil {
			cfg.Storage.CacheTTL = d
		}
	}

	// Auth settings
	cfg.Auth.SecretKey = getEnv("JWT_SECRET", cfg.Auth.SecretKey)
	cfg.Auth.RefreshSecret = getEnv("REFRESH_TOKEN_SECRET", cfg.Auth.RefreshSecret)

	if ttl := os.Getenv("TOKEN_TTL"); ttl != "" {
		if t, err := strconv.Atoi(ttl); err == nil {
			cfg.Auth.TokenTTL = t
		}
	}

	// Worker settings
	if size := os.Getenv("WORKER_POOL_SIZE"); size != "" {
		if s, err := strconv.Atoi(size); err == nil {
			cfg.Worker.PoolSize = s
		}
	}

	if retries := os.Getenv("WORKER_MAX_RETRIES"); retries != "" {
		if r, err := strconv.Atoi(retries); err == nil {
			cfg.Worker.MaxRetries = r
		}
	}

	// Rate limit settings
	if perHour := os.Getenv("BULK_SUBTITLES_PER_HOUR"); perHour != "" {
		if v, err := strconv.Atoi(perHour); err == nil {
			cfg.RateLimit.BulkSubtitles.MaxPerHour = v
		}
	}

	// S3 settings
	cfg.S3.Region = getEnv("S3_REGION", cfg.S3.Region)
	cfg.S3.Bucket = getEnv("S3_BUCKET", cfg.S3.Bucket)
	cfg.S3.Endpoint = getEnv("S3_ENDPOINT", cfg.S3.Endpoint)
	cfg.S3.AccessKeyID = getEnv("S3_ACCESS_KEY_ID", cfg.S3.AccessKeyID)
	cfg.S3.SecretKey = getEnv("S3_SECRET_KEY", cfg.S3.SecretKey)

	// OpenAI settings
	cfg.OpenAI.APIKey = getEnv("OPENAI_API_KEY", cfg.OpenAI.APIKey)

	// Anthropic settings
	cfg.Anthropic.APIKey = getEnv("ANTHROPIC_API_KEY", cfg.Anthropic.APIKey)
	cfg.Anthropic.Model = getEnv("ANTHROPIC_MODEL", cfg.Anthropic.Model)

	// Voyage AI settings
	cfg.Voyage.APIKey = getEnv("VOYAGE_API_KEY", cfg.Voyage.APIKey)
	cfg.Voyage.ModelPro = getEnv("VOYAGE_MODEL_PRO", cfg.Voyage.ModelPro)
	cfg.Voyage.ModelFree = getEnv("VOYAGE_MODEL_FREE", cfg.Voyage.ModelFree)

	// AI provider settings
	cfg.AI.DefaultProvider = getEnv("AI_DEFAULT_PROVIDER", cfg.AI.DefaultProvider)
	cfg.AI.OpenAI.APIKey = getEnv("OPENAI_API_KEY", cfg.AI.OpenAI.APIKey)
	cfg.AI.OpenAI.BaseURL = getEnv("OPENAI_BASE_URL", cfg.AI.OpenAI.BaseURL)
	cfg.AI.OpenRouter.APIKey = getEnv("OPENROUTER_API_KEY", cfg.AI.OpenRouter.APIKey)
	cfg.AI.OpenRouter.BaseURL = getEnv("OPENROUTER_BASE_URL", cfg.AI.OpenRouter.BaseURL)
	cfg.AI.Summarization.DefaultModel = getEnv("AI_SUMMARIZATION_DEFAULT_MODEL", cfg.AI.Summarization.DefaultModel)

	if maxTokens := os.Getenv("AI_SUMMARIZATION_MAX_TOKENS"); maxTokens != "" {
		if v, err := strconv.Atoi(maxTokens); err == nil {
			cfg.AI.Summarization.MaxTokens = v
		}
	}

	if temp := os.Getenv("AI_SUMMARIZATION_TEMPERATURE"); temp != "" {
		if v, err := strconv.ParseFloat(temp, 64); err == nil {
			cfg.AI.Summarization.Temperature = v
		}
	}

	// Google OAuth2 settings
	cfg.Google.ClientID = getEnv("GOOGLE_CLIENT_ID", cfg.Google.ClientID)
	cfg.Google.ClientSecret = getEnv("GOOGLE_CLIENT_SECRET", cfg.Google.ClientSecret)
	cfg.Google.RedirectURL = getEnv("GOOGLE_REDIRECT_URL", cfg.Google.RedirectURL)

	// YouTube settings
	cfg.YouTube.APIKey = getEnv("YOUTUBE_API_KEY", cfg.YouTube.APIKey)

	if retries := os.Getenv("YOUTUBE_MAX_RETRIES"); retries != "" {
		if r, err := strconv.Atoi(retries); err == nil {
			cfg.YouTube.MaxRetries = r
		}
	}

	if timeout := os.Getenv("YOUTUBE_BASE_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.YouTube.BaseTimeout = d
		}
	}

	if backoff := os.Getenv("YOUTUBE_RETRY_BACKOFF"); backoff != "" {
		if d, err := time.ParseDuration(backoff); err == nil {
			cfg.YouTube.RetryBackoff = d
		}
	}

	// LLM settings
	if tokens := os.Getenv("MAX_TOKENS_PER_CHUNK"); tokens != "" {
		if t, err := strconv.Atoi(tokens); err == nil {
			cfg.LLM.MaxTokensPerChunk = t
		}
	}

	// Prompt settings
	cfg.Prompt.TemplatesPath = getEnv("PROMPT_TEMPLATES_PATH", cfg.Prompt.TemplatesPath)
	cfg.Prompt.DefaultTemplate = getEnv("DEFAULT_PROMPT_TEMPLATE", cfg.Prompt.DefaultTemplate)

	// Debug mode
	if debug := os.Getenv("DEBUG"); debug != "" {
		cfg.Debug = debug == "true"
	}

	// RateLimit settings
	cfg.RateLimit.SubtitlesFetch.Requests = getEnvInt("SUBTITLES_FETCH_REQUESTS", cfg.RateLimit.SubtitlesFetch.Requests)
	cfg.RateLimit.SubtitlesFetch.PerSeconds = getEnvInt("SUBTITLES_FETCH_PER_SECONDS", cfg.RateLimit.SubtitlesFetch.PerSeconds)
	cfg.RateLimit.SubtitlesFetch.Burst = getEnvInt("SUBTITLES_FETCH_BURST", cfg.RateLimit.SubtitlesFetch.Burst)

	// Ytdlp settings
	cfg.Ytdlp.CookiesFile = getEnv("YTDLP_COOKIES_FILE", cfg.Ytdlp.CookiesFile)
	cfg.Ytdlp.ProxyURL = getEnv("YTDLP_PROXY_URL", cfg.Ytdlp.ProxyURL)

	if v := os.Getenv("YTDLP_ENABLED"); v == "false" {
		cfg.Ytdlp.Enabled = false
	} else if v == "true" {
		cfg.Ytdlp.Enabled = true
	}

	return nil
}

// validateConfig validates the configuration
func validateConfig(cfg *Config) error {
	if cfg.Server.Port <= 0 {
		return errors.NewValidationError("invalid server port", nil)
	}

	if cfg.Database.Host == "" && cfg.Database.Path == "" {
		return errors.NewValidationError("either database host or path is required", nil)
	}

	if cfg.Storage.Path == "" {
		return errors.NewValidationError("storage path is required", nil)
	}

	if cfg.Worker.PoolSize <= 0 {
		return errors.NewValidationError("invalid worker pool size", nil)
	}

	// S3 validation only for production or when storage type is s3
	// Check for storage type in the config if available
	if cfg.S3.Region == "" || cfg.S3.Bucket == "" {
		// Only fail if not in development mode
		if !IsDevelopment() {
			return errors.NewValidationError("S3 region and bucket are required in production", nil)
		}
	}

	// Validate AI provider if configured, otherwise fall back to legacy OpenAI config.
	if cfg.AI.DefaultProvider != "" {
		switch cfg.AI.DefaultProvider {
		case "openai":
			if cfg.AI.OpenAI.APIKey == "" && !IsDevelopment() {
				return errors.NewValidationError("OpenAI API key is required in production", nil)
			}
		case "openrouter":
			if cfg.AI.OpenRouter.APIKey == "" && !IsDevelopment() {
				return errors.NewValidationError("OpenRouter API key is required in production", nil)
			}
		default:
			return errors.NewValidationError("invalid AI provider (must be openai or openrouter)", nil)
		}
	} else if cfg.OpenAI.APIKey == "" && !IsDevelopment() {
		return errors.NewValidationError("OpenAI API key is required in production", nil)
	}

	return nil
}

// getEnv gets a value from environment variable or returns the default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}

// getEnvInt gets an integer value from environment variable or returns the default value
func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}

	return defaultValue
}

// expandEnvVars replaces ${VAR} patterns with environment variable values
func expandEnvVars(content string) string {
	re := regexp.MustCompile(`\$\{([^}]+)\}`)

	return re.ReplaceAllStringFunc(content, func(match string) string {
		// Extract variable name from ${VAR}
		varName := match[2 : len(match)-1]

		if value, exists := os.LookupEnv(varName); exists {
			return value
		}

		// Return original match if environment variable not found
		return match
	})
}
