package main

import (
	"log/slog"

	"github.com/raphaeltorquat0/iptu-agent/internal/config"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
	"github.com/raphaeltorquat0/iptu-agent/internal/infrastructure/api"
)

// createRepository creates the appropriate repository implementation.
// Wraps with tracing in production.
func createRepository(cfg *config.Config) port.PropertyRepository {
	var repo port.PropertyRepository

	if cfg.IPTU.UseMock {
		slog.Info("using mock IPTU client for development")
		repo = api.NewMockClient()
	} else {
		slog.Info("using real IPTU API client",
			"base_url", cfg.IPTU.BaseURL,
		)
		repo = api.NewClient(cfg.IPTU)
	}

	// Wrap with tracing in non-development environments
	if !cfg.IsDevelopment() {
		repo = api.NewTracedClient(repo, slog.Default())
	}

	return repo
}
