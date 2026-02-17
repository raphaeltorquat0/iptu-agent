// Package config provides centralized configuration management.
// All environment variable access must go through this package.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration.
type Config struct {
	App    AppConfig
	Gemini GeminiConfig
	IPTU   IPTUConfig
	Server ServerConfig
	Log    LogConfig
}

// AppConfig holds application-level configuration.
type AppConfig struct {
	Name        string
	Environment string
	Version     string
	Debug       bool
}

// GeminiConfig holds Gemini API configuration.
type GeminiConfig struct {
	APIKey    string
	Model     string
	MaxTokens int
}

// IPTUConfig holds IPTU API configuration.
type IPTUConfig struct {
	BaseURL        string
	APIKey         string
	Timeout        time.Duration
	UseMock        bool
	MaxRetries     int
	RetryBackoff   time.Duration
}

// ServerConfig holds server configuration.
type ServerConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level  string
	Format string // "json" or "text"
}

// Load loads configuration from environment variables.
// It validates all required fields and returns an error if any are missing.
func Load() (*Config, error) {
	cfg := &Config{}

	// App config
	cfg.App = AppConfig{
		Name:        getEnvOrDefault("APP_NAME", "iptu-agent"),
		Environment: getEnvOrDefault("APP_ENV", "development"),
		Version:     getEnvOrDefault("APP_VERSION", "0.1.0"),
		Debug:       getEnvBool("APP_DEBUG", false),
	}

	// Gemini config (required)
	geminiAPIKey := os.Getenv("GOOGLE_API_KEY")
	if geminiAPIKey == "" {
		return nil, &ConfigError{
			Field:   "GOOGLE_API_KEY",
			Message: "Gemini API key is required",
		}
	}
	cfg.Gemini = GeminiConfig{
		APIKey:    geminiAPIKey,
		Model:     getEnvOrDefault("GEMINI_MODEL", "gemini-2.5-flash"),
		MaxTokens: getEnvInt("GEMINI_MAX_TOKENS", 8192),
	}

	// IPTU config
	cfg.IPTU = IPTUConfig{
		BaseURL:      getEnvOrDefault("IPTU_API_URL", "https://api.iptuapi.com.br"),
		APIKey:       os.Getenv("IPTU_API_KEY"),
		Timeout:      getEnvDuration("IPTU_TIMEOUT", 30*time.Second),
		UseMock:      getEnvBool("IPTU_USE_MOCK", false),
		MaxRetries:   getEnvInt("IPTU_MAX_RETRIES", 3),
		RetryBackoff: getEnvDuration("IPTU_RETRY_BACKOFF", 1*time.Second),
	}

	// Server config
	cfg.Server = ServerConfig{
		Port:            getEnvInt("HTTP_PORT", 8080),
		ReadTimeout:     getEnvDuration("HTTP_READ_TIMEOUT", 30*time.Second),
		WriteTimeout:    getEnvDuration("HTTP_WRITE_TIMEOUT", 30*time.Second),
		ShutdownTimeout: getEnvDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
	}

	// Log config
	cfg.Log = LogConfig{
		Level:  getEnvOrDefault("LOG_LEVEL", "info"),
		Format: getEnvOrDefault("LOG_FORMAT", "json"),
	}

	// Validate
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	if !validEnvs[c.App.Environment] {
		return &ConfigError{
			Field:   "APP_ENV",
			Message: fmt.Sprintf("invalid environment: %s (must be development, staging, or production)", c.App.Environment),
		}
	}

	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[strings.ToLower(c.Log.Level)] {
		return &ConfigError{
			Field:   "LOG_LEVEL",
			Message: fmt.Sprintf("invalid log level: %s", c.Log.Level),
		}
	}

	return nil
}

// IsDevelopment returns true if running in development mode.
func (c *Config) IsDevelopment() bool {
	return c.App.Environment == "development"
}

// IsProduction returns true if running in production mode.
func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}

// ConfigError represents a configuration error.
type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error [%s]: %s", e.Field, e.Message)
}

// Helper functions for environment variable access.

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.ToLower(value) == "true" || value == "1"
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if i, err := strconv.Atoi(value); err == nil {
		return i
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if d, err := time.ParseDuration(value); err == nil {
		return d
	}
	return defaultValue
}
