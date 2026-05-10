package service

// import (
// 	"context"
// 	"testing"

// 	"github.com/google/uuid"
// 	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
// 	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
// 	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
// 	categoryrepo "github.com/robaa12/goorder-backend/internal/modules/categories/repository"
// 	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
// 	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
// 	"github.com/robaa12/goorder-backend/internal/modules/zones/dto"
// 	zonesmodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
// 	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
// )

// // mock implementations
// type mockZoneRepo struct {
// 	createdZone         *zonesmodels.Zone
// 	createdTranslations []zonesmodels.ZoneTranslation
// 	createErr           error
// 	metricsFn           func(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]zonerepo.ZoneMetrics, error)
// }

// type mockCategoryRepo struct {
// 	listUsedFn func(ctx context.Context, filter categoryrepo.UsageFilter) ([]categorymodels.Category, error)
// }

// func (m *mockZoneRepo) Create(ctx context.Context, zone *zonesmodels.Zone) error { return nil }
// func (m *mockZoneRepo) CreateWithTranslations(ctx context.Context, zone *zonesmodels.Zone, translations []zonesmodels.ZoneTranslation) error {
// 	// simulate DB assigning ID
// 	if zone.ID == uuid.Nil {
// 		zone.ID = uuid.New()
// 	}
// 	m.createdZone = zone
// 	// simulate repo assigning ZoneID to translations
// 	for i := range translations {
// 		translations[i].ZoneID = zone.ID
// 	}
// 	m.createdTranslations = translations
// 	return m.createErr
// }
// func (m *mockZoneRepo) GetByID(ctx context.Context, id uuid.UUID) (*zonesmodels.Zone, error) {
// 	return nil, nil
// }
// func (m *mockZoneRepo) GetByIDWithLang(ctx context.Context, id uuid.UUID, lang string) (*zonesmodels.Zone, string, error) {
// 	return nil, "", nil
// }
// func (m *mockZoneRepo) GetByIDWithTranslations(ctx context.Context, id uuid.UUID) (*zonesmodels.Zone, []zonesmodels.ZoneTranslation, error) {
// 	return nil, nil, nil
// }
// func (m *mockZoneRepo) List(ctx context.Context, filter zonerepo.ListFilter) ([]zonesmodels.Zone, int64, error) {
// 	return nil, 0, nil
// }
// func (m *mockZoneRepo) ListWithLang(ctx context.Context, filter zonerepo.ListFilter, lang string) ([]zonesmodels.Zone, []string, int64, error) {
// 	return nil, nil, 0, nil
// }
// func (m *mockZoneRepo) Update(ctx context.Context, zone *zonesmodels.Zone) error { return nil }
// func (m *mockZoneRepo) GetZoneMetrics(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]zonerepo.ZoneMetrics, error) {
// 	if m.metricsFn != nil {
// 		return m.metricsFn(ctx, zoneIDs)
// 	}
// 	return map[uuid.UUID]zonerepo.ZoneMetrics{}, nil
// }
// func (m *mockZoneRepo) CreateTranslations(ctx context.Context, translations []zonesmodels.ZoneTranslation) error {
// 	return nil
// }
// func (m *mockZoneRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
// func (m *mockZoneRepo) UpsertTranslations(ctx context.Context, translations []zonesmodels.ZoneTranslation) error {
// 	return nil
// }

// func (m *mockCategoryRepo) Create(ctx context.Context, cat *categorymodels.Category, rows []categorymodels.CategoryTranslation, images []categorymodels.CategoryImage) error {
// 	return nil
// }
// func (m *mockCategoryRepo) GetByID(ctx context.Context, id uuid.UUID) (*categorymodels.Category, error) {
// 	return nil, nil
// }
// func (m *mockCategoryRepo) GetBySlug(ctx context.Context, slug string) (*categorymodels.Category, error) {
// 	return nil, nil
// }
// func (m *mockCategoryRepo) List(ctx context.Context, filter categoryrepo.ListFilter) ([]categorymodels.Category, int64, error) {
// 	return nil, 0, nil
// }
// func (m *mockCategoryRepo) ListUsed(ctx context.Context, filter categoryrepo.UsageFilter) ([]categorymodels.Category, error) {
// 	if m.listUsedFn != nil {
// 		return m.listUsedFn(ctx, filter)
// 	}
// 	return []categorymodels.Category{}, nil
// }
// func (m *mockCategoryRepo) ListTree(ctx context.Context, publishedOnly bool) ([]categorymodels.Category, error) {
// 	return nil, nil
// }
// func (m *mockCategoryRepo) Update(ctx context.Context, cat *categorymodels.Category, images []categorymodels.CategoryImage, replaceImages bool) error {
// 	return nil
// }
// func (m *mockCategoryRepo) UpsertTranslations(ctx context.Context, rows []categorymodels.CategoryTranslation) error {
// 	return nil
// }
// func (m *mockCategoryRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
// func (m *mockCategoryRepo) GetTranslations(ctx context.Context, categoryID uuid.UUID) ([]categorymodels.CategoryTranslation, error) {
// 	return nil, nil
// }
// func (m *mockCategoryRepo) NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error) {
// 	return false, nil
// }
// func (m *mockCategoryRepo) SlugExists(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error) {
// 	return false, nil
// }
// func (m *mockCategoryRepo) IsAncestor(ctx context.Context, ancestorID, descendantID uuid.UUID) (bool, error) {
// 	return false, nil
// }
// func (m *mockCategoryRepo) ExportBatch(ctx context.Context, publishedOnly bool, offset, limit int) ([]categoryrepo.ExportRow, error) {
// 	return nil, nil
// }

