package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	activitydto "github.com/robaa12/goorder-backend/internal/modules/activities/dto"
	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
	activityrepo "github.com/robaa12/goorder-backend/internal/modules/activities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/zones/models"
	zonemodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
	"gorm.io/gorm"
)

type mockActivityRepository struct {
	listFn    func(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
}

type mockZoneRepository struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (*zonemodels.Zone, error)
}

func (m *mockActivityRepository) Create(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage) error {
	return errors.New("not implemented")
}

func (m *mockActivityRepository) Update(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage, replaceImages bool, upsertTranslations bool) error {
	return errors.New("not implemented")
}

func (m *mockActivityRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockActivityRepository) GetByID(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockActivityRepository) List(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *mockZoneRepository) Create(ctx context.Context, zone *zonemodels.Zone) error {
	return errors.New("not implemented")
}
func (m *mockZoneRepository) CreateWithTranslations(ctx context.Context, zone *zonemodels.Zone, translations []zonemodels.ZoneTranslation) error {
	return errors.New("not implemented")
}
func (m *mockZoneRepository) GetByID(ctx context.Context, id uuid.UUID) (*zonemodels.Zone, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, errors.New("not implemented")
}
func (m *mockZoneRepository) GetByIDWithLang(ctx context.Context, id uuid.UUID, lang string) (*zonemodels.Zone, string, error) {
	return nil, "", errors.New("not implemented")
}
func (m *mockZoneRepository) GetByIDWithTranslations(ctx context.Context, id uuid.UUID) (*zonemodels.Zone, []zonemodels.ZoneTranslation, error) {
	return nil, nil, errors.New("not implemented")
}
func (m *mockZoneRepository) List(ctx context.Context, filter zonerepo.ListFilter) ([]zonemodels.Zone, int64, error) {
	return nil, 0, errors.New("not implemented")
}
func (m *mockZoneRepository) ListWithLang(ctx context.Context, filter zonerepo.ListFilter, lang string) ([]zonemodels.Zone, []string, int64, error) {
	return nil, nil, 0, errors.New("not implemented")
}
func (m *mockZoneRepository) Update(ctx context.Context, zone *zonemodels.Zone) error {
	return errors.New("not implemented")
}
func (m *mockZoneRepository) GetZoneMetrics(ctx context.Context, zoneIDs []uuid.UUID) (map[uuid.UUID]zonerepo.ZoneMetrics, error) {
	return map[uuid.UUID]zonerepo.ZoneMetrics{}, errors.New("not implemented")
}
func (m *mockZoneRepository) CreateTranslations(ctx context.Context, translations []zonemodels.ZoneTranslation) error {
	return errors.New("not implemented")
}
func (m *mockZoneRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return errors.New("not implemented")
}
func (m *mockZoneRepository) UpsertTranslations(ctx context.Context, translations []zonemodels.ZoneTranslation) error {
	return errors.New("not implemented")
}

func (m *mockZoneRepository) WithTX(tx *gorm.DB) *zonerepo.GORMZoneRepository {
	return nil
}
func (m *mockZoneRepository) CreateZone(ctx context.Context, zone *models.Zone) error {
	return errors.New("not implemented")
}

func TestActivityServiceAdminGetByID_ReturnsAllTranslations(t *testing.T) {
	activityID := uuid.New()
	categoryID := uuid.New()
	svc := &ActivityService{
		repo: &mockActivityRepository{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
				a := &activitymodels.Activity{
					CategoryID: categoryID,
					Price:      150,
					Address:    "New Cairo",
					Translations: []activitymodels.ActivityTranslation{
						{Field: "name", Lang: "en", Value: "Football Tournament"},
						{Field: "name", Lang: "ar", Value: "بطولة كرة قدم"},
					},
				}
				a.ID = activityID
				return a, nil
			},
		},
		zoneRepo: &mockZoneRepository{},
	}

	resp, err := svc.AdminGetByID(context.Background(), activityID)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if resp.ID != activityID {
		t.Fatalf("expected activity ID %s, got %s", activityID, resp.ID)
	}
	if resp.CategoryID != categoryID {
		t.Fatalf("expected category_id %s, got %s", categoryID, resp.CategoryID)
	}
	if len(resp.Translations) != 2 {
		t.Fatalf("expected 2 translations, got %d", len(resp.Translations))
	}
	if resp.Translations[0] != (activitydto.ActivityLangTranslation{Lang: "en", Name: "Football Tournament"}) {
		t.Fatalf("unexpected first translation: %+v", resp.Translations[0])
	}
	if resp.Translations[1] != (activitydto.ActivityLangTranslation{Lang: "ar", Name: "بطولة كرة قدم"}) {
		t.Fatalf("unexpected second translation: %+v", resp.Translations[1])
	}
}

func TestActivityServiceDelete_Success(t *testing.T) {
	id := uuid.New()
	called := false

	svc := &ActivityService{
		repo: &mockActivityRepository{
			getByIDFn: func(ctx context.Context, activityID uuid.UUID) (*activitymodels.Activity, error) {
				a := &activitymodels.Activity{Address: "Address"}
				a.ID = activityID
				return a, nil
			},
			deleteFn: func(ctx context.Context, activityID uuid.UUID) error {
				called = true
				if activityID != id {
					t.Fatalf("unexpected id passed to delete: %s", activityID)
				}
				return nil
			},
		},
		zoneRepo: &mockZoneRepository{},
	}

	err := svc.Delete(context.Background(), id)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !called {
		t.Fatal("expected delete to be called")
	}
}

func TestActivityServiceDelete_NotFound(t *testing.T) {
	svc := &ActivityService{
		repo: &mockActivityRepository{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
				return nil, errors.New("not found")
			},
		},
		zoneRepo: &mockZoneRepository{},
	}

	err := svc.Delete(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestActivityServiceList_MapsFilters(t *testing.T) {
	query := "football"
	categoryID := uuid.New()
	cityID := uuid.New()
	isActive := true
	captured := activityrepo.ActivityFilter{}

	svc := &ActivityService{
		repo: &mockActivityRepository{
			listFn: func(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error) {
				captured = filter
				return []activitymodels.Activity{{
					CategoryID: categoryID,
					Address:    "Address",
					Translations: []activitymodels.ActivityTranslation{
						{Field: "name", Lang: "en", Value: "Football Tournament"},
					},
				}}, nil
			},
		},
	}

	_, err := svc.List(context.Background(), "ar", &activitydto.ActivityListRequest{
		Query:      &query,
		CategoryID: &categoryID,
		CityID:     &cityID,
		IsActive:   &isActive,
		Sort:       "name",
		Order:      "asc",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if captured.Lang != "ar" || captured.Sort != "name" || captured.Order != "asc" {
		t.Fatalf("unexpected filter captured: %+v", captured)
	}
	if captured.Query == nil || *captured.Query != query {
		t.Fatal("expected query filter to be propagated")
	}
	if captured.CategoryID == nil || *captured.CategoryID != categoryID {
		t.Fatal("expected category_id filter to be propagated")
	}
	if captured.CityID == nil || *captured.CityID != cityID {
		t.Fatal("expected city filter to be propagated")
	}
	if captured.IsActive == nil || *captured.IsActive != isActive {
		t.Fatal("expected is_active filter to be propagated")
	}
}
