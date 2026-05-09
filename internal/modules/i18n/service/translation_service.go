package service

import (
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/dto"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/repository"
)

// TranslationService handles business logic for admin-managed translation keys.
type TranslationService struct {
	repo *repository.TranslationRepository
}

// NewTranslationService creates a new TranslationService.
func NewTranslationService(repo *repository.TranslationRepository) *TranslationService {
	return &TranslationService{repo: repo}
}

// List returns a paginated list of translations, optionally filtered by category.
func (s *TranslationService) List(category string, page, limit int, sortBy, sortDir string) ([]dto.TranslationResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, total, err := s.repo.List(category, page, limit, sortBy, sortDir)
	if err != nil {
		return nil, 0, err
	}

	out := make([]dto.TranslationResponse, len(items))
	for i, item := range items {
		out[i] = toTranslationResponse(&item)
	}
	return out, total, nil
}

// Create adds a new translation key.
func (s *TranslationService) Create(req *dto.CreateTranslationRequest) (*dto.TranslationResponse, error) {
	t := &i18nmodels.Translation{
		Key:      req.Key,
		En:       req.En,
		Ar:       req.Ar,
		Category: i18nmodels.TranslationCategory(req.Category),
	}

	created, err := s.repo.Create(t)
	if err != nil {
		return nil, err
	}
	resp := toTranslationResponse(created)
	return &resp, nil
}

// Update applies a partial update to an existing translation key.
func (s *TranslationService) Update(key string, req *dto.UpdateTranslationRequest) (*dto.TranslationResponse, error) {
	updates := map[string]interface{}{}
	if req.En != "" {
		updates["en"] = req.En
	}
	if req.Ar != "" {
		updates["ar"] = req.Ar
	}
	if req.Category != "" {
		updates["category"] = req.Category
	}

	if len(updates) == 0 {
		return nil, errors.BadRequest("Request body must include at least one field to update", nil)
	}

	updated, err := s.repo.Update(key, updates)
	if err != nil {
		return nil, err
	}
	resp := toTranslationResponse(updated)
	return &resp, nil
}

// Delete soft-deletes a translation key.
func (s *TranslationService) Delete(key string) error {
	return s.repo.Delete(key)
}

// toTranslationResponse maps a model to the API response DTO.
func toTranslationResponse(t *i18nmodels.Translation) dto.TranslationResponse {
	return dto.TranslationResponse{
		ID:        t.ID.String(),
		Key:       t.Key,
		En:        t.En,
		Ar:        t.Ar,
		Category:  string(t.Category),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}
