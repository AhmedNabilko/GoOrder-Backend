package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/zones/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListFilter defines query parameters for listing zones.
type ListFilter struct {
	CityID  *uuid.UUID // optional filter by city id
	Search  string     // optional prefix search on name
	Page    int
	Limit   int
	SortBy  string // sort field: created_at, name
	SortDir string // sort direction: asc, desc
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
	// GetByIDWithTranslations fetches a zone and all its translations.
	GetByIDWithTranslations(ctx context.Context, id uuid.UUID) (*models.Zone, []models.ZoneTranslation, error)
	List(ctx context.Context, filter ListFilter) ([]models.Zone, int64, error)
	// ListWithLang returns paginated zones with resolved `name` for preferred lang.
	ListWithLang(ctx context.Context, filter ListFilter, lang string) ([]models.Zone, []string, int64, error)
	Update(ctx context.Context, zone *models.Zone) error
	GetZoneMetrics(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]ZoneMetrics, error)
	// CreateTranslations inserts zone translation rows. It must include both "en" and "ar" translations.
	CreateTranslations(ctx context.Context, translations []models.ZoneTranslation) error
	// UpsertTranslations inserts or updates ZoneTranslation rows using
	// the (zone_id, field, lang) unique constraint.
	UpsertTranslations(ctx context.Context, translations []models.ZoneTranslation) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// GORMZoneRepository is the GORM implementation.
type GORMZoneRepository struct {
	db *gorm.DB
}

type ZoneMetrics struct {
	StoresCount int
	MallsCount  int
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

// GetByIDWithTranslations fetches a zone and its translations.
func (r *GORMZoneRepository) GetByIDWithTranslations(ctx context.Context, id uuid.UUID) (*models.Zone, []models.ZoneTranslation, error) {
	z, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	var translations []models.ZoneTranslation
	if err := r.db.WithContext(ctx).Where("zone_id = ?", id).Find(&translations).Error; err != nil {
		return nil, nil, err
	}

	return z, translations, nil
}

// List returns paginated zones, optionally filtered by city id.
func (r *GORMZoneRepository) List(ctx context.Context, filter ListFilter) ([]models.Zone, int64, error) {
	// Start query and explicitly filter out soft-deleted rows.
	q := r.db.WithContext(ctx).Model(&models.Zone{}).Where("zones.deleted_at IS NULL")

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
	if err := q.Preload("City").Preload("City.Translations").Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// ListWithLang returns paginated zones and their resolved `name` values
// for the requested language (falls back to English if missing).
func (r *GORMZoneRepository) ListWithLang(ctx context.Context, filter ListFilter, lang string) ([]models.Zone, []string, int64, error) {
	// Build base query for zones
	q := r.db.WithContext(ctx).Model(&models.Zone{}).Where("zones.deleted_at IS NULL")

	if filter.CityID != nil {
		q = q.Where("city_id = ?", *filter.CityID)
	}

	// If search provided, filter zones whose translations match the prefix (case-insensitive)
	if filter.Search != "" {
		term := strings.ToLower(filter.Search) + "%"
		q = q.Where("zones.id IN (?)",
			r.db.Model(&models.ZoneTranslation{}).
				Select("zone_id").
				Where("LOWER(value) LIKE ? AND zone_translations.deleted_at IS NULL", term),
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}

	if filter.Limit > 0 {
		offset := 0
		if filter.Page > 0 {
			offset = (filter.Page - 1) * filter.Limit
		}
		q = q.Offset(offset).Limit(filter.Limit)
	}

	// Now select zones plus resolved name using LEFT JOINs
	type zoneWithName struct {
		models.Zone
		Name string `gorm:"column:name"`
	}

	var rows []zoneWithName
	err := q.Select("zones.*, COALESCE(tr_req.value, tr_en.value) AS name").
		Joins("LEFT JOIN zone_translations tr_req ON tr_req.zone_id = zones.id AND tr_req.field = ? AND tr_req.lang = ?", "name", lang).
		Joins("LEFT JOIN zone_translations tr_en ON tr_en.zone_id = zones.id AND tr_en.field = ? AND tr_en.lang = ?", "name", "en").
		Preload("City").
		Preload("City.Translations").
		Order(r.resolveZoneSort(filter.SortBy, filter.SortDir)).
		Find(&rows).Error
	if err != nil {
		return nil, nil, 0, err
	}

	zones := make([]models.Zone, 0, len(rows))
	names := make([]string, 0, len(rows))
	for _, r0 := range rows {
		zones = append(zones, r0.Zone)
		names = append(names, r0.Name)
	}

	return zones, names, total, nil
}

// GetZoneMetrics returns store and mall counts for the provided zone IDs.
func (r *GORMZoneRepository) GetZoneMetrics(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]ZoneMetrics, error) {
	metrics := make(map[uuid.UUID]ZoneMetrics, len(zoneIDs))
	if len(zoneIDs) == 0 {
		return metrics, nil
	}

	type zoneMetricRow struct {
		ZoneID      uuid.UUID `gorm:"column:zone_id"`
		StoresCount int       `gorm:"column:stores_count"`
		MallsCount  int       `gorm:"column:malls_count"`
	}

	var rows []zoneMetricRow
	err := r.db.WithContext(ctx).
		Table("zones").
		Select(`
			zones.id AS zone_id,
			COALESCE(store_counts.stores_count, 0) AS stores_count,
			COALESCE(mall_counts.malls_count, 0) AS malls_count
		`).
		Joins(`
			LEFT JOIN (
				SELECT zone_id, COUNT(*) AS stores_count
				FROM stores
				WHERE deleted_at IS NULL AND zone_id IS NOT NULL
				GROUP BY zone_id
			) AS store_counts ON store_counts.zone_id = zones.id
		`).
		Joins(`
			LEFT JOIN (
				SELECT zone_id, COUNT(*) AS malls_count
				FROM malls
				WHERE deleted_at IS NULL AND zone_id IS NOT NULL
				GROUP BY zone_id
			) AS mall_counts ON mall_counts.zone_id = zones.id
		`).
		Where("zones.id IN ? AND zones.deleted_at IS NULL", zoneIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		metrics[row.ZoneID] = ZoneMetrics{StoresCount: row.StoresCount, MallsCount: row.MallsCount}
	}

	return metrics, nil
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

// UpsertTranslations inserts or updates ZoneTranslation rows using the
// (zone_id, field, lang) unique constraint.
func (r *GORMZoneRepository) UpsertTranslations(ctx context.Context, translations []models.ZoneTranslation) error {
	if len(translations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "zone_id"}, {Name: "field"}, {Name: "lang"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&translations).Error
}

func (r *GORMZoneRepository) resolveZoneSort(sortBy, sortDir string) string {
	sortField := "created_at"
	dir := "desc"
	if sortBy != "" {
		allowed := map[string]bool{"created_at": true, "name": true}
		if allowed[sortBy] {
			sortField = sortBy
			if sortDir == "asc" || sortDir == "ASC" {
				dir = "asc"
			} else if sortDir == "desc" || sortDir == "DESC" {
				dir = "desc"
			}
		}
	}
	return sortField + " " + dir
}
