package seed

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

var resetPreserveTables = map[string]struct{}{
	"users":             {},
	"goose_db_version":  {},
	"schema_migrations": {},
	"spatial_ref_sys":   {},
}

// ResetSeedDataPreserveUsers removes all seeded application data while keeping registered users intact.
func ResetSeedDataPreserveUsers(db *gorm.DB) error {
	var tableNames []string
	if err := db.Raw(`
		SELECT tablename
		FROM pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename
	`).Scan(&tableNames).Error; err != nil {
		return fmt.Errorf("failed to list public tables: %w", err)
	}

	truncatedTables := make([]string, 0, len(tableNames))
	for _, tableName := range tableNames {
		if _, preserve := resetPreserveTables[tableName]; preserve {
			continue
		}
		truncatedTables = append(truncatedTables, quoteIdentifier(tableName))
	}

	if len(truncatedTables) == 0 {
		return nil
	}

	query := fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", strings.Join(truncatedTables, ", "))
	if err := db.Exec(query).Error; err != nil {
		return fmt.Errorf("failed truncating non-user seed tables: %w", err)
	}

	return nil
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
