package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

// PreferenceRepository handles database operations for user language preferences.
type PreferenceRepository struct {
	db *gorm.DB
}

// NewPreferenceRepository creates a new PreferenceRepository.
func NewPreferenceRepository(db *gorm.DB) *PreferenceRepository {
	return &PreferenceRepository{db: db}
}

// GetByUserID returns the UserPreference for the given user, or
// (nil, nil) if no record exists yet.
func (r *PreferenceRepository) GetByUserID(userID uuid.UUID) (*i18nmodels.UserPreference, error) {
	var pref i18nmodels.UserPreference
	err := r.db.Where("user_id = ?", userID).First(&pref).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to retrieve user preference", err)
	}
	return &pref, nil
}

// Upsert creates or updates a UserPreference for the given user.
// Only non-zero fields in pref are written (partial update support).
func (r *PreferenceRepository) Upsert(pref *i18nmodels.UserPreference) (*i18nmodels.UserPreference, error) {
	existing, err := r.GetByUserID(pref.UserID)
	if err != nil {
		return nil, err
	}

	if existing == nil {
		// Create new record
		if err := r.db.Create(pref).Error; err != nil {
			return nil, apperrors.InternalServerError("Failed to create user preference", err)
		}
		return pref, nil
	}

	// Partial update — only overwrite non-empty fields
	updates := map[string]interface{}{}
	if pref.Language != "" {
		updates["language"] = pref.Language
	}
	if pref.Timezone != "" {
		updates["timezone"] = pref.Timezone
	}
	if pref.Currency != "" {
		updates["currency"] = pref.Currency
	}

	if len(updates) > 0 {
		if err := r.db.Model(existing).Updates(updates).Error; err != nil {
			return nil, apperrors.InternalServerError("Failed to update user preference", err)
		}
	}

	// Reload to reflect latest values
	if err := r.db.Where("user_id = ?", pref.UserID).First(existing).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to reload user preference", err)
	}
	return existing, nil
}

// GetLanguageByUserID returns the saved language preference for a user.
// Implements middleware.PreferenceReader so this repository can be passed
// directly to I18nMiddleware without an intermediate adapter.
func (r *PreferenceRepository) GetLanguageByUserID(userID uuid.UUID) (string, error) {
	pref, err := r.GetByUserID(userID)
	if err != nil {
		return "", err
	}
	if pref == nil {
		return "en", nil
	}
	return pref.Language, nil
}
