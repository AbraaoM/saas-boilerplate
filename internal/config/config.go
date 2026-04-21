package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application-level configuration loaded from environment variables.
type Config struct {
	AppPort     string
	DatabaseURL string
	EnableWeb   bool
	EnableAPI   bool
	AbacatePayAPIKey      string
	AbacatePayBaseURL     string
	AbacatePayWebhookToken string
	SignupFeeCents        int64
	SignupDefaultRole     string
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
		AbacatePayAPIKey:      getEnv("ABACATEPAY_API_KEY", ""),
		AbacatePayBaseURL:     getEnv("ABACATEPAY_BASE_URL", "https://api.abacatepay.com"),
		AbacatePayWebhookToken: getEnv("ABACATEPAY_WEBHOOK_TOKEN", ""),
		SignupFeeCents:        getEnvInt64("SIGNUP_FEE_CENTS", 1990),
		SignupDefaultRole:     getEnv("SIGNUP_DEFAULT_ROLE", "viewer"),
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

func getEnvInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var out int64
	_, err := fmt.Sscan(v, &out)
	if err != nil {
		return fallback
	}
	return out
}
