package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	malldto "github.com/robaa12/goorder-backend/internal/modules/malls/dto"
	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
	mallrepo "github.com/robaa12/goorder-backend/internal/modules/malls/repository"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

type mockMallRepository struct {
	listFn            func(ctx context.Context, filter mallrepo.MallFilter) ([]mallmodels.Mall, error)
	getByIDFn         func(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error)
	deleteFn          func(ctx context.Context, id uuid.UUID) error
	listStoresFn      func(ctx context.Context, mallID uuid.UUID) ([]storemodels.Store, error)
	getMallMetricsFn  func(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]mallrepo.MallMetrics, error)
	getStoreRatingsFn func(ctx context.Context, storeIDs []uuid.UUID) (map[uuid.UUID]float64, error)
}

func (m *mockMallRepository) Create(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID) error {
	return errors.New("not implemented")
}
func (m *mockMallRepository) Update(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID, replaceImages bool, replaceSocialLinks bool, upsertTranslations bool, replaceCategories bool) error {
	return errors.New("not implemented")
}
func (m *mockMallRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return errors.New("not implemented")
}
func (m *mockMallRepository) GetByID(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, errors.New("not implemented")
}
func (m *mockMallRepository) List(ctx context.Context, filter mallrepo.MallFilter) ([]mallmodels.Mall, int64, error) {
	if m.listFn != nil {
		malls, err := m.listFn(ctx, filter)
		return malls, int64(len(malls)), err
	}
	return nil, 0, errors.New("not implemented")
}
func (m *mockMallRepository) ListStores(ctx context.Context, mallID uuid.UUID) ([]storemodels.Store, error) {
	if m.listStoresFn != nil {
		return m.listStoresFn(ctx, mallID)
	}
	return nil, errors.New("not implemented")
}
func (m *mockMallRepository) GetMallMetrics(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]mallrepo.MallMetrics, error) {
	if m.getMallMetricsFn != nil {
		return m.getMallMetricsFn(ctx, mallIDs)
	}
	return map[uuid.UUID]mallrepo.MallMetrics{}, nil
}
func (m *mockMallRepository) GetStoreAverageRatings(ctx context.Context, storeIDs []uuid.UUID) (map[uuid.UUID]float64, error) {
	if m.getStoreRatingsFn != nil {
		return m.getStoreRatingsFn(ctx, storeIDs)
	}
	return map[uuid.UUID]float64{}, nil
}

func TestMallServiceList_MapsFilters(t *testing.T) {
	query := "mall"
	categoryID := uuid.New()
	cityID := uuid.New()
	captured := mallrepo.MallFilter{}

	svc := &MallService{
		repo: &mockMallRepository{
			listFn: func(ctx context.Context, filter mallrepo.MallFilter) ([]mallmodels.Mall, error) {
				captured = filter
				return []mallmodels.Mall{{Address: "Address 1", Translations: []mallmodels.MallTranslation{{Field: "name", Lang: "en", Value: "Mall One"}}}}, nil
			},
		},
	}

	_, total, err := svc.List(context.Background(), "ar", &malldto.MallListRequest{
		Query:      &query,
		CategoryID: &categoryID,
		CityID:     &cityID,
		Sort:       "name",
		Order:      "asc",
	}, uuid.Nil)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if total != 1 {
		t.Fatalf("expected total 1, got %d", total)
	}
	if captured.Lang != "ar" || captured.Sort != "name" || captured.Order != "asc" {
		t.Fatalf("unexpected filter captured: %+v", captured)
	}
	if captured.Query == nil || *captured.Query != "mall" {
		t.Fatalf("expected query filter to be propagated")
	}
	if captured.CategoryID == nil || *captured.CategoryID != categoryID {
		t.Fatalf("expected category filter to be propagated")
	}
	if captured.CityID == nil || *captured.CityID != cityID {
		t.Fatalf("expected city filter to be propagated")
	}
}

