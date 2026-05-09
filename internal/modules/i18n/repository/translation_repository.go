package repository

import (
	"errors"

	"gorm.io/gorm"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

// TranslationRepository handles database operations for system translation keys.
type TranslationRepository struct {
	db *gorm.DB
}

// NewTranslationRepository creates a new TranslationRepository.
func NewTranslationRepository(db *gorm.DB) *TranslationRepository {
	return &TranslationRepository{db: db}
}

// List returns all non-deleted translations, optionally filtered by category.
// Pagination is applied via offset/limit.
func (r *TranslationRepository) List(category string, page, limit int, sortBy, sortDir string) ([]i18nmodels.Translation, int64, error) {
	query := r.db.Model(&i18nmodels.Translation{})
	if category != "" {
		query = query.Where("category = ?", category)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to count translations", err)
	}

	// Apply sorting
	sortField := "key"
	orderDir := "ASC"
	if sortBy != "" {
		allowed := map[string]bool{"key": true, "category": true, "created_at": true}
		if allowed[sortBy] {
			sortField = sortBy
			if sortDir == "desc" || sortDir == "DESC" {
				orderDir = "DESC"
			}
		}
	}
	offset := (page - 1) * limit
	var items []i18nmodels.Translation
	if err := query.Order(sortField + " " + orderDir).Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list translations", err)
	}

	return items, total, nil
}

// GetByKey returns a single translation by its dot-notation key, or
// apperrors.ErrTranslationNotFound if it does not exist.
func (r *TranslationRepository) GetByKey(key string) (*i18nmodels.Translation, error) {
	var t i18nmodels.Translation
	err := r.db.Where("key = ?", key).First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTranslationNotFound
		}
		return nil, apperrors.InternalServerError("Failed to retrieve translation", err)
	}
	return &t, nil
}

// Create inserts a new translation row. Returns apperrors.ErrTranslationKeyExists
// on a unique-key violation.
func (r *TranslationRepository) Create(t *i18nmodels.Translation) (*i18nmodels.Translation, error) {
	// Check key uniqueness explicitly so we can return a clean conflict error.
	existing, err := r.GetByKey(t.Key)
	if err != nil && existing == nil && err != apperrors.ErrTranslationNotFound {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.ErrTranslationKeyExists
	}

	if err := r.db.Create(t).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to create translation", err)
	}
	return t, nil
}

// Update applies a partial update to an existing translation identified by key.
// Returns apperrors.ErrTranslationNotFound if the key does not exist.
func (r *TranslationRepository) Update(key string, updates map[string]interface{}) (*i18nmodels.Translation, error) {
	existing, err := r.GetByKey(key)
	if err != nil {
		return nil, err
	}

	if err := r.db.Model(existing).Updates(updates).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to update translation", err)
	}

	// Reload to reflect latest values
	if err := r.db.Where("key = ?", key).First(existing).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to reload translation", err)
	}
	return existing, nil
}

// Delete soft-deletes a translation by its key.
// Returns apperrors.ErrTranslationNotFound if the key does not exist.
func (r *TranslationRepository) Delete(key string) error {
	existing, err := r.GetByKey(key)
	if err != nil {
		return err
	}

	if err := r.db.Delete(existing).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete translation", err)
	}
	return nil
}
