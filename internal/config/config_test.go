package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	origAPIKey := os.Getenv("GOOGLE_API_KEY")
	defer os.Setenv("GOOGLE_API_KEY", origAPIKey)

	tests := []struct {
		name    string
		envVars map[string]string
		wantErr bool
	}{
		{
			name: "valid config",
			envVars: map[string]string{
				"GOOGLE_API_KEY": "test-api-key",
				"APP_ENV":        "development",
				"LOG_LEVEL":      "info",
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			envVars: map[string]string{
				"GOOGLE_API_KEY": "",
			},
			wantErr: true,
		},
		{
			name: "invalid environment",
			envVars: map[string]string{
				"GOOGLE_API_KEY": "test-api-key",
				"APP_ENV":        "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			envVars: map[string]string{
				"GOOGLE_API_KEY": "test-api-key",
				"LOG_LEVEL":      "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear relevant env vars
			os.Unsetenv("GOOGLE_API_KEY")
			os.Unsetenv("APP_ENV")
			os.Unsetenv("LOG_LEVEL")

			// Set test env vars
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			cfg, err := Load()

			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && cfg == nil {
				t.Error("expected config to be returned")
			}
		})
	}
}

func TestGetEnvOrDefault(t *testing.T) {
	os.Setenv("TEST_VAR", "test-value")
	defer os.Unsetenv("TEST_VAR")

	if got := getEnvOrDefault("TEST_VAR", "default"); got != "test-value" {
		t.Errorf("expected test-value, got %s", got)
	}

	if got := getEnvOrDefault("NONEXISTENT", "default"); got != "default" {
		t.Errorf("expected default, got %s", got)
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"true", true},
		{"TRUE", true},
		{"1", true},
		{"false", false},
		{"0", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			os.Setenv("TEST_BOOL", tt.value)
			defer os.Unsetenv("TEST_BOOL")

			if got := getEnvBool("TEST_BOOL", false); got != tt.want {
				t.Errorf("getEnvBool(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		value   string
		def     int
		want    int
	}{
		{"42", 0, 42},
		{"", 10, 10},
		{"invalid", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			os.Setenv("TEST_INT", tt.value)
			defer os.Unsetenv("TEST_INT")

			if got := getEnvInt("TEST_INT", tt.def); got != tt.want {
				t.Errorf("getEnvInt(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestGetEnvDuration(t *testing.T) {
	tests := []struct {
		value string
		def   time.Duration
		want  time.Duration
	}{
		{"5s", 10 * time.Second, 5 * time.Second},
		{"1m", 10 * time.Second, 1 * time.Minute},
		{"", 10 * time.Second, 10 * time.Second},
		{"invalid", 10 * time.Second, 10 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			os.Setenv("TEST_DUR", tt.value)
			defer os.Unsetenv("TEST_DUR")

			if got := getEnvDuration("TEST_DUR", tt.def); got != tt.want {
				t.Errorf("getEnvDuration(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	cfg := &Config{App: AppConfig{Environment: "development"}}
	if !cfg.IsDevelopment() {
		t.Error("expected IsDevelopment to be true")
	}

	cfg.App.Environment = "production"
	if cfg.IsDevelopment() {
		t.Error("expected IsDevelopment to be false")
	}
}

func TestConfig_IsProduction(t *testing.T) {
	cfg := &Config{App: AppConfig{Environment: "production"}}
	if !cfg.IsProduction() {
		t.Error("expected IsProduction to be true")
	}

	cfg.App.Environment = "development"
	if cfg.IsProduction() {
		t.Error("expected IsProduction to be false")
	}
}
