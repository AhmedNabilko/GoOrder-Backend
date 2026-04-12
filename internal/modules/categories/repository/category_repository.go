package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/categories/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListFilter defines query parameters for listing categories.
type ListFilter struct {
	Q             string // Search term matched against name/description in all languages
	ParentID      *uuid.UUID
	PublishedOnly bool // true = only is_published=true; false = all
	Page          int
	Limit         int
}

// ExportRow represents a single row in the CSV export.
type ExportRow struct {
	ID   uuid.UUID
	Name string
	Slug string
}

// CategoryRepository defines the database operations for categories.
type CategoryRepository interface {
	Create(ctx context.Context, cat *models.Category, rows []models.CategoryTranslation) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error)
	GetBySlug(ctx context.Context, slug string) (*models.Category, error)
	List(ctx context.Context, filter ListFilter) ([]models.Category, int64, error)
	ListTree(ctx context.Context, publishedOnly bool) ([]models.Category, error)
	Update(ctx context.Context, cat *models.Category) error
	UpsertTranslations(ctx context.Context, rows []models.CategoryTranslation) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetTranslations(ctx context.Context, categoryID uuid.UUID) ([]models.CategoryTranslation, error)
	NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error)
	SlugExists(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error)
	IsAncestor(ctx context.Context, ancestorID, descendantID uuid.UUID) (bool, error)
	ExportBatch(ctx context.Context, publishedOnly bool, offset, limit int) ([]ExportRow, error)
}

// GORMCategoryRepository is the GORM implementation of CategoryRepository.
type GORMCategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new GORMCategoryRepository.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &GORMCategoryRepository{db: db}
}

// Create inserts a new category and its translation rows within a transaction.
func (r *GORMCategoryRepository) Create(ctx context.Context, cat *models.Category, rows []models.CategoryTranslation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(cat).Error; err != nil {
			return err
		}
		for i := range rows {
			rows[i].CategoryID = cat.ID
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetByID fetches a category with its translations by ID.
// Returns gorm.ErrRecordNotFound if not found or soft-deleted.
func (r *GORMCategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error) {
	var cat models.Category
	err := r.db.WithContext(ctx).
		Preload("Translations").
		First(&cat, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &cat, nil
}

// GetBySlug fetches a category with its translations by slug.
// Excludes soft-deleted categories (deleted_at IS NULL).
// Returns gorm.ErrRecordNotFound if not found or soft-deleted.
func (r *GORMCategoryRepository) GetBySlug(ctx context.Context, slug string) (*models.Category, error) {
	var cat models.Category
	err := r.db.WithContext(ctx).
		Preload("Translations").
		Where("LOWER(slug) = LOWER(?) AND deleted_at IS NULL", slug).
		First(&cat).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &cat, nil
}

// List returns a paginated list of categories with their translations.
func (r *GORMCategoryRepository) List(ctx context.Context, filter ListFilter) ([]models.Category, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Category{})

	if filter.PublishedOnly {
		q = q.Where("is_published = ?", true)
	}
	if filter.ParentID != nil {
		q = q.Where("parent_id = ?", filter.ParentID)
	} else {
		// Default: only root categories when parent_id not specified
		// (no — the service decides this; just pass the filter through)
	}

	// Search in translations (name or description) in all languages
	if filter.Q != "" {
		searchTerm := "%" + strings.ToLower(filter.Q) + "%"
		q = q.Where("id IN (?)", r.db.Model(&models.CategoryTranslation{}).
			Select("DISTINCT category_id").
			Where("(field = ? OR field = ?) AND LOWER(value) LIKE ?", "name", "description", searchTerm))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		q = q.Offset(offset).Limit(filter.Limit)
	}

	var cats []models.Category
	if err := q.Preload("Translations").Order("sort_order asc").Find(&cats).Error; err != nil {
		return nil, 0, err
	}
	return cats, total, nil
}

// ListTree fetches all root categories with their children and translations
// recursively preloaded (two levels deep via GORM nested preload).
func (r *GORMCategoryRepository) ListTree(ctx context.Context, publishedOnly bool) ([]models.Category, error) {
	q := r.db.WithContext(ctx)

	preloadChildren := func(db *gorm.DB) *gorm.DB {
		if publishedOnly {
			db = db.Where("is_published = ?", true)
		}
		return db.Order("sort_order asc")
	}

	q = q.Where("parent_id IS NULL")
	if publishedOnly {
		q = q.Where("is_published = ?", true)
	}

	var cats []models.Category
	err := q.
		Preload("Translations").
		Preload("Children", preloadChildren).
		Preload("Children.Translations").
		Preload("Children.Children", preloadChildren).
		Preload("Children.Children.Translations").
		Order("sort_order asc").
		Find(&cats).Error
	if err != nil {
		return nil, err
	}
	return cats, nil
}

// Update saves changes to an existing category's scalar fields.
func (r *GORMCategoryRepository) Update(ctx context.Context, cat *models.Category) error {
	return r.db.WithContext(ctx).Save(cat).Error
}

// UpsertTranslations inserts or updates EAV translation rows using the
// (category_id, field, lang) unique constraint.
func (r *GORMCategoryRepository) UpsertTranslations(ctx context.Context, rows []models.CategoryTranslation) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "category_id"},
			{Name: "field"},
			{Name: "lang"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&rows).Error
}

