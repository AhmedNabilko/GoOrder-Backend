package main

import (
	"fmt"
	"os"
	"time"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/database"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
	"github.com/robaa12/goorder-backend/internal/seed"
)

func main() {
	startTime := time.Now()

	// Initialize logger
	logger.InitLogger("development")

	logger.Info("Starting GoOrder database seeding...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal(err, "Failed to load configuration")
	}

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		logger.Fatal(err, "Failed to connect to database")
	}
	defer database.Close()

	// Get database instance
	db := database.GetDB()

	// Check for existing demo data (idempotency)
	if seed.DemoDataExists(db) {
		logger.Info("Demo data already exists, skipping seeding")
		os.Exit(0)
	}

	logger.Info("Starting demo data seeding...")

	// Phase 1: Infrastructure setup complete
	// Seeding functions will be called here in dependency order in Phase 2+

	elapsed := time.Since(startTime)
	logger.Info(fmt.Sprintf("✓ Seeding completed successfully in %.2fs", elapsed.Seconds()))
}
