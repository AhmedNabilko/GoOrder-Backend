package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	zonesmodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
	"gorm.io/gorm"
)

// ZoneService defines business logic for zones.
type ZoneService interface {
	Create(ctx context.Context, req *dto.CreateZoneRequest, lang string) (*dto.ZoneResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.ZoneResponse, error)
	List(ctx context.Context, params ListParams, lang string) ([]dto.ZoneListItem, int64, error)
}

type zoneService struct {
	repo     zonerepo.ZoneRepository
	cityRepo cityrepo.CityRepository
}

// NewZoneService constructs a ZoneService.
func NewZoneService(repo zonerepo.ZoneRepository, cityRepo cityrepo.CityRepository) ZoneService {
	return &zoneService{repo: repo, cityRepo: cityRepo}
}

// ListParams carries query parameters for listing zones.
type ListParams struct {
	Search string
	CityID *uuid.UUID
	Page   int
	Limit  int
}

// Create validates the input, ensures the referenced city exists, creates the zone and
// returns a ZoneResponse containing the created record (including city_id).
// supported languages for zones
var supportedLanguages = []string{"en", "ar"}

// Create validates translation coverage, ensures city exists, creates zone and translations
// inside a single transaction and returns a localized response based on `lang`.
func (s *zoneService) Create(ctx context.Context, req *dto.CreateZoneRequest, lang string) (*dto.ZoneResponse, error) {
	// validate translations cover supported languages
	if err := s.validateTranslationCoverage(req.Translations); err != nil {
		return nil, err
	}

	// parse and validate city id
	cityUUID, err := uuid.Parse(req.CityID)
	if err != nil {
		return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
	}

	// ensure city exists
	if _, err := s.cityRepo.GetByID(ctx, cityUUID); err != nil {
		return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
	}

	// build zone model
	z := &zonesmodels.Zone{
		CityID:    cityUUID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	}

	// convert inputs to translation rows (ZoneID will be set by repo inside tx)
	rows := inputToRows(uuid.Nil, req.Translations)

	if err := s.repo.CreateWithTranslations(ctx, z, rows); err != nil {
		return nil, apperrors.InternalServerError("Failed to create zone", err)
	}

	// determine name to return based on preferred lang; fallback to English
	name := resolveInputName(req.Translations, lang)

	resp := &dto.ZoneResponse{
		ID:        z.ID.String(),
		Name:      name,
		CityID:    z.CityID.String(),
		Latitude:  z.Latitude,
		Longitude: z.Longitude,
		CreatedAt: z.CreatedAt,
		UpdatedAt: z.UpdatedAt,
	}

	return resp, nil
}

// GetByID returns a zone by UUID with the name resolved for preferred language.
func (s *zoneService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.ZoneResponse, error) {
	z, name, err := s.repo.GetByIDWithLang(ctx, id, lang)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NewAppError("zone.not_found", "Zone not found", http.StatusNotFound, err)
		}
		return nil, apperrors.InternalServerError("Failed to fetch zone", err)
	}

	resp := &dto.ZoneResponse{
		ID:        z.ID.String(),
		Name:      name,
		CityID:    z.CityID.String(),
		Latitude:  z.Latitude,
		Longitude: z.Longitude,
		CreatedAt: z.CreatedAt,
		UpdatedAt: z.UpdatedAt,
	}
	return resp, nil
}

// List returns paginated zones translated into preferred language.
func (s *zoneService) List(ctx context.Context, params ListParams, lang string) ([]dto.ZoneListItem, int64, error) {
	filter := zonerepo.ListFilter{
		CityID: params.CityID,
		Search: params.Search,
		Page:   params.Page,
		Limit:  params.Limit,
	}

	zones, names, total, err := s.repo.ListWithLang(ctx, filter, lang)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list zones", err)
	}

	resp := make([]dto.ZoneListItem, 0, len(zones))
	for i := range zones {
		z := zones[i]
		name := ""
		if i < len(names) {
			name = names[i]
		}
		resp = append(resp, dto.ZoneListItem{
			ID:        z.ID.String(),
			Name:      name,
			CityID:    z.CityID.String(),
			Latitude:  z.Latitude,
			Longitude: z.Longitude,
			CreatedAt: z.CreatedAt,
			UpdatedAt: z.UpdatedAt,
		})
	}
	return resp, total, nil
}

// validateTranslationCoverage ensures every supported language has a translation entry.
func (s *zoneService) validateTranslationCoverage(inputs []dto.ZoneTranslationInput) error {
	covered := map[string]bool{}
	for _, t := range inputs {
		covered[t.Lang] = true
	}
	for _, lang := range supportedLanguages {
		if !covered[lang] {
			return apperrors.NewAppError("zone.missing_translations", "Translations for all supported languages are required", http.StatusBadRequest, nil)
		}
	}
	return nil
}

// inputToRows converts ZoneTranslationInput to ZoneTranslation rows.
func inputToRows(zoneID uuid.UUID, inputs []dto.ZoneTranslationInput) []zonesmodels.ZoneTranslation {
	var rows []zonesmodels.ZoneTranslation
	for _, t := range inputs {
		rows = append(rows, zonesmodels.ZoneTranslation{
			ZoneID: zoneID,
			Field:  "name",
			Lang:   t.Lang,
			Value:  t.Name,
		})
	}
	return rows
}

// resolveInputName returns the name for preferred lang or falls back to English.
func resolveInputName(inputs []dto.ZoneTranslationInput, preferred string) string {
	var enName string
	for _, t := range inputs {
		if t.Lang == preferred {
			return t.Name
		}
		if t.Lang == "en" {
			enName = t.Name
		}
	}
	return enName
}