// type mockCityRepo struct {
// 	exists bool
// }

// func (m *mockCityRepo) Create(ctx context.Context, city *citymodels.City, rows []citymodels.CityTranslation) error {
// 	return nil
// }
// func (m *mockCityRepo) GetByID(ctx context.Context, id uuid.UUID) (*citymodels.City, error) {
// 	if !m.exists {
// 		return nil, apperrors.NewAppError("city.not_found", "City not found", 404, nil)
// 	}
// 	return &citymodels.City{BaseModel: commonModels.BaseModel{ID: id}}, nil
// }
// func (m *mockCityRepo) List(ctx context.Context, filter cityrepo.ListFilter) ([]citymodels.City, int64, error) {
// 	return nil, 0, nil
// }
// func (m *mockCityRepo) ListForDeliveryCheck(ctx context.Context, lat, lng float64) ([]citymodels.City, error) {
// 	return nil, nil
// }
// func (m *mockCityRepo) Update(ctx context.Context, city *citymodels.City) error { return nil }
// func (m *mockCityRepo) UpsertTranslations(ctx context.Context, rows []citymodels.CityTranslation) error {
// 	return nil
// }
// func (m *mockCityRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
// func (m *mockCityRepo) GetTranslations(ctx context.Context, cityID uuid.UUID) ([]citymodels.CityTranslation, error) {
// 	return nil, nil
// }
// func (m *mockCityRepo) NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error) {
// 	return false, nil
// }

// func TestZoneService_Create_Success(t *testing.T) {
// 	zm := &mockZoneRepo{}
// 	cm := &mockCityRepo{exists: true}
// 	zm.metricsFn = func(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]zonerepo.ZoneMetrics, error) {
// 		metrics := make(map[uuid.UUID]zonerepo.ZoneMetrics, len(zoneIDs))
// 		for _, zoneID := range zoneIDs {
// 			metrics[zoneID] = zonerepo.ZoneMetrics{StoresCount: 4, MallsCount: 2}
// 		}
// 		return metrics, nil
// 	}

// 	svc := NewZoneService(zm, cm, &mockCategoryRepo{})

// 	cityID := uuid.New().String()
// 	req := &dto.CreateZoneRequest{
// 		CityID: cityID,
// 		Translations: []dto.ZoneTranslationInput{
// 			{Lang: "en", Name: "Downtown"},
// 			{Lang: "ar", Name: "وسط المدينة"},
// 		},
// 	}

// 	ctx := context.Background()
// 	resp, err := svc.Create(ctx, req, "ar")
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}
// 	if resp.Name != "وسط المدينة" {
// 		t.Fatalf("expected arabic name, got %s", resp.Name)
// 	}
// 	if resp.CityID != cityID {
// 		t.Fatalf("expected city id %s, got %s", cityID, resp.CityID)
// 	}
// 	if resp.StoresCount != 4 || resp.MallsCount != 2 {
// 		t.Fatalf("expected metrics to be loaded, got stores=%d malls=%d", resp.StoresCount, resp.MallsCount)
// 	}
// 	if zm.createdZone == nil {
// 		t.Fatalf("expected zone to be created in repo")
// 	}
// 	if len(zm.createdTranslations) != 2 {
// 		t.Fatalf("expected 2 translations saved, got %d", len(zm.createdTranslations))
// 	}
// 	for _, tr := range zm.createdTranslations {
// 		if tr.ZoneID != zm.createdZone.ID {
// 			t.Fatalf("translation ZoneID not set to created zone ID")
// 		}
// 	}
// }

// func TestZoneService_Create_MissingTranslation(t *testing.T) {
// 	zm := &mockZoneRepo{}
// 	cm := &mockCityRepo{exists: true}
// 	svc := NewZoneService(zm, cm, &mockCategoryRepo{})

// 	req := &dto.CreateZoneRequest{
// 		CityID: uuid.New().String(),
// 		Translations: []dto.ZoneTranslationInput{
// 			{Lang: "en", Name: "Downtown"},
// 			// missing Arabic
// 		},
// 	}

// 	ctx := context.Background()
// 	_, err := svc.Create(ctx, req, "en")
// 	if err == nil {
// 		t.Fatal("expected error for missing translations, got nil")
// 	}
// 	if appErr, ok := err.(*apperrors.AppError); ok {
// 		if appErr.Code != "zone.missing_translations" {
// 			t.Fatalf("unexpected error code: %s", appErr.Code)
// 		}
// 	} else {
// 		t.Fatalf("expected *apperrors.AppError, got %T", err)
// 	}
// }

// func TestZoneService_Create_MissingLangAttribute(t *testing.T) {
// 	zm := &mockZoneRepo{}
// 	cm := &mockCityRepo{exists: true}
// 	svc := NewZoneService(zm, cm, &mockCategoryRepo{})

// 	req := &dto.CreateZoneRequest{
// 		CityID: uuid.New().String(),
// 		Translations: []dto.ZoneTranslationInput{
// 			{Lang: "en", Name: "Downtown"},
// 			{Lang: "", Name: "NoLang"}, // invalid: missing lang
// 		},
// 	}

// 	ctx := context.Background()
// 	_, err := svc.Create(ctx, req, "en")
// 	if err == nil {
// 		t.Fatal("expected error for missing lang attribute, got nil")
// 	}
// 	if appErr, ok := err.(*apperrors.AppError); ok {
// 		if appErr.Code != "zone.missing_translations" {
// 			t.Fatalf("unexpected error code: %s", appErr.Code)
// 		}
// 	} else {
// 		t.Fatalf("expected *apperrors.AppError, got %T", err)
// 	}
// }
