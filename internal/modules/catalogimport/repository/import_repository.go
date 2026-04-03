package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	menuModels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ImportRepository handles bulk insert operations and handle existence checks for catalog import.
type ImportRepository interface {
	// ExistingHandles returns all existing item handles for a store (for append-only checks).
	ExistingHandles(ctx context.Context, storeID uuid.UUID) (map[string]uuid.UUID, error)

	// TryAcquireLock attempts to acquire a non-blocking advisory lock for a store import.
	// Returns true if lock acquired, false if another import is in progress.
	TryAcquireLock(ctx context.Context, storeID uuid.UUID) (bool, error)

	// BulkInsert inserts all catalog data in a single atomic transaction.
	// The handleMap maps handle strings to newly generated UUIDs.
	BulkInsert(ctx context.Context, storeID uuid.UUID, data *BulkInsertData) error
}

// BulkInsertData holds all resolved data ready for insertion.
type BulkInsertData struct {
	Items        []menuModels.MenuItem
	Groups       []menuModels.MenuItemOptionGroup
	Values       []menuModels.MenuItemOptionValue
	Translations BulkTranslations
	Images       []menuModels.MenuItemImage
}

// BulkTranslations holds all translation rows by entity type.
type BulkTranslations struct {
	ItemTranslations  []menuModels.MenuItemTranslation
	GroupTranslations []menuModels.MenuItemOptionGroupTranslation
	ValueTranslations []menuModels.MenuItemOptionValueTranslation
}

type gormImportRepository struct {
	db *gorm.DB
}

// NewImportRepository creates a new GORM ImportRepository.
func NewImportRepository(db *gorm.DB) ImportRepository {
	return &gormImportRepository{db: db}
}

// ExistingHandles returns a map of handle (from import_metadata) to UUID for existing items in a store.
// Since handles aren't stored in the DB directly, we look up items by store_id and return their IDs
// keyed by a synthetic handle (using a metadata table or by checking similar items).
// For append-only semantics, we check if items with similar attributes already exist.
func (r *gormImportRepository) ExistingHandles(ctx context.Context, storeID uuid.UUID) (map[string]uuid.UUID, error) {
	// We use the import_metadata table to track imported handles
	var handles []struct {
		Handle string
		ID     uuid.UUID
	}

	err := r.db.WithContext(ctx).
		Table("catalog_import_handles").
		Select("handle, entity_id AS id").
		Where("store_id = ?", storeID).
		Scan(&handles).Error

	if err != nil {
		// If table doesn't exist yet, return empty map (no existing handles)
		return make(map[string]uuid.UUID), nil
	}

	result := make(map[string]uuid.UUID, len(handles))
	for _, h := range handles {
		result[h.Handle] = h.ID
	}
	return result, nil
}

// TryAcquireLock attempts to acquire a non-blocking advisory lock for a store import.
func (r *gormImportRepository) TryAcquireLock(ctx context.Context, storeID uuid.UUID) (bool, error) {
	var locked bool
	hashKey := fmt.Sprintf("hashtext('store_catalog_import_%s')", storeID.String())

	err := r.db.WithContext(ctx).
		Raw(fmt.Sprintf("SELECT pg_try_advisory_xact_lock(%s)", hashKey)).
		Scan(&locked).Error

	if err != nil {
		return false, fmt.Errorf("failed to acquire advisory lock: %w", err)
	}

	return locked, nil
}

