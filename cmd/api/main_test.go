package main

import (
	"fmt"
	"testing"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

func TestConfigLoad(t *testing.T) {
	// Test if configuration loads successfully
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Server.Port == "" {
		t.Error("Server port is empty")
	}

	fmt.Printf("✓ Configuration loaded successfully\n")
	fmt.Printf("  - Server Port: %s\n", cfg.Server.Port)
	fmt.Printf("  - Environment: %s\n", cfg.Server.Environment)
	fmt.Printf("  - Database Host: %s\n", cfg.Database.Host)
	fmt.Printf("  - Database Port: %s\n", cfg.Database.Port)
}

func TestLoggerInit(t *testing.T) {
	// Test if logger initializes without error
	logger.InitLogger("development")
	logger.Info("Logger initialized successfully")
	fmt.Println("✓ Logger initialized successfully")
}
