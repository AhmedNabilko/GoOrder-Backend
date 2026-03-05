package service

import (
	"github.com/google/uuid"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/dto"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/repository"
)

// defaultPreference returns an in-memory default (not persisted) for users who
// have never set a preference.
func defaultPreference(userID uuid.UUID) *i18nmodels.UserPreference {
	return &i18nmodels.UserPreference{
		UserID:   userID,
		Language: "en",
		Timezone: "UTC",
		Currency: "USD",
	}
}

// PreferenceService handles business logic for user language preferences.
type PreferenceService struct {
	repo *repository.PreferenceRepository
}

// NewPreferenceService creates a new PreferenceService.
func NewPreferenceService(repo *repository.PreferenceRepository) *PreferenceService {
	return &PreferenceService{repo: repo}
}

// GetPreference returns the preference for a user, or a default record if
// none exists yet. The default is NOT persisted.
func (s *PreferenceService) GetPreference(userID uuid.UUID) (*dto.UserPreferenceResponse, error) {
	pref, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if pref == nil {
		pref = defaultPreference(userID)
	}
	return toPreferenceResponse(pref), nil
}

// UpdatePreference upserts the preference record for a user and returns
// the updated values.
func (s *PreferenceService) UpdatePreference(userID uuid.UUID, req *dto.UpdatePreferenceRequest) (*dto.UserPreferenceResponse, error) {
	if req.Language == "" && req.Timezone == "" && req.Currency == "" {
		return nil, apperrors.BadRequest("Request body must include at least one field to update", nil)
	}

	pref := &i18nmodels.UserPreference{
		UserID:   userID,
		Language: req.Language,
		Timezone: req.Timezone,
		Currency: req.Currency,
	}

	updated, err := s.repo.Upsert(pref)
	if err != nil {
		return nil, err
	}
	return toPreferenceResponse(updated), nil
}

// toPreferenceResponse maps a model to the API response DTO.
func toPreferenceResponse(p *i18nmodels.UserPreference) *dto.UserPreferenceResponse {
	return &dto.UserPreferenceResponse{
		ID:        p.ID.String(),
		UserID:    p.UserID.String(),
		Language:  p.Language,
		Timezone:  p.Timezone,
		Currency:  p.Currency,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
