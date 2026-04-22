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
	getByIDFn func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error)
}

func (m *mockActivityRepository) Create(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage) error {
	return errors.New("not implemented")
}

func (m *mockActivityRepository) Update(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage, replaceImages bool, upsertTranslations bool) error {
	return errors.New("not implemented")
}

func (m *mockActivityRepository) GetByID(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockActivityRepository) List(ctx context.Context, filter activityrepo.ActivityFilter) ([]activitymodels.Activity, error) {
	return nil, errors.New("not implemented")
}

type mockCityRepository struct{}

func (m *mockCityRepository) GetByID(ctx context.Context, id uuid.UUID) (interface{}, error) {
	return nil, nil
}

func TestActivityServiceAdminGetByID_ReturnsAllTranslations(t *testing.T) {
	activityID := uuid.New()
	svc := &ActivityService{
		repo: &mockActivityRepository{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
				a := &activitymodels.Activity{
					Category: activitymodels.ActivityCategorySports,
					Price:    150,
					Address:  "New Cairo",
					Translations: []activitymodels.ActivityTranslation{
						{Field: "name", Lang: "en", Value: "Football Tournament"},
						{Field: "name", Lang: "ar", Value: "بطولة كرة قدم"},
					},
				}
				a.ID = activityID
				return a, nil
			},
		},
	}

	resp, err := svc.AdminGetByID(context.Background(), activityID)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if resp.ID != activityID {
		t.Fatalf("expected activity ID %s, got %s", activityID, resp.ID)
	}
	if resp.Category != string(activitymodels.ActivityCategorySports) {
		t.Fatalf("expected category %s, got %s", activitymodels.ActivityCategorySports, resp.Category)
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
