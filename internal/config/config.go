package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application-level configuration loaded from environment variables.
type Config struct {
	AppPort     string
	DatabaseURL string
}

// Load reads the .env file (if present) and returns a Config.
// Values already in the environment take precedence over the .env file.
func Load() *Config {
	// godotenv.Load does not override existing env vars
	_ = godotenv.Load()

	return &Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
