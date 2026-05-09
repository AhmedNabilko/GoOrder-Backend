package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/models"
	"github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"gorm.io/gorm"
)

// ─── Mock Repository ─────────────────────────────────────────────────────────

type mockCityRepo struct {
	createFn               func(ctx context.Context, city *models.City, rows []models.CityTranslation) error
	getByIDFn              func(ctx context.Context, id uuid.UUID) (*models.City, error)
	listFn                 func(ctx context.Context, filter repository.ListFilter) ([]models.City, int64, error)
	listForDeliveryCheckFn func(ctx context.Context, lat, lng float64) ([]models.City, error)
	updateFn               func(ctx context.Context, city *models.City) error
	upsertTranslationsFn   func(ctx context.Context, rows []models.CityTranslation) error
	deleteFn               func(ctx context.Context, id uuid.UUID) error
	getTranslationsFn      func(ctx context.Context, cityID uuid.UUID) ([]models.CityTranslation, error)
	nameExistsFn           func(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error)
}

func (m *mockCityRepo) Create(ctx context.Context, city *models.City, rows []models.CityTranslation) error {
	return m.createFn(ctx, city, rows)
}
func (m *mockCityRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.City, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockCityRepo) List(ctx context.Context, filter repository.ListFilter) ([]models.City, int64, error) {
	return m.listFn(ctx, filter)
}
func (m *mockCityRepo) ListForDeliveryCheck(ctx context.Context, lat, lng float64) ([]models.City, error) {
	return m.listForDeliveryCheckFn(ctx, lat, lng)
}
func (m *mockCityRepo) Update(ctx context.Context, city *models.City) error {
	return m.updateFn(ctx, city)
}
func (m *mockCityRepo) UpsertTranslations(ctx context.Context, rows []models.CityTranslation) error {
	return m.upsertTranslationsFn(ctx, rows)
}
func (m *mockCityRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockCityRepo) GetTranslations(ctx context.Context, cityID uuid.UUID) ([]models.CityTranslation, error) {
	return m.getTranslationsFn(ctx, cityID)
}
func (m *mockCityRepo) NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error) {
	return m.nameExistsFn(ctx, lang, name, excludeID)
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func cityWithTranslations(id uuid.UUID, enName, arName string) *models.City {
	return &models.City{
		BaseModel:         commonModels.BaseModel{ID: id},
		CountryCode:       "EG",
		CountryName:       "Egypt",
		CurrencyCode:      "EGP",
		Status:            true,
		IsDeliveryEnabled: true,
		Translations: []models.CityTranslation{
			{CityID: id, Field: "name", Lang: "en", Value: enName},
			{CityID: id, Field: "name", Lang: "ar", Value: arName},
		},
	}
}

func squarePolygonJSON() json.RawMessage {
	// Square: lat 29.9–30.2, lng 31.1–31.4
	b, _ := json.Marshal([]map[string]float64{
		{"lat": 30.2, "lng": 31.1},
		{"lat": 30.2, "lng": 31.4},
		{"lat": 29.9, "lng": 31.4},
		{"lat": 29.9, "lng": 31.1},
	})
	return b
}

func errCode(err error) string {
	if ae, ok := err.(*apperrors.AppError); ok {
		return ae.Code
	}
	return ""
}

// ─── Create Tests ─────────────────────────────────────────────────────────────

func TestCreate(t *testing.T) {
	cityID := uuid.New()

	tests := []struct {
		name        string
		req         *dto.CreateCityRequest
		nameExists  bool
		wantErr     bool
		wantErrCode string
		wantName    string
	}{
		{
			name: "success with en and ar translations",
			req: &dto.CreateCityRequest{
				CountryCode:  "EG",
				CountryName:  "Egypt",
				CurrencyCode: "EGP",
				Status:       true,
				Translations: []dto.TranslationInput{
					{Lang: "en", Name: "Cairo"},
					{Lang: "ar", Name: "القاهرة"},
				},
			},
			nameExists: false,
			wantErr:    false,
			wantName:   "Cairo",
		},
		{
			name: "error when en translation missing",
			req: &dto.CreateCityRequest{
				CountryCode:  "EG",
				CountryName:  "Egypt",
				CurrencyCode: "EGP",
				Translations: []dto.TranslationInput{
					{Lang: "ar", Name: "القاهرة"},
				},
			},
			wantErr:     true,
			wantErrCode: "city.translation_required",
		},
		{
			name: "error when english name already exists",
			req: &dto.CreateCityRequest{
				CountryCode:  "EG",
				CountryName:  "Egypt",
				CurrencyCode: "EGP",
				Translations: []dto.TranslationInput{
					{Lang: "en", Name: "Cairo"},
				},
			},
			nameExists:  true,
			wantErr:     true,
			wantErrCode: "city.name_exists",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockCityRepo{
				nameExistsFn: func(_ context.Context, _, _ string, _ *uuid.UUID) (bool, error) {
					return tc.nameExists, nil
				},
				createFn: func(_ context.Context, city *models.City, _ []models.CityTranslation) error {
					city.ID = cityID
					return nil
				},
				getByIDFn: func(_ context.Context, id uuid.UUID) (*models.City, error) {
					return cityWithTranslations(id, "Cairo", "القاهرة"), nil
				},
			}

			svc := NewCityService(repo)
			result, err := svc.Create(context.Background(), tc.req, "en")

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got := errCode(err); got != tc.wantErrCode {
					t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", result.Name, tc.wantName)
			}
		})
	}
}

