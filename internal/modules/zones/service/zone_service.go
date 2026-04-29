package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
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
	AdminGetByID(ctx context.Context, id uuid.UUID) (*dto.AdminZoneResponse, error)
	List(ctx context.Context, params ListParams, lang string) ([]dto.ZoneListItem, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateZoneRequest, lang string) (*dto.ZoneResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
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
		ID:          z.ID.String(),
		Name:        name,
		CityID:      z.CityID.String(),
		StoresCount: 0,
		MallsCount:  0,
		Latitude:    z.Latitude,
		Longitude:   z.Longitude,
		CreatedAt:   z.CreatedAt,
		UpdatedAt:   z.UpdatedAt,
	}
	metrics, err := s.loadZoneMetrics(ctx, []uuid.UUID{z.ID})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load zone metrics", err)
	}
	if metric, ok := metrics[z.ID]; ok {
		resp.StoresCount = metric.StoresCount
		resp.MallsCount = metric.MallsCount
	}

	return resp, nil
}

// Update modifies a zone's scalar fields and upserts provided translations.
func (s *zoneService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateZoneRequest, lang string) (*dto.ZoneResponse, error) {
	// fetch existing zone to ensure it exists and to avoid overwriting zero-values
	z, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NewAppError("zone.not_found", "Zone not found", http.StatusNotFound, err)
		}
		return nil, apperrors.InternalServerError("Failed to fetch zone", err)
	}

	// If CityID provided, validate and set
	if req.CityID != nil {
		if *req.CityID == "" {
			return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, nil)
		}
		cityUUID, err := uuid.Parse(*req.CityID)
		if err != nil {
			return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
		}
		if _, err := s.cityRepo.GetByID(ctx, cityUUID); err != nil {
			return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
		}
		z.CityID = cityUUID
	}

	// Update scalar fields only if provided
	if req.Latitude != nil {
		z.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		z.Longitude = req.Longitude
	}

	// Persist scalar changes
	if err := s.repo.Update(ctx, z); err != nil {
		return nil, apperrors.InternalServerError("Failed to update zone", err)
	}

	// Upsert translations if provided
	if req.Translations != nil {
		rows := inputToRows(id, req.Translations)
		if err := s.repo.UpsertTranslations(ctx, rows); err != nil {
			return nil, apperrors.InternalServerError("Failed to upsert translations", err)
		}
	}

	// Return updated representation with resolved name
	updated, name, err := s.repo.GetByIDWithLang(ctx, id, lang)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch updated zone", err)
	}
	resp := &dto.ZoneResponse{
		ID:          updated.ID.String(),
		Name:        name,
		CityID:      updated.CityID.String(),
		StoresCount: 0,
		MallsCount:  0,
		Latitude:    updated.Latitude,
		Longitude:   updated.Longitude,
		CreatedAt:   updated.CreatedAt,
		UpdatedAt:   updated.UpdatedAt,
	}
	metrics, err := s.loadZoneMetrics(ctx, []uuid.UUID{updated.ID})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load zone metrics", err)
	}
	if metric, ok := metrics[updated.ID]; ok {
		resp.StoresCount = metric.StoresCount
		resp.MallsCount = metric.MallsCount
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

	cityName := ""
	if z.City != nil && z.City.ID != uuid.Nil && len(z.City.Translations) > 0 {
		cityName = getCityTranslation(z.City.Translations, "name", lang)
	}

	resp := &dto.ZoneResponse{
		ID:          z.ID.String(),
		Name:        name,
		CityID:      z.CityID.String(),
		CityName:    cityName,
		StoresCount: 0,
		MallsCount:  0,
		Latitude:    z.Latitude,
		Longitude:   z.Longitude,
		CreatedAt:   z.CreatedAt,
		UpdatedAt:   z.UpdatedAt,
	}
	metrics, err := s.loadZoneMetrics(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load zone metrics", err)
	}
	if metric, ok := metrics[id]; ok {
		resp.StoresCount = metric.StoresCount
		resp.MallsCount = metric.MallsCount
	}
	return resp, nil
}

// AdminGetByID returns a zone by UUID with all translations.
func (s *zoneService) AdminGetByID(ctx context.Context, id uuid.UUID) (*dto.AdminZoneResponse, error) {
	z, translations, err := s.repo.GetByIDWithTranslations(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NewAppError("zone.not_found", "Zone not found", http.StatusNotFound, err)
		}
		return nil, apperrors.InternalServerError("Failed to fetch zone", err)
	}

	var trInputs []dto.ZoneTranslationInput
	for _, t := range translations {
		trInputs = append(trInputs, dto.ZoneTranslationInput{
			Lang: t.Lang,
			Name: t.Value,
		})
	}

	resp := &dto.AdminZoneResponse{
		ID:           z.ID.String(),
		Translations: trInputs,
		CityID:       z.CityID.String(),
		StoresCount:  0,
		MallsCount:   0,
		Latitude:     z.Latitude,
		Longitude:    z.Longitude,
		CreatedAt:    z.CreatedAt,
		UpdatedAt:    z.UpdatedAt,
	}
	metrics, err := s.loadZoneMetrics(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load zone metrics", err)
	}
	if metric, ok := metrics[id]; ok {
		resp.StoresCount = metric.StoresCount
		resp.MallsCount = metric.MallsCount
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

	zoneIDs := make([]uuid.UUID, 0, len(zones))
	for i := range zones {
		zoneIDs = append(zoneIDs, zones[i].ID)
	}
	zoneMetrics, err := s.loadZoneMetrics(ctx, zoneIDs)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to load zone metrics", err)
	}

	resp := make([]dto.ZoneListItem, 0, len(zones))
	for i := range zones {
		z := zones[i]
		name := ""
		if i < len(names) {
			name = names[i]
		}
		cityName := ""
		if z.City != nil && z.City.ID != uuid.Nil && len(z.City.Translations) > 0 {
			cityName = getCityTranslation(z.City.Translations, "name", lang)
		}
		resp = append(resp, dto.ZoneListItem{
			ID:          z.ID.String(),
			Name:        name,
			CityID:      z.CityID.String(),
			CityName:    cityName,
			StoresCount: zoneMetrics[z.ID].StoresCount,
			MallsCount:  zoneMetrics[z.ID].MallsCount,
			Latitude:    z.Latitude,
			Longitude:   z.Longitude,
			CreatedAt:   z.CreatedAt,
			UpdatedAt:   z.UpdatedAt,
		})
	}
	return resp, total, nil
}

// Delete soft-deletes a zone by ID.
func (s *zoneService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.NewAppError("zone.not_found", "Zone not found", http.StatusNotFound, err)
	}
	return nil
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

func getCityTranslation(translations []citymodels.CityTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func (s *zoneService) loadZoneMetrics(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]zonerepo.ZoneMetrics, error) {
	if len(zoneIDs) == 0 {
		return map[uuid.UUID]zonerepo.ZoneMetrics{}, nil
	}
	return s.repo.GetZoneMetrics(ctx, zoneIDs)
}
