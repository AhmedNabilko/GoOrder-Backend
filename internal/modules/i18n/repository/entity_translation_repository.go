package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

// EntityTranslationRepository handles database operations for bilingual entity
// field values (e.g. store name, product description).
type EntityTranslationRepository struct {
	db *gorm.DB
}

// NewEntityTranslationRepository creates a new EntityTranslationRepository.
func NewEntityTranslationRepository(db *gorm.DB) *EntityTranslationRepository {
	return &EntityTranslationRepository{db: db}
}

// Get returns the translation value for a specific entity field in the given
// language. Returns ("", nil) when no row exists (caller should fall back to
// English or the stored default value).
func (r *EntityTranslationRepository) Get(entityID uuid.UUID, entityType, field, lang string) (string, error) {
	var et i18nmodels.EntityTranslation
	err := r.db.
		Where("entity_id = ? AND entity_type = ? AND field = ? AND lang = ?",
			entityID, entityType, field, lang).
		First(&et).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", apperrors.InternalServerError("Failed to retrieve entity translation", err)
	}
	return et.Value, nil
}

// Upsert inserts or updates a single entity-field-language translation cell.
// The unique constraint on (entity_id, entity_type, field, lang) is used to
// decide between insert and update.
func (r *EntityTranslationRepository) Upsert(et *i18nmodels.EntityTranslation) (*i18nmodels.EntityTranslation, error) {
	result := r.db.
		Where(i18nmodels.EntityTranslation{
			EntityID:   et.EntityID,
			EntityType: et.EntityType,
			Field:      et.Field,
			Lang:       et.Lang,
		}).
		Assign(i18nmodels.EntityTranslation{Value: et.Value}).
		FirstOrCreate(et)

	if result.Error != nil {
		return nil, apperrors.InternalServerError("Failed to upsert entity translation", result.Error)
	}

	// If the record already existed, update the Value explicitly.
	if result.RowsAffected == 0 {
		if err := r.db.Model(et).
			Clauses(clause.OnConflict{DoNothing: true}).
			Updates(map[string]interface{}{"value": et.Value}).Error; err != nil {
			return nil, apperrors.InternalServerError("Failed to update entity translation value", err)
		}
	}

	return et, nil
}

// GetAllForEntity returns all translation rows for a given entity, keyed as
// field → lang → value.
func (r *EntityTranslationRepository) GetAllForEntity(entityID uuid.UUID, entityType string) (map[string]map[string]string, error) {
	var rows []i18nmodels.EntityTranslation
	if err := r.db.
		Where("entity_id = ? AND entity_type = ?", entityID, entityType).
		Find(&rows).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to list entity translations", err)
	}

	out := make(map[string]map[string]string)
	for _, row := range rows {
		if out[row.Field] == nil {
			out[row.Field] = make(map[string]string)
		}
		out[row.Field][row.Lang] = row.Value
	}
	return out, nil
}
