package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/cities/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListFilter defines query parameters for listing cities.
type ListFilter struct {
	Query   string // search term applied to city_translations.value ILIKE
	Page    int
	Limit   int
	SortBy  string // sort field: created_at, name
	SortDir string // sort direction: asc, desc
}

// CityRepository defines the database operations for cities.
type CityRepository interface {
	Create(ctx context.Context, city *models.City, rows []models.CityTranslation) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.City, error)
	List(ctx context.Context, filter ListFilter) ([]models.City, int64, error)
	ListForDeliveryCheck(ctx context.Context, lat, lng float64) ([]models.City, error)
	Update(ctx context.Context, city *models.City) error
	UpsertTranslations(ctx context.Context, rows []models.CityTranslation) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetTranslations(ctx context.Context, cityID uuid.UUID) ([]models.CityTranslation, error)
	NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error)
}

// GORMCityRepository is the GORM implementation of CityRepository.
type GORMCityRepository struct {
	db *gorm.DB
}

// NewCityRepository creates a new GORMCityRepository.
func NewCityRepository(db *gorm.DB) CityRepository {
	return &GORMCityRepository{db: db}
}

// Create inserts a new city and its translation rows within a transaction.
func (r *GORMCityRepository) Create(ctx context.Context, city *models.City, rows []models.CityTranslation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(city).Error; err != nil {
			return err
		}
		for i := range rows {
			rows[i].CityID = city.ID
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetByID fetches a city with its translations by ID.
// Returns gorm.ErrRecordNotFound if not found or soft-deleted.
func (r *GORMCityRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.City, error) {
	var city models.City
	err := r.db.WithContext(ctx).
		Preload("Translations").
		First(&city, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &city, nil
}

// List returns a paginated list of active cities with their translations.
// When filter.Query is non-empty, only cities with a matching translation value are returned.
func (r *GORMCityRepository) List(ctx context.Context, filter ListFilter) ([]models.City, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.City{}).Where("status = ?", true)

	if filter.Query != "" {
		term := "%" + strings.ToLower(filter.Query) + "%"
		q = q.Where("id IN (?)",
			r.db.Model(&models.CityTranslation{}).
				Select("city_id").
				Where("LOWER(value) LIKE ? AND deleted_at IS NULL", term),
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		q = q.Offset(offset).Limit(filter.Limit)
	}

	var cities []models.City

	// Apply sorting
	sortField := "created_at"
	sortDir := "DESC"
	if filter.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "name": true}
		if allowed[filter.SortBy] {
			sortField = filter.SortBy
			if filter.SortDir == "asc" || filter.SortDir == "ASC" {
				sortDir = "ASC"
			}
		}
	}
	if err := q.Preload("Translations").Order(sortField + " " + sortDir).Find(&cities).Error; err != nil {
		return nil, 0, err
	}
	return cities, total, nil
}

// ListForDeliveryCheck returns all active, delivery-enabled cities whose boundary contains the point.
// Used exclusively for point-in-polygon delivery availability checks; no pagination.
func (r *GORMCityRepository) ListForDeliveryCheck(ctx context.Context, lat, lng float64) ([]models.City, error) {
	var cities []models.City
	err := r.db.WithContext(ctx).
		Where(
			"status = ? AND is_delivery_enabled = ? AND boundary_geom IS NOT NULL AND ST_Contains(boundary_geom, ST_SetSRID(ST_MakePoint(?, ?), 4326))",
			true,
			true,
			lng,
			lat,
		).
		Preload("Translations").
		Find(&cities).Error
	if err != nil {
		return nil, err
	}
	return cities, nil
}

// Update saves changes to an existing city's scalar fields.
func (r *GORMCityRepository) Update(ctx context.Context, city *models.City) error {
	return r.db.WithContext(ctx).Save(city).Error
}

// UpsertTranslations inserts or updates EAV translation rows using the
// (city_id, field, lang) unique constraint.
func (r *GORMCityRepository) UpsertTranslations(ctx context.Context, rows []models.CityTranslation) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "city_id"},
			{Name: "field"},
			{Name: "lang"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&rows).Error
}

// Delete soft-deletes a city by ID.
func (r *GORMCityRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.City{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetTranslations returns all EAV rows for a given city.
func (r *GORMCityRepository) GetTranslations(ctx context.Context, cityID uuid.UUID) ([]models.CityTranslation, error) {
	var rows []models.CityTranslation
	err := r.db.WithContext(ctx).
		Where("city_id = ?", cityID).
		Find(&rows).Error
	return rows, err
}

// NameExists checks whether any (other) city already uses the given name
// for the given language (case-insensitive).
func (r *GORMCityRepository) NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.CityTranslation{}).
		Where("field = ? AND lang = ? AND LOWER(value) = LOWER(?)", "name", lang, strings.ToLower(name)).
		Where("deleted_at IS NULL")

	if excludeID != nil {
		q = q.Where("city_id != ?", excludeID)
	}

	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
