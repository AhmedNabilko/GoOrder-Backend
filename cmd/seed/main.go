package main

import (
	"flag"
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
	resetPreserveUsers := flag.Bool("reset-preserve-users", false, "Truncate all seed data except registered users before seeding")
	flag.Parse()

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

	if *resetPreserveUsers {
		logger.Info("Resetting seed data while preserving registered users...")
		if err := seed.ResetSeedDataPreserveUsers(db); err != nil {
			logger.Fatal(err, "Failed to reset seed data")
		}
	}

	// Check for existing demo data (idempotency marker)
	if seed.DemoDataExists(db) {
		logger.Info("Demo data marker found; running idempotent reconciliation to fill any missing records")
	} else {
		logger.Info("No demo data marker found; running full seed")
	}

	steps := []seedStep{
		{name: "users", run: func() (int, error) { return seed.SeedUsers(db) }},
		{name: "cities", run: func() (int, error) { return seed.SeedCities(db) }},
		{name: "city translations", run: func() (int, error) { return seed.SeedCityTranslations(db) }},
		{name: "zones", run: func() (int, error) { return seed.SeedZones(db) }},
		{name: "zone translations", run: func() (int, error) { return seed.SeedZoneTranslations(db) }},
		{name: "categories", run: func() (int, error) { return seed.SeedCategories(db) }},
		{name: "category translations", run: func() (int, error) { return seed.SeedCategoryTranslations(db) }},
		{name: "malls", run: func() (int, error) { return seed.SeedMalls(db) }},
		{name: "mall translations", run: func() (int, error) { return seed.SeedMallTranslations(db) }},
		{name: "activities", run: func() (int, error) { return seed.SeedActivities(db) }},
		{name: "activity translations", run: func() (int, error) { return seed.SeedActivityTranslations(db) }},
		{name: "stores", run: func() (int, error) { return seed.SeedStores(db) }},
		{name: "store translations", run: func() (int, error) { return seed.SeedStoreTranslations(db) }},
		{name: "banners", run: func() (int, error) { return seed.SeedBanners(db) }},
		{name: "banner translations", run: func() (int, error) { return seed.SeedBannerTranslations(db) }},
		{name: "offers", run: func() (int, error) { return seed.SeedOffers(db) }},
		{name: "driver profiles", run: func() (int, error) { return seed.SeedDriverProfiles(db) }},
		{name: "addresses", run: func() (int, error) { return seed.SeedAddresses(db) }},
		{name: "menu items", run: func() (int, error) { return seed.SeedMenuItems(db) }},
		{name: "menu item translations", run: func() (int, error) { return seed.SeedMenuItemTranslations(db) }},
		{name: "menu item images", run: func() (int, error) { return seed.SeedMenuItemImages(db) }},
		{name: "orders", run: func() (int, error) { return seed.SeedOrders(db) }},
		{name: "option groups", run: func() (int, error) { return seed.SeedOptionGroups(db) }},
		{name: "option group translations", run: func() (int, error) { return seed.SeedOptionGroupTranslations(db) }},
		{name: "option values", run: func() (int, error) { return seed.SeedOptionValues(db) }},
		{name: "option value translations", run: func() (int, error) { return seed.SeedOptionValueTranslations(db) }},
		{name: "system translations", run: func() (int, error) { return seed.SeedSystemTranslations(db) }},
	}

	totalCreated := 0
	hasErrors := false
	successfulSteps := make([]string, 0, len(steps))
	failedSteps := make([]string, 0)

	for _, step := range steps {
		stepStart := time.Now()
		count, err := runSeedStep(step)
		if err != nil {
			hasErrors = true
			failedSteps = append(failedSteps, step.name)
			logger.Error(err, fmt.Sprintf("Failed to seed %s", step.name))
			continue
		}

		totalCreated += count
		successfulSteps = append(successfulSteps, step.name)
		logger.Info(fmt.Sprintf("Seeded %s (created %d in %.2fs)", step.name, count, time.Since(stepStart).Seconds()))
	}

	elapsed := time.Since(startTime)
	if hasErrors {
		logger.Info(fmt.Sprintf("Successful steps: %v", successfulSteps))
		logger.Info(fmt.Sprintf("Failed steps: %v", failedSteps))
		logger.Info(fmt.Sprintf("Seeding completed with errors in %.2fs", elapsed.Seconds()))
		os.Exit(1)
	}

	if totalCreated == 0 {
		logger.Info("No new entities created; demo data is already up to date")
	}
	logger.Info(fmt.Sprintf("Total entities created in this run: %d", totalCreated))
	logger.Info(fmt.Sprintf("✓ Seeding completed successfully in %.2fs", elapsed.Seconds()))
}

func runSeedStep(step seedStep) (count int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in step %s: %v", step.name, r)
		}
	}()

	return step.run()
}
