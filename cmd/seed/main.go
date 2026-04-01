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

type seedStep struct {
	name string
	run  func() (int, error)
}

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

	steps := []seedStep{
		{name: "users", run: func() (int, error) { return seed.SeedUsers(db) }},
		{name: "cities", run: func() (int, error) { return seed.SeedCities(db) }},
		{name: "city translations", run: func() (int, error) { return seed.SeedCityTranslations(db) }},
		{name: "categories", run: func() (int, error) { return seed.SeedCategories(db) }},
		{name: "category translations", run: func() (int, error) { return seed.SeedCategoryTranslations(db) }},
		{name: "stores", run: func() (int, error) { return seed.SeedStores(db) }},
		{name: "store translations", run: func() (int, error) { return seed.SeedStoreTranslations(db) }},
		{name: "driver profiles", run: func() (int, error) { return seed.SeedDriverProfiles(db) }},
		{name: "addresses", run: func() (int, error) { return seed.SeedAddresses(db) }},
		{name: "menu items", run: func() (int, error) { return seed.SeedMenuItems(db) }},
		{name: "menu item translations", run: func() (int, error) { return seed.SeedMenuItemTranslations(db) }},
		{name: "menu item images", run: func() (int, error) { return seed.SeedMenuItemImages(db) }},
		{name: "option groups", run: func() (int, error) { return seed.SeedOptionGroups(db) }},
		{name: "option group translations", run: func() (int, error) { return seed.SeedOptionGroupTranslations(db) }},
		{name: "option values", run: func() (int, error) { return seed.SeedOptionValues(db) }},
		{name: "option value translations", run: func() (int, error) { return seed.SeedOptionValueTranslations(db) }},
	}

	totalCreated := 0
	hasErrors := false

	for _, step := range steps {
		count, err := step.run()
		if err != nil {
			hasErrors = true
			logger.Error(err, fmt.Sprintf("Failed to seed %s", step.name))
			continue
		}

		totalCreated += count
		logger.Info(fmt.Sprintf("Seeded %s (created %d)", step.name, count))
	}

	elapsed := time.Since(startTime)
	if hasErrors {
		logger.Info(fmt.Sprintf("Seeding completed with errors in %.2fs", elapsed.Seconds()))
		os.Exit(1)
	}

	logger.Info(fmt.Sprintf("Total entities created in this run: %d", totalCreated))
	logger.Info(fmt.Sprintf("✓ Seeding completed successfully in %.2fs", elapsed.Seconds()))
}