// BulkInsert inserts all catalog data in a single atomic transaction.
func (r *gormImportRepository) BulkInsert(ctx context.Context, storeID uuid.UUID, data *BulkInsertData) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		// Insert menu items
		for i := range data.Items {
			data.Items[i].StoreID = storeID
			if data.Items[i].ID == uuid.Nil {
				data.Items[i].ID = uuid.New()
			}
			data.Items[i].CreatedAt = now
			data.Items[i].UpdatedAt = now
			if err := tx.Omit("Translations", "Images", "OptionGroups").Create(&data.Items[i]).Error; err != nil {
				return fmt.Errorf("failed to insert menu item: %w", err)
			}
		}

		// Insert item images
		for i := range data.Images {
			data.Images[i].CreatedAt = now
			data.Images[i].UpdatedAt = now
			if err := tx.Create(&data.Images[i]).Error; err != nil {
				return fmt.Errorf("failed to insert item image: %w", err)
			}
		}

		// Insert option groups
		for i := range data.Groups {
			data.Groups[i].CreatedAt = now
			data.Groups[i].UpdatedAt = now
			if err := tx.Omit("Translations", "Values").Create(&data.Groups[i]).Error; err != nil {
				return fmt.Errorf("failed to insert option group: %w", err)
			}
		}

		// Insert option values
		for i := range data.Values {
			data.Values[i].CreatedAt = now
			data.Values[i].UpdatedAt = now
			if err := tx.Omit("Translations").Create(&data.Values[i]).Error; err != nil {
				return fmt.Errorf("failed to insert option value: %w", err)
			}
		}

		// Insert item translations
		if len(data.Translations.ItemTranslations) > 0 {
			for i := range data.Translations.ItemTranslations {
				data.Translations.ItemTranslations[i].CreatedAt = now
				data.Translations.ItemTranslations[i].UpdatedAt = now
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "menu_item_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&data.Translations.ItemTranslations).Error; err != nil {
				return fmt.Errorf("failed to insert item translations: %w", err)
			}
		}

		// Insert group translations
		if len(data.Translations.GroupTranslations) > 0 {
			for i := range data.Translations.GroupTranslations {
				data.Translations.GroupTranslations[i].CreatedAt = now
				data.Translations.GroupTranslations[i].UpdatedAt = now
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "option_group_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&data.Translations.GroupTranslations).Error; err != nil {
				return fmt.Errorf("failed to insert group translations: %w", err)
			}
		}

		// Insert value translations
		if len(data.Translations.ValueTranslations) > 0 {
			for i := range data.Translations.ValueTranslations {
				data.Translations.ValueTranslations[i].CreatedAt = now
				data.Translations.ValueTranslations[i].UpdatedAt = now
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "option_value_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&data.Translations.ValueTranslations).Error; err != nil {
				return fmt.Errorf("failed to insert value translations: %w", err)
			}
		}

		// Track imported handles for append-only checks
		if err := r.trackHandles(tx, storeID, data); err != nil {
			return fmt.Errorf("failed to track imported handles: %w", err)
		}

		return nil
	})
}

// trackHandles records which handles were imported for a store.
func (r *gormImportRepository) trackHandles(tx *gorm.DB, storeID uuid.UUID, data *BulkInsertData) error {
	// Ensure the tracking table exists
	if err := tx.Exec(`
		CREATE TABLE IF NOT EXISTS catalog_import_handles (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			store_id UUID NOT NULL,
			handle VARCHAR(255) NOT NULL,
			entity_type VARCHAR(50) NOT NULL,
			entity_id UUID NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(store_id, handle)
		)
	`).Error; err != nil {
		return err
	}

	// Insert item handles
	for _, item := range data.Items {
		if err := tx.Exec(
			"INSERT INTO catalog_import_handles (store_id, handle, entity_type, entity_id) VALUES (?, ?, ?, ?) ON CONFLICT (store_id, handle) DO NOTHING",
			storeID, item.ID.String(), "item", item.ID,
		).Error; err != nil {
			return err
		}
	}

	// Insert group handles
	for _, group := range data.Groups {
		if err := tx.Exec(
			"INSERT INTO catalog_import_handles (store_id, handle, entity_type, entity_id) VALUES (?, ?, ?, ?) ON CONFLICT (store_id, handle) DO NOTHING",
			storeID, group.ID.String(), "group", group.ID,
		).Error; err != nil {
			return err
		}
	}

	// Insert value handles
	for _, val := range data.Values {
		if err := tx.Exec(
			"INSERT INTO catalog_import_handles (store_id, handle, entity_type, entity_id) VALUES (?, ?, ?, ?) ON CONFLICT (store_id, handle) DO NOTHING",
			storeID, val.ID.String(), "value", val.ID,
		).Error; err != nil {
			return err
		}
	}

	return nil
}
