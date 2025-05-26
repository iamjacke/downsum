package config

import (
	"os"
)

type Config struct {
	DBPath       string
	ServerPort   string
	ForceRefresh bool
}

var AppConfig *Config

func Init() *Config {
	AppConfig = &Config{
		DBPath:       getEnv("DB_PATH", "../storage/subtitles.db"),
		ServerPort:   getEnv("PORT", "8080"),
		ForceRefresh: os.Getenv("FORCE") != "",
	}

	return AppConfig
}

func getEnv(key string, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
