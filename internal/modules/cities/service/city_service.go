package service

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/geo"
	"github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/models"
	"github.com/robaa12/goorder-backend/internal/modules/cities/repository"
)

// supportedLanguages defines the languages every city must be translated into.

// ListParams carries query parameters for the List endpoint.
type ListParams struct {
	Query string
	Page  int
	Limit int
}

// CityService defines the business logic interface for cities.
type CityService interface {
	Create(ctx context.Context, req *dto.CreateCityRequest, lang string) (*dto.CityResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.CityResponse, error)
	List(ctx context.Context, params ListParams, lang string) ([]dto.CityResponse, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCityRequest, lang string) (*dto.CityResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CheckDelivery(ctx context.Context, lat, lng float64, lang string) (*dto.DeliveryCheckResponse, error)
	GetMinimalCity(ctx context.Context, id uuid.UUID, lang string) (*dto.MinimalCityResponse, error)
}

// cityService is the concrete implementation.
type cityService struct {
	repo repository.CityRepository
}

// NewCityService creates a new cityService.
func NewCityService(repo repository.CityRepository) CityService {
	return &cityService{repo: repo}
}

// ─── GetByID ────────────────────────────────────────────────────────────────

// GetByID fetches a single city by UUID and returns a translated response.
func (s *cityService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.CityResponse, error) {
	city, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NewAppError("city.not_found", "City not found", http.StatusNotFound, err)
	}
	return buildResponse(city, lang), nil
}

// ─── List ───────────────────────────────────────────────────────────────────

// List returns a paginated list of active cities with translated fields.
func (s *cityService) List(ctx context.Context, params ListParams, lang string) ([]dto.CityResponse, int64, error) {
	filter := repository.ListFilter{
		Query: params.Query,
		Page:  params.Page,
		Limit: params.Limit,
	}

	cities, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list cities", err)
	}

	resp := make([]dto.CityResponse, 0, len(cities))
	for i := range cities {
		resp = append(resp, *buildResponse(&cities[i], lang))
	}
	return resp, total, nil
}

// ─── Create ─────────────────────────────────────────────────────────────────

// Create validates and persists a new city with its translations.
// Implemented in Phase 6 (T017).
func (s *cityService) Create(ctx context.Context, req *dto.CreateCityRequest, lang string) (*dto.CityResponse, error) {
	if err := s.validateTranslationCoverage(req.Translations); err != nil {
		return nil, err
	}

	exists, err := s.repo.NameExists(ctx, "en", enName(req.Translations), nil)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to check name uniqueness", err)
	}
	if exists {
		return nil, apperrors.NewAppError("city.name_exists", "A city with this name already exists", http.StatusConflict, nil)
	}

	var polygon json.RawMessage
	if len(req.BoundaryPolygon) > 0 {
		raw, err := json.Marshal(req.BoundaryPolygon)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to encode boundary polygon", err)
		}
		polygon = raw
	}

	city := &models.City{
		ImageURL:          req.ImageURL,
		CountryCode:       req.CountryCode,
		CountryName:       req.CountryName,
		CurrencyCode:      req.CurrencyCode,
		Latitude:          req.Latitude,
		Longitude:         req.Longitude,
		BoundaryPolygon:   polygon,
		Status:            req.Status,
		IsDeliveryEnabled: req.IsDeliveryEnabled,
		BaseDeliveryFee:   req.BaseDeliveryFee,
		ServiceFeeRate:    req.ServiceFeeRate,
		SupportPhone:      req.SupportPhone,
	}

	rows := inputToRows(uuid.Nil, req.Translations)

	if err := s.repo.Create(ctx, city, rows); err != nil {
		return nil, apperrors.InternalServerError("Failed to create city", err)
	}

	created, err := s.repo.GetByID(ctx, city.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch created city", err)
	}
	return buildResponse(created, lang), nil
}

// ─── Update ─────────────────────────────────────────────────────────────────

