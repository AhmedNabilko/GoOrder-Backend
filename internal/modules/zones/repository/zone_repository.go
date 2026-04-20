package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/zones/models"
	"gorm.io/gorm"
)

// ListFilter defines query parameters for listing zones.
type ListFilter struct {
	CityID *uuid.UUID // optional filter by city id
	Search string     // optional prefix search on name
	Page   int
	Limit  int
}

// ZoneRepository defines DB ops for zones.
type ZoneRepository interface {
	Create(ctx context.Context, zone *models.Zone) error
	// CreateWithTranslations creates a Zone and its translations inside a single transaction.
	CreateWithTranslations(ctx context.Context, zone *models.Zone, translations []models.ZoneTranslation) error
	// GetByID fetches a zone by ID (without translation name).
	GetByID(ctx context.Context, id uuid.UUID) (*models.Zone, error)
	// GetByIDWithLang fetches a zone by ID and resolves the `name` translation
	// for the requested language. If the requested language translation is
	// not available, it falls back to English. Returns the Zone and the
	// resolved name string.
	GetByIDWithLang(ctx context.Context, id uuid.UUID, lang string) (*models.Zone, string, error)
	List(ctx context.Context, filter ListFilter) ([]models.Zone, int64, error)
	Update(ctx context.Context, zone *models.Zone) error
	// CreateTranslations inserts zone translation rows. It must include both "en" and "ar" translations.
	CreateTranslations(ctx context.Context, translations []models.ZoneTranslation) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// GORMZoneRepository is the GORM implementation.
type GORMZoneRepository struct {
	db *gorm.DB
}

// NewZoneRepository creates a new GORMZoneRepository.
func NewZoneRepository(db *gorm.DB) ZoneRepository {
	return &GORMZoneRepository{db: db}
}

// Create inserts a new zone record.
func (r *GORMZoneRepository) Create(ctx context.Context, zone *models.Zone) error {
	return r.db.WithContext(ctx).Create(zone).Error
}

// CreateWithTranslations creates a Zone and its ZoneTranslation rows in one transaction.
func (r *GORMZoneRepository) CreateWithTranslations(ctx context.Context, zone *models.Zone, translations []models.ZoneTranslation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(zone).Error; err != nil {
			return err
		}

		// assign the persisted zone ID to each translation and set Field if empty
		for i := range translations {
			translations[i].ZoneID = zone.ID
			if translations[i].Field == "" {
				translations[i].Field = "name"
			}
		}

		if len(translations) > 0 {
			if err := tx.Create(&translations).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Update saves changes to an existing zone's scalar fields.
func (r *GORMZoneRepository) Update(ctx context.Context, zone *models.Zone) error {
	return r.db.WithContext(ctx).Save(zone).Error
}

// Delete soft-deletes a zone by ID.
func (r *GORMZoneRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.Zone{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetByID fetches a zone by ID and preloads the City relation.
func (r *GORMZoneRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Zone, error) {
	var z models.Zone
	// Explicitly exclude soft-deleted records to ensure deleted zones are not returned.
	err := r.db.WithContext(ctx).Preload("City").Where("deleted_at IS NULL").First(&z, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &z, nil
}

// GetByIDWithLang fetches a zone and resolves its `name` translation for the
// requested language. Falls back to English if the requested language is not
// available. Returns the zone and the resolved name string.
func (r *GORMZoneRepository) GetByIDWithLang(ctx context.Context, id uuid.UUID, lang string) (*models.Zone, string, error) {
	// First fetch the main zone record including City relation.
	z, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, "", err
	}

	// Try to fetch translation for requested language.
	var tr models.ZoneTranslation
	tx := r.db.WithContext(ctx).Where("zone_id = ? AND field = ? AND lang = ?", id, "name", lang).First(&tr)
	if tx.Error == nil {
		return z, tr.Value, nil
	}
	if tx.Error != nil && tx.Error != gorm.ErrRecordNotFound {
		return nil, "", tx.Error
	}

	// Fallback to English
	tx2 := r.db.WithContext(ctx).Where("zone_id = ? AND field = ? AND lang = ?", id, "name", "en").First(&tr)
	if tx2.Error == nil {
		return z, tr.Value, nil
	}
	if tx2.Error != nil && tx2.Error != gorm.ErrRecordNotFound {
		return nil, "", tx2.Error
	}

	// No translation found; return empty name
	return z, "", nil
}

// List returns paginated zones, optionally filtered by city id.
func (r *GORMZoneRepository) List(ctx context.Context, filter ListFilter) ([]models.Zone, int64, error) {
	// Start query and explicitly filter out soft-deleted rows.
	q := r.db.WithContext(ctx).Model(&models.Zone{}).Where("deleted_at IS NULL")

	if filter.CityID != nil {
		q = q.Where("city_id = ?", *filter.CityID)
	}

	// Use a prefix LIKE query (`name LIKE 'prefix%'`) so PostgreSQL can
	// utilize a b-tree index built with `varchar_pattern_ops` for efficient
	if filter.Search != "" {
		q = q.Where("name LIKE ?", filter.Search+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		offset := 0
		if filter.Page > 0 {
			offset = (filter.Page - 1) * filter.Limit
		}
		q = q.Offset(offset).Limit(filter.Limit)
	}

	var rows []models.Zone
	if err := q.Preload("City").Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// CreateTranslations inserts multiple ZoneTranslation rows in a single operation.
func (r *GORMZoneRepository) CreateTranslations(ctx context.Context, translations []models.ZoneTranslation) error {
	if len(translations) == 0 {
		return nil
	}

	// Use a transaction for safety and bulk create for efficiency.
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Create(&translations).Error
	})
}
