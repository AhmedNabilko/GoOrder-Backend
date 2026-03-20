package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/gorm"
)

// CategoryRepository defines the database operations for store categories
type CategoryRepository interface {
	// Read operations
	GetByID(ctx context.Context, id uuid.UUID) (*models.StoreCategory, error)
	GetBySlug(ctx context.Context, slug string) (*models.StoreCategory, error)
	List(ctx context.Context, activeOnly bool) ([]models.StoreCategory, error)

	// Validation operations
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	IsActive(ctx context.Context, id uuid.UUID) (bool, error)
}

// GORMCategoryRepository is the GORM implementation of CategoryRepository
type GORMCategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new GORMCategoryRepository
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &GORMCategoryRepository{db: db}
}

// GetByID fetches a category by ID
func (r *GORMCategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.StoreCategory, error) {
	var category models.StoreCategory
	err := r.db.WithContext(ctx).
		First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &category, nil
}

// GetBySlug fetches a category by slug
func (r *GORMCategoryRepository) GetBySlug(ctx context.Context, slug string) (*models.StoreCategory, error) {
	var category models.StoreCategory
	err := r.db.WithContext(ctx).
		First(&category, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &category, nil
}

// List returns all categories, optionally filtered by active status
func (r *GORMCategoryRepository) List(ctx context.Context, activeOnly bool) ([]models.StoreCategory, error) {
	var categories []models.StoreCategory
	q := r.db.WithContext(ctx).Order("sort_order ASC, name_en ASC")

	if activeOnly {
		q = q.Where("is_active = ?", true)
	}

	err := q.Find(&categories).Error
	if err != nil {
		return nil, err
	}

	return categories, nil
}

// Exists checks if a category exists by ID
func (r *GORMCategoryRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.StoreCategory{}).
		Where("id = ?", id).
		Count(&count).Error
	return count > 0, err
}

// IsActive checks if a category exists and is active
func (r *GORMCategoryRepository) IsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.StoreCategory{}).
		Where("id = ? AND is_active = ?", id, true).
		Count(&count).Error
	return count > 0, err
}