func TestMallServiceOverview_Summary(t *testing.T) {
	mallID := uuid.New()
	store1 := storemodels.Store{IsOpen: true, IsFeatured: true}
	store1.ID = uuid.New()
	store1.Translations = []storemodels.StoreTranslation{{Field: "name", Lang: "en", Value: "Store 1"}}
	store1.Categories = []categorymodels.Category{{
		Slug:         "food",
		Translations: []categorymodels.CategoryTranslation{{Field: "name", Lang: "en", Value: "Food"}},
	}}

	store2 := storemodels.Store{IsOpen: false, IsFeatured: false}
	store2.ID = uuid.New()
	store2.Translations = []storemodels.StoreTranslation{{Field: "name", Lang: "en", Value: "Store 2"}}

	svc := &MallService{
		repo: &mockMallRepository{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error) {
				m := &mallmodels.Mall{Address: "Addr", Translations: []mallmodels.MallTranslation{{Field: "name", Lang: "en", Value: "Mall"}}}
				m.ID = mallID
				return m, nil
			},
			listStoresFn: func(ctx context.Context, id uuid.UUID) ([]storemodels.Store, error) {
				return []storemodels.Store{store1, store2}, nil
			},
			getMallMetricsFn: func(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]mallrepo.MallMetrics, error) {
				return map[uuid.UUID]mallrepo.MallMetrics{
					mallID: {StoresCount: 2, AvgRating: 4.25},
				}, nil
			},
			getStoreRatingsFn: func(ctx context.Context, storeIDs []uuid.UUID) (map[uuid.UUID]float64, error) {
				return map[uuid.UUID]float64{
					store1.ID: 4.8,
					store2.ID: 3.9,
				}, nil
			},
		},
	}

	resp, err := svc.Overview(context.Background(), mallID, "en")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if resp.Summary.TotalStores != 2 {
		t.Fatalf("expected total stores 2, got %d", resp.Summary.TotalStores)
	}
	if resp.Summary.OpenStores != 1 {
		t.Fatalf("expected open stores 1, got %d", resp.Summary.OpenStores)
	}
	if resp.Summary.FeaturedCount != 1 {
		t.Fatalf("expected featured stores 1, got %d", resp.Summary.FeaturedCount)
	}
	if resp.Summary.ByCategory["Food"] != 1 {
		t.Fatalf("expected Food category count 1, got %d", resp.Summary.ByCategory["Food"])
	}
	if resp.Summary.ByCategory["uncategorized"] != 1 {
		t.Fatalf("expected uncategorized count 1, got %d", resp.Summary.ByCategory["uncategorized"])
	}
	if resp.Mall.StoresCount != 2 {
		t.Fatalf("expected mall stores_count 2, got %d", resp.Mall.StoresCount)
	}
	if resp.Mall.AvgRating != 4.25 {
		t.Fatalf("expected mall avg_rating 4.25, got %f", resp.Mall.AvgRating)
	}
	if len(resp.Stores) != 2 {
		t.Fatalf("expected 2 stores in response, got %d", len(resp.Stores))
	}
	if resp.Stores[0].AvgRating != 4.8 {
		t.Fatalf("expected first store avg_rating 4.8, got %f", resp.Stores[0].AvgRating)
	}
	if resp.Stores[1].AvgRating != 3.9 {
		t.Fatalf("expected second store avg_rating 3.9, got %f", resp.Stores[1].AvgRating)
	}
}

func TestMallServiceAdminGetByID_ReturnsAllTranslations(t *testing.T) {
	mallID := uuid.New()
	svc := &MallService{
		repo: &mockMallRepository{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error) {
				m := &mallmodels.Mall{
					Address: "Mall Address",
					Translations: []mallmodels.MallTranslation{
						{Field: "name", Lang: "en", Value: "Mall One"},
						{Field: "description", Lang: "en", Value: "English description"},
						{Field: "name", Lang: "ar", Value: "مول واحد"},
						{Field: "description", Lang: "ar", Value: "وصف عربي"},
					},
				}
				m.ID = mallID
				return m, nil
			},
			getMallMetricsFn: func(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]mallrepo.MallMetrics, error) {
				return map[uuid.UUID]mallrepo.MallMetrics{
					mallID: {StoresCount: 3, AvgRating: 4.5},
				}, nil
			},
		},
	}

	resp, err := svc.AdminGetByID(context.Background(), mallID, "ar")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if resp.ID != mallID {
		t.Fatalf("expected mall ID %s, got %s", mallID, resp.ID)
	}
	if resp.StoresCount != 3 {
		t.Fatalf("expected stores_count 3, got %d", resp.StoresCount)
	}
	if resp.AvgRating != 4.5 {
		t.Fatalf("expected avg_rating 4.5, got %f", resp.AvgRating)
	}
	if len(resp.Translations) != 2 {
		t.Fatalf("expected 2 translations, got %d", len(resp.Translations))
	}
	if resp.Translations[0].Lang != "en" || resp.Translations[0].Name != "Mall One" {
		t.Fatalf("unexpected first translation: %+v", resp.Translations[0])
	}
	if resp.Translations[1].Lang != "ar" || resp.Translations[1].Description != "وصف عربي" {
		t.Fatalf("unexpected second translation: %+v", resp.Translations[1])
	}
}

func TestMallServiceDelete_Success(t *testing.T) {
	id := uuid.New()
	called := false

	svc := &MallService{
		repo: &mockMallRepository{
			getByIDFn: func(ctx context.Context, mallID uuid.UUID) (*mallmodels.Mall, error) {
				m := &mallmodels.Mall{Address: "Mall Address"}
				m.ID = mallID
				return m, nil
			},
			deleteFn: func(ctx context.Context, mallID uuid.UUID) error {
				called = true
				if mallID != id {
					t.Fatalf("unexpected id passed to delete: %s", mallID)
				}
				return nil
			},
		},
	}

	err := svc.Delete(context.Background(), id)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !called {
		t.Fatal("expected delete to be called")
	}
}

func TestMallServiceDelete_NotFound(t *testing.T) {
	id := uuid.New()

	svc := &MallService{
		repo: &mockMallRepository{
			getByIDFn: func(ctx context.Context, mallID uuid.UUID) (*mallmodels.Mall, error) {
				return nil, errors.New("not found")
			},
		},
	}

	err := svc.Delete(context.Background(), id)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