// Update applies changes to an existing city.
// Implemented in Phase 6 (T017).
func (s *cityService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCityRequest, lang string) (*dto.CityResponse, error) {
	city, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NewAppError("city.not_found", "City not found", http.StatusNotFound, err)
	}

	// Check name uniqueness if a new "en" name is provided
	for _, t := range req.Translations {
		if t.Lang == "en" {
			exists, err := s.repo.NameExists(ctx, "en", t.Name, &id)
			if err != nil {
				return nil, apperrors.InternalServerError("Failed to check name uniqueness", err)
			}
			if exists {
				return nil, apperrors.NewAppError("city.name_exists", "A city with this name already exists", http.StatusConflict, nil)
			}
			break
		}
	}

	if req.ImageURL != nil {
		city.ImageURL = req.ImageURL
	}
	if req.CountryCode != nil {
		city.CountryCode = *req.CountryCode
	}
	if req.CountryName != nil {
		city.CountryName = *req.CountryName
	}
	if req.CurrencyCode != nil {
		city.CurrencyCode = *req.CurrencyCode
	}
	if req.Latitude != nil {
		city.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		city.Longitude = *req.Longitude
	}
	if len(req.BoundaryPolygon) > 0 {
		raw, err := json.Marshal(req.BoundaryPolygon)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to encode boundary polygon", err)
		}
		city.BoundaryPolygon = raw
	}
	if req.Status != nil {
		city.Status = *req.Status
	}
	if req.IsDeliveryEnabled != nil {
		city.IsDeliveryEnabled = *req.IsDeliveryEnabled
	}
	if req.BaseDeliveryFee != nil {
		city.BaseDeliveryFee = *req.BaseDeliveryFee
	}
	if req.ServiceFeeRate != nil {
		city.ServiceFeeRate = *req.ServiceFeeRate
	}
	if req.SupportPhone != nil {
		city.SupportPhone = req.SupportPhone
	}

	if err := s.repo.Update(ctx, city); err != nil {
		return nil, apperrors.InternalServerError("Failed to update city", err)
	}

	if len(req.Translations) > 0 {
		rows := inputToRows(id, req.Translations)
		if err := s.repo.UpsertTranslations(ctx, rows); err != nil {
			return nil, apperrors.InternalServerError("Failed to update translations", err)
		}
	}

	updated, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch updated city", err)
	}
	return buildResponse(updated, lang), nil
}

// ─── Delete ─────────────────────────────────────────────────────────────────

// Delete soft-deletes a city by ID.
// Implemented in Phase 6 (T017).
func (s *cityService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperrors.NewAppError("city.not_found", "City not found", http.StatusNotFound, err)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.InternalServerError("Failed to delete city", err)
	}
	return nil
}

// ─── CheckDelivery ──────────────────────────────────────────────────────────

// CheckDelivery checks if delivery is available at the given GPS coordinates.
// Invalid coordinate ranges silently return {is_available: false}.
func (s *cityService) CheckDelivery(ctx context.Context, lat, lng float64, lang string) (*dto.DeliveryCheckResponse, error) {
	// Validate coordinate ranges — invalid → silent not-available (no error)
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return &dto.DeliveryCheckResponse{IsAvailable: false}, nil
	}

	cities, err := s.repo.ListForDeliveryCheck(ctx)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to check delivery availability", err)
	}

	for i := range cities {
		city := &cities[i]
		if len(city.BoundaryPolygon) == 0 {
			continue
		}

		var polygon []geo.GeoPoint
		if err := json.Unmarshal(city.BoundaryPolygon, &polygon); err != nil {
			continue
		}

		if geo.IsPointInPolygon(lat, lng, polygon) {
			return buildDeliveryResponse(city, lang), nil
		}
	}

	return &dto.DeliveryCheckResponse{IsAvailable: false}, nil
}

// ─── Helpers ────────────────────────────────────────────────────────────────

// validateTranslationCoverage ensures an "en" translation entry is present.
func (s *cityService) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	for _, t := range inputs {
		if t.Lang == "en" {
			return nil
		}
	}
	return apperrors.NewAppError(
		"city.translation_required",
		"At least one translation entry is required",
		http.StatusUnprocessableEntity,
		nil,
	)
}

