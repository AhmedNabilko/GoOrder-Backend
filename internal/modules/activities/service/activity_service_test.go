package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	activitydto "github.com/robaa12/goorder-backend/internal/modules/activities/dto"
	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
	activityrepo "github.com/robaa12/goorder-backend/internal/modules/activities/repository"
)

type mockActivityRepository struct {
	listFn    func(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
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
	}

	err := svc.Delete(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestActivityServiceList_MapsFilters(t *testing.T) {
	query := "football"
	category := "SPORTS"
	cityID := uuid.New()
	isActive := true
	captured := activityrepo.ActivityFilter{}

	svc := &ActivityService{
		repo: &mockActivityRepository{
			listFn: func(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error) {
				captured = filter
				return []activitymodels.Activity{{
					Category: activitymodels.ActivityCategorySports,
					Address:  "Address",
					Translations: []activitymodels.ActivityTranslation{
						{Field: "name", Lang: "en", Value: "Football Tournament"},
					},
				}}, nil
			},
		},
	}

	_, err := svc.List(context.Background(), "ar", &activitydto.ActivityListRequest{
		Query:    &query,
		Category: &category,
		CityID:   &cityID,
		IsActive: &isActive,
		Sort:     "name",
		Order:    "asc",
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
	if captured.Category == nil || *captured.Category != category {
		t.Fatal("expected category filter to be propagated")
	}
	if captured.CityID == nil || *captured.CityID != cityID {
		t.Fatal("expected city filter to be propagated")
	}
	if captured.IsActive == nil || *captured.IsActive != isActive {
		t.Fatal("expected is_active filter to be propagated")
	}
}
