package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds validated runtime configuration loaded from environment variables.
type Config struct {
	Env                string
	HTTPAddr           string
	LogLevel           string
	LogFormat          string
	DatabaseURL        string
	AutoMigrate        bool
	DevUserEmail       string
	DevAPIToken        string
	AllowedTargetHosts []string
	CORSAllowedOrigins []string
	HealthTimeout      time.Duration
}

// Load reads and validates configuration strictly from environment variables.
func Load() (Config, error) {
	healthSeconds := envInt("CHAOSLAB_HEALTH_TIMEOUT_SECONDS", 3)
	if healthSeconds < 1 || healthSeconds > 30 {
		return Config{}, fmt.Errorf("CHAOSLAB_HEALTH_TIMEOUT_SECONDS must be between 1 and 30")
	}

	cfg := Config{
		Env:                envOrDefault("CHAOSLAB_ENV", "local"),
		HTTPAddr:           envOrDefault("CHAOSLAB_HTTP_ADDR", ":8080"),
		LogLevel:           envOrDefault("CHAOSLAB_LOG_LEVEL", "info"),
		LogFormat:          envOrDefault("CHAOSLAB_LOG_FORMAT", "text"),
		DatabaseURL:        os.Getenv("CHAOSLAB_DATABASE_URL"),
		AutoMigrate:        envBool("CHAOSLAB_AUTO_MIGRATE", true),
		DevUserEmail:       strings.TrimSpace(os.Getenv("CHAOSLAB_DEV_USER_EMAIL")),
		DevAPIToken:        strings.TrimSpace(os.Getenv("CHAOSLAB_DEV_API_TOKEN")),
		AllowedTargetHosts: splitCSV(envOrDefault("CHAOSLAB_ALLOWED_TARGET_HOSTS", "localhost,127.0.0.1")),
		CORSAllowedOrigins: splitCSV(envOrDefault("CHAOSLAB_CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		HealthTimeout:      time.Duration(healthSeconds) * time.Second,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("CHAOSLAB_DATABASE_URL is required")
	}
	if len(cfg.AllowedTargetHosts) == 0 {
		return Config{}, fmt.Errorf("CHAOSLAB_ALLOWED_TARGET_HOSTS must contain at least one host or CIDR")
	}
	if (cfg.DevUserEmail == "") != (cfg.DevAPIToken == "") {
		return Config{}, fmt.Errorf("CHAOSLAB_DEV_USER_EMAIL and CHAOSLAB_DEV_API_TOKEN must be set together")
	}
	if cfg.DevAPIToken != "" && len(cfg.DevAPIToken) < 8 {
		return Config{}, fmt.Errorf("CHAOSLAB_DEV_API_TOKEN must be at least 8 characters")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