// ─── GetByID Tests ────────────────────────────────────────────────────────────

func TestGetByID(t *testing.T) {
	cityID := uuid.New()

	tests := []struct {
		name        string
		lang        string
		repoCity    *models.City
		repoErr     error
		wantErr     bool
		wantErrCode string
		wantName    string
	}{
		{
			name:     "success with requested language",
			lang:     "ar",
			repoCity: cityWithTranslations(cityID, "Cairo", "القاهرة"),
			wantName: "القاهرة",
		},
		{
			name: "fallback to en when ar translation missing",
			lang: "ar",
			repoCity: &models.City{
				BaseModel: commonModels.BaseModel{ID: cityID},
				Translations: []models.CityTranslation{
					{CityID: cityID, Field: "name", Lang: "en", Value: "Cairo"},
				},
			},
			wantName: "Cairo",
		},
		{
			name:        "404 when city not found",
			lang:        "en",
			repoErr:     gorm.ErrRecordNotFound,
			wantErr:     true,
			wantErrCode: "city.not_found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockCityRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*models.City, error) {
					return tc.repoCity, tc.repoErr
				},
			}
			svc := NewCityService(repo)
			result, err := svc.GetByID(context.Background(), cityID, tc.lang)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got := errCode(err); tc.wantErrCode != "" && got != tc.wantErrCode {
					t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", result.Name, tc.wantName)
			}
		})
	}
}

// ─── CheckDelivery Tests ──────────────────────────────────────────────────────

