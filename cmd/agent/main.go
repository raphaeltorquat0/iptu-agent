// Package main is the entry point for the IPTU Agent.
//
// IPTU Agent is an AI-powered assistant for Brazilian real estate data,
// built on Google's Agent Development Kit (ADK).
//
// Usage:
//
//	export GOOGLE_API_KEY=your_gemini_api_key
//	go run ./cmd/agent --console
//
// For development with mock data:
//
//	export IPTU_USE_MOCK=true
//	go run ./cmd/agent --console
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/genai"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"github.com/raphaeltorquat0/iptu-agent/internal/config"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/service"
	tools "github.com/raphaeltorquat0/iptu-agent/internal/interfaces/tool"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/tool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Setup context with graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Setup logging
	setupLogging(cfg)

	slog.Info("starting IPTU Agent",
		"version", cfg.App.Version,
		"environment", cfg.App.Environment,
	)

	// Create Gemini model
	model, err := gemini.NewModel(ctx, cfg.Gemini.Model, &genai.ClientConfig{
		APIKey: cfg.Gemini.APIKey,
	})
	if err != nil {
		return err
	}

	// Create repository (real or mock)
	repo := createRepository(cfg)

	// Create domain service
	propertySvc := service.NewPropertyService(repo)

	// Create tools
	toolProvider := tools.NewProvider(propertySvc)
	allTools, err := toolProvider.GetAllTools()
	if err != nil {
		return err
	}

	// Convert to tool.Tool slice
	toolList := make([]tool.Tool, len(allTools))
	copy(toolList, allTools)

	// Create the agent
	iptuAgent, err := llmagent.New(llmagent.Config{
		Name:        "iptu_agent",
		Description: "Agente especializado em dados imobiliários brasileiros (IPTU)",
		Model:       model,
		Instruction: SystemInstruction,
		Tools:       toolList,
	})
	if err != nil {
		return err
	}

	// Configure and run launcher
	launcherConfig := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(iptuAgent),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, launcherConfig, os.Args[1:]); err != nil {
		slog.Error("launcher error", "error", err)
		return err
	}

	return nil
}


func setupLogging(cfg *config.Config) {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level: parseLogLevel(cfg.Log.Level),
	}

	if cfg.Log.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	slog.SetDefault(slog.New(handler))
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