// enName extracts the English name from a slice of TranslationInput.
func enName(inputs []dto.TranslationInput) string {
	for _, t := range inputs {
		if t.Lang == "en" {
			return t.Name
		}
	}
	return ""
}

// inputToRows converts TranslationInput slice to EAV CityTranslation rows.
// cityID can be uuid.Nil when called before insertion; repo.Create sets the real ID.
func inputToRows(cityID uuid.UUID, inputs []dto.TranslationInput) []models.CityTranslation {
	var rows []models.CityTranslation
	for _, t := range inputs {
		rows = append(rows, models.CityTranslation{
			CityID: cityID,
			Field:  "name",
			Lang:   t.Lang,
			Value:  t.Name,
		})
		if t.Description != nil {
			rows = append(rows, models.CityTranslation{
				CityID: cityID,
				Field:  "description",
				Lang:   t.Lang,
				Value:  *t.Description,
			})
		}
	}
	return rows
}

// resolveTranslation picks name and description from EAV rows for a given lang,
// falling back to "en" when the requested language is not present.
func resolveTranslation(rows []models.CityTranslation, lang string) (name string, description *string) {
	var enNameVal, enDescVal string
	var enHasDesc bool

	for _, r := range rows {
		if r.Lang == lang {
			switch r.Field {
			case "name":
				name = r.Value
			case "description":
				v := r.Value
				description = &v
			}
		}
		if r.Lang == "en" {
			switch r.Field {
			case "name":
				enNameVal = r.Value
			case "description":
				enDescVal = r.Value
				enHasDesc = true
			}
		}
	}

	// Fallback to English when requested lang has no name
	if name == "" {
		name = enNameVal
		if description == nil && enHasDesc {
			description = &enDescVal
		}
	}
	return
}

// buildResponse assembles a CityResponse from a City model for the given lang.
func buildResponse(city *models.City, lang string) *dto.CityResponse {
	name, description := resolveTranslation(city.Translations, lang)

	var polygon []dto.GeoPointInput
	if len(city.BoundaryPolygon) > 0 {
		_ = json.Unmarshal(city.BoundaryPolygon, &polygon)
	}

	return &dto.CityResponse{
		ID:                city.ID.String(),
		ImageURL:          city.ImageURL,
		CountryCode:       city.CountryCode,
		CountryName:       city.CountryName,
		CurrencyCode:      city.CurrencyCode,
		Latitude:          city.Latitude,
		Longitude:         city.Longitude,
		BoundaryPolygon:   polygon,
		Status:            city.Status,
		IsDeliveryEnabled: city.IsDeliveryEnabled,
		BaseDeliveryFee:   city.BaseDeliveryFee,
		ServiceFeeRate:    city.ServiceFeeRate,
		SupportPhone:      city.SupportPhone,
		Name:              name,
		Description:       description,
		CreatedAt:         city.CreatedAt,
		UpdatedAt:         city.UpdatedAt,
	}
}

// buildDeliveryResponse assembles a DeliveryCheckResponse from a City model.
func buildDeliveryResponse(city *models.City, lang string) *dto.DeliveryCheckResponse {
	name, _ := resolveTranslation(city.Translations, lang)
	return &dto.DeliveryCheckResponse{
		IsAvailable: true,
		City: &dto.DeliveryInfoResponse{
			ID:              city.ID.String(),
			Name:            name,
			BaseDeliveryFee: city.BaseDeliveryFee,
			ServiceFeeRate:  city.ServiceFeeRate,
			SupportPhone:    city.SupportPhone,
			CurrencyCode:    city.CurrencyCode,
		},
	}
}

// GetMinimalCity satisfies the promotion.CityProvider interface.
func (s *cityService) GetMinimalCity(ctx context.Context, id uuid.UUID, lang string) (*dto.MinimalCityResponse, error) {
	city, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name, _ := resolveTranslation(city.Translations, lang)
	return &dto.MinimalCityResponse{
		ID:           city.ID.String(),
		Name:         name,
		CurrencyCode: city.CurrencyCode,
	}, nil
}