func TestCheckDelivery(t *testing.T) {
	cityID := uuid.New()

	cityWithPolygon := &models.City{
		BaseModel:         commonModels.BaseModel{ID: cityID},
		CurrencyCode:      "EGP",
		IsDeliveryEnabled: true,
		Status:            true,
		BoundaryPolygon:   squarePolygonJSON(),
		Translations: []models.CityTranslation{
			{CityID: cityID, Field: "name", Lang: "en", Value: "Cairo"},
		},
	}

	tests := []struct {
		name          string
		lat           float64
		lng           float64
		repoCities    []models.City
		wantAvailable bool
		wantCallRepo  bool
	}{
		{
			name:          "repo match returns available with city info",
			lat:           30.05,
			lng:           31.25,
			repoCities:    []models.City{*cityWithPolygon},
			wantAvailable: true,
			wantCallRepo:  true,
		},
		{
			name:          "repo miss returns not available",
			lat:           25.0,
			lng:           55.0,
			repoCities:    []models.City{},
			wantAvailable: false,
			wantCallRepo:  true,
		},
		{
			name:          "repo result with city still returns available",
			lat:           30.05,
			lng:           31.25,
			repoCities:    []models.City{*cityWithPolygon},
			wantAvailable: true,
			wantCallRepo:  true,
		},
		{
			name:          "invalid lat greater than 90 returns not available without repo call",
			lat:           91.0,
			lng:           31.25,
			wantAvailable: false,
			wantCallRepo:  false,
		},
		{
			name:          "invalid lng less than -180 returns not available without repo call",
			lat:           30.05,
			lng:           -181.0,
			wantAvailable: false,
			wantCallRepo:  false,
		},
		{
			name:          "empty city list returns not available",
			lat:           30.05,
			lng:           31.25,
			repoCities:    []models.City{},
			wantAvailable: false,
			wantCallRepo:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			repo := &mockCityRepo{
				listForDeliveryCheckFn: func(_ context.Context, _, _ float64) ([]models.City, error) {
					repoCalled = true
					return tc.repoCities, nil
				},
			}
			svc := NewCityService(repo)
			result, err := svc.CheckDelivery(context.Background(), tc.lat, tc.lng, "en")

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.IsAvailable != tc.wantAvailable {
				t.Errorf("IsAvailable = %v, want %v", result.IsAvailable, tc.wantAvailable)
			}
			if tc.wantAvailable && result.City == nil {
				t.Error("expected City info in response, got nil")
			}
			if tc.wantAvailable && result.City != nil && result.City.ID == "" {
				t.Error("expected City ID in response, got empty")
			}
			if !tc.wantAvailable && result.City != nil {
				t.Error("expected no City info in response, got non-nil")
			}
			if repoCalled != tc.wantCallRepo {
				t.Errorf("repo called = %v, want %v", repoCalled, tc.wantCallRepo)
			}
		})
	}
}

// ─── List Tests ───────────────────────────────────────────────────────────────

func TestList(t *testing.T) {
	cityID := uuid.New()

	tests := []struct {
		name          string
		params        ListParams
		repoCities    []models.City
		repoTotal     int64
		wantLen       int
		wantName      string
		wantQuerySent string
	}{
		{
			name:   "returns translated results in requested language",
			params: ListParams{Page: 1, Limit: 20},
			repoCities: []models.City{
				*cityWithTranslations(cityID, "Cairo", "القاهرة"),
			},
			repoTotal: 1,
			wantLen:   1,
			wantName:  "القاهرة",
		},
		{
			name:       "returns empty list when no match",
			params:     ListParams{Query: "nonexistent", Page: 1, Limit: 20},
			repoCities: []models.City{},
			repoTotal:  0,
			wantLen:    0,
		},
		{
			name:   "applies search filter — query forwarded to repo",
			params: ListParams{Query: "Cairo", Page: 1, Limit: 20},
			repoCities: []models.City{
				*cityWithTranslations(cityID, "Cairo", "القاهرة"),
			},
			repoTotal:     1,
			wantLen:       1,
			wantName:      "القاهرة", // lang is "ar" so Arabic name is resolved
			wantQuerySent: "Cairo",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			capturedFilter := repository.ListFilter{}
			repo := &mockCityRepo{
				listFn: func(_ context.Context, filter repository.ListFilter) ([]models.City, int64, error) {
					capturedFilter = filter
					return tc.repoCities, tc.repoTotal, nil
				},
			}
			svc := NewCityService(repo)
			results, total, err := svc.List(context.Background(), tc.params, "ar")

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(results) != tc.wantLen {
				t.Errorf("len(results) = %d, want %d", len(results), tc.wantLen)
			}
			if total != tc.repoTotal {
				t.Errorf("total = %d, want %d", total, tc.repoTotal)
			}
			if tc.wantName != "" && len(results) > 0 && results[0].Name != tc.wantName {
				t.Errorf("Name = %q, want %q", results[0].Name, tc.wantName)
			}
			if tc.wantQuerySent != "" && capturedFilter.Query != tc.wantQuerySent {
				t.Errorf("filter.Query = %q, want %q", capturedFilter.Query, tc.wantQuerySent)
			}
		})
	}
}