// Delete soft-deletes a category by ID.
func (r *GORMCategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.Category{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetTranslations returns all EAV rows for a given category.
func (r *GORMCategoryRepository) GetTranslations(ctx context.Context, categoryID uuid.UUID) ([]models.CategoryTranslation, error) {
	var rows []models.CategoryTranslation
	err := r.db.WithContext(ctx).
		Where("category_id = ?", categoryID).
		Find(&rows).Error
	return rows, err
}

// NameExists checks whether any (other) category already uses the given name
// for the given language (case-insensitive).
func (r *GORMCategoryRepository) NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.CategoryTranslation{}).
		Where("field = ? AND lang = ? AND LOWER(value) = LOWER(?)", "name", lang, strings.ToLower(name)).
		Where("deleted_at IS NULL")

	if excludeID != nil {
		q = q.Where("category_id != ?", excludeID)
	}

	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// SlugExists checks whether any (other) non-deleted category already uses the given slug.
// The excludeID parameter allows excluding a specific category (useful during updates).
func (r *GORMCategoryRepository) SlugExists(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.Category{}).
		Where("LOWER(slug) = LOWER(?)", slug).
		Where("deleted_at IS NULL")

	if excludeID != nil {
		q = q.Where("id != ?", excludeID)
	}

	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// IsAncestor returns true if ancestorID is an ancestor of descendantID.
// Uses an iterative parent-walk to avoid recursive SQL (compatible with all PG versions).
func (r *GORMCategoryRepository) IsAncestor(ctx context.Context, ancestorID, descendantID uuid.UUID) (bool, error) {
	visited := map[uuid.UUID]bool{}
	current := descendantID

	for {
		if current == uuid.Nil {
			return false, nil
		}
		if visited[current] {
			// Cycle guard — should not happen with DB constraints
			return false, nil
		}
		visited[current] = true

		var cat models.Category
		err := r.db.WithContext(ctx).Select("id, parent_id").First(&cat, "id = ?", current).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}

		if cat.ParentID == nil {
			return false, nil
		}
		if *cat.ParentID == ancestorID {
			return true, nil
		}
		current = *cat.ParentID
	}
}

// ExportBatch fetches a batch of categories with their English name for CSV export.
func (r *GORMCategoryRepository) ExportBatch(ctx context.Context, publishedOnly bool, offset, limit int) ([]ExportRow, error) {
	var rows []ExportRow
	q := r.db.WithContext(ctx).
		Raw(`SELECT c.id, COALESCE(ct.value, '') AS name, c.slug
FROM categories c
LEFT JOIN category_translations ct
  ON ct.category_id = c.id
  AND ct.field = 'name'
  AND ct.lang = 'en'
WHERE c.deleted_at IS NULL
  AND (? = false OR c.is_published = true)
ORDER BY c.sort_order ASC
LIMIT ? OFFSET ?`, publishedOnly, limit, offset)

	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
