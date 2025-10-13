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
	OpenAI     OpenAIConfig     `yaml:"openai"`
	Worker     WorkerConfig     `yaml:"worker"`
	Prompt     PromptConfig     `yaml:"prompt"`
	YouTube    YouTubeConfig    `yaml:"youtube"`
	Summarizer SummarizerConfig `yaml:"summarizer"`
	CORS       struct {
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"cors"`
	GoogleOAuth2 GoogleOAuth2Config `yaml:"google_oauth2"`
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

// OpenAIConfig represents OpenAI configuration
type OpenAIConfig struct {
	APIKey      string  `yaml:"api_key"`
	Model       string  `yaml:"model"`
	Temperature float64 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
}

// WorkerConfig represents worker configuration
type WorkerConfig struct {
	MaxWorkers int `yaml:"max_workers"`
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

	if config.OpenAI.APIKey == "" {
		return fmt.Errorf("openai api key is required")
	}

	// YouTube API key is optional
	return nil
}
