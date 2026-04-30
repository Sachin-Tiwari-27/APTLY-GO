package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all runtime configuration. Values are read from environment
// variables so providers can be hot-swapped without code changes (PRD §4.2).
type Config struct {
	// Server
	Port string

	// Database
	DatabaseURL string

	// Redis
	RedisAddr     string
	RedisPassword string

	// JWT
	JWTSecret          string
	JWTExpiryHours     int

	// AI providers  (never hardcode model names — always from env)
	GeminiAPIKey       string
	GeminiModel        string
	OpenRouterAPIKey   string
	OpenRouterModel    string
	NvidiaAPIKey       string
	NvidiaModel        string
	EmbeddingModel     string

	// Rate limits
	AICallsPerUserPerDay    int
	AIConcurrentPerJourney  int

	// Storage
	UploadDir string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:                   getEnv("PORT", "8080"),
		DatabaseURL:            mustEnv("DATABASE_URL"),
		RedisAddr:              getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:          getEnv("REDIS_PASSWORD", ""),
		JWTSecret:              mustEnv("JWT_SECRET"),
		JWTExpiryHours:         getEnvInt("JWT_EXPIRY_HOURS", 72),
		GeminiAPIKey:           mustEnv("GEMINI_API_KEY"),
		GeminiModel:            getEnv("GEMINI_MODEL", "gemini-1.5-pro"),
		OpenRouterAPIKey:       mustEnv("OPENROUTER_API_KEY"),
		OpenRouterModel:        getEnv("OPENROUTER_MODEL", "mistralai/mistral-7b-instruct"),
		NvidiaAPIKey:           mustEnv("NVIDIA_API_KEY"),
		NvidiaModel:            getEnv("NVIDIA_MODEL", "meta/llama3-70b-instruct"),
		EmbeddingModel:         getEnv("EMBEDDING_MODEL", "BAAI/bge-m3"),
		AICallsPerUserPerDay:   getEnvInt("AI_CALLS_PER_USER_PER_DAY", 100),
		AIConcurrentPerJourney: getEnvInt("AI_CONCURRENT_PER_JOURNEY", 10),
		UploadDir:              getEnv("UPLOAD_DIR", "./uploads"),
	}
	return cfg, nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
