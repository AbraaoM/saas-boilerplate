package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application-level configuration loaded from environment variables.
type Config struct {
	AppPort     string
	DatabaseURL string
	EnableWeb   bool
	EnableAPI   bool
}

// Load reads the .env file (if present) and returns a Config.
// Values already in the environment take precedence over the .env file.
func Load() *Config {
	// godotenv.Load does not override existing env vars
	_ = godotenv.Load()

	return &Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		EnableWeb:   getEnvBool("ENABLE_WEB", true),
		EnableAPI:   getEnvBool("ENABLE_API", true),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	switch v {
	case "1", "true", "TRUE", "yes", "YES", "on", "ON":
		return true
	case "0", "false", "FALSE", "no", "NO", "off", "OFF":
		return false
	default:
		return fallback
	}
}
