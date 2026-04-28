package service

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/banners/dto"
	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
	"github.com/robaa12/goorder-backend/internal/modules/banners/repository"
	"gorm.io/gorm"
)

type mockBannerRepository struct {
	createFn           func(ctx context.Context, banner *bannermodels.Banner) error
	getByIDFn          func(ctx context.Context, id uuid.UUID) (*bannermodels.Banner, error)
	listFn             func(ctx context.Context, filter repository.ListFilter) ([]bannermodels.Banner, int64, error)
	listByCityActiveFn func(ctx context.Context, cityID uuid.UUID) ([]bannermodels.Banner, error)
	upsertFn           func(ctx context.Context, rows []bannermodels.BannerTranslation) error
	updateFn           func(ctx context.Context, banner *bannermodels.Banner) error
	deleteFn           func(ctx context.Context, id uuid.UUID) error
}

func (m *mockBannerRepository) Create(ctx context.Context, banner *bannermodels.Banner) error {
	return m.createFn(ctx, banner)
}

func (m *mockBannerRepository) GetByID(ctx context.Context, id uuid.UUID) (*bannermodels.Banner, error) {
	if m.getByIDFn == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return m.getByIDFn(ctx, id)
}

func (m *mockBannerRepository) List(ctx context.Context, filter repository.ListFilter) ([]bannermodels.Banner, int64, error) {
	if m.listFn == nil {
		return nil, 0, nil
	}
	return m.listFn(ctx, filter)
}

func (m *mockBannerRepository) ListByCityActive(ctx context.Context, cityID uuid.UUID) ([]bannermodels.Banner, error) {
	if m.listByCityActiveFn == nil {
		return nil, nil
	}
	return m.listByCityActiveFn(ctx, cityID)
}

func (m *mockBannerRepository) Update(ctx context.Context, banner *bannermodels.Banner) error {
	if m.updateFn == nil {
		return nil
	}
	return m.updateFn(ctx, banner)
}

func (m *mockBannerRepository) UpsertTranslations(ctx context.Context, rows []bannermodels.BannerTranslation) error {
	if m.upsertFn == nil {
		return nil
	}
	return m.upsertFn(ctx, rows)
}

func (m *mockBannerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

type mockStorage struct {
	deleteFn func(ctx context.Context, key string) error
}

func (m *mockStorage) UploadFile(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	_ = ctx
	_ = key
	_ = body
	_ = contentType
	return "", nil
}

func (m *mockStorage) DeleteFile(ctx context.Context, key string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, key)
	}
	return nil
}

type mockCityChecker struct {
	existsFn  func(ctx context.Context, id uuid.UUID) (bool, error)
	getNameFn func(ctx context.Context, id uuid.UUID, lang string) (string, error)
}

func (m *mockCityChecker) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	if m.existsFn != nil {
		return m.existsFn(ctx, id)
	}
	return true, nil
}

func (m *mockCityChecker) GetName(ctx context.Context, id uuid.UUID, lang string) (string, error) {
	if m.getNameFn != nil {
		return m.getNameFn(ctx, id, lang)
	}
	return "Test City", nil
}

func TestCreate_ValidatesCityExists(t *testing.T) {
	svc := NewBannerService(
		&mockBannerRepository{createFn: func(context.Context, *bannermodels.Banner) error { return nil }},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return false, nil }},
	)

	heading := "hello"
	_, err := svc.Create(context.Background(), &dto.CreateBannerRequest{CityID: uuid.New(), Heading: &heading}, "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.city_not_found" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
}

func TestCreate_RequiresImageOrHeading(t *testing.T) {
	svc := NewBannerService(
		&mockBannerRepository{createFn: func(context.Context, *bannermodels.Banner) error { return nil }},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	_, err := svc.Create(context.Background(), &dto.CreateBannerRequest{CityID: uuid.New()}, "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.image_or_heading_required" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
}

func TestCreate_RollsBackUploadedImageOnRepoFailure(t *testing.T) {
	deleteCalled := false
	deletedKey := ""

	repoErr := errors.New("insert failed")
	svc := NewBannerService(
		&mockBannerRepository{createFn: func(context.Context, *bannermodels.Banner) error { return repoErr }},
		&mockStorage{deleteFn: func(_ context.Context, key string) error {
			deleteCalled = true
			deletedKey = key
			return nil
		}},
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	url := "https://zone.b-cdn.net/banners/my-file.jpg"
	_, err := svc.Create(context.Background(), &dto.CreateBannerRequest{CityID: uuid.New(), ImageURL: &url}, "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.create_failed" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
	if !deleteCalled {
		t.Fatal("expected storage delete to be called")
	}
	if deletedKey != "banners/my-file.jpg" {
		t.Fatalf("unexpected deleted key: %s", deletedKey)
	}
}

func TestUpdate_PartialAndClearableFields(t *testing.T) {
	bannerID := uuid.New()
	cityID := uuid.New()

	existingHeading := "Old heading"
	existingDescription := "Old description"
	existingImageURL := "https://zone.b-cdn.net/banners/existing.jpg"
	existing := &bannermodels.Banner{
		BaseModel:   bannermodels.Banner{}.BaseModel,
		CityID:      cityID,
		ImageURL:    &existingImageURL,
		Heading:     &existingHeading,
		Description: &existingDescription,
		IsActive:    true,
	}
	existing.ID = bannerID

	newAction := "app://new-action"
	updatedCalled := false

	svc := NewBannerService(
		&mockBannerRepository{
			getByIDFn: func(context.Context, uuid.UUID) (*bannermodels.Banner, error) {
				bannerCopy := *existing
				return &bannerCopy, nil
			},
			updateFn: func(_ context.Context, banner *bannermodels.Banner) error {
				updatedCalled = true
				if banner.Heading != nil {
					t.Fatalf("expected heading to be cleared")
				}
				if banner.Action == nil || *banner.Action != newAction {
					t.Fatalf("expected action to be updated")
				}
				if banner.Description == nil || *banner.Description != existingDescription {
					t.Fatalf("expected description to remain unchanged")
				}
				return nil
			},
		},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	resp, err := svc.Update(context.Background(), bannerID, &dto.UpdateBannerRequest{
		HeadingSet: true,
		ActionSet:  true,
		Action:     &newAction,
	}, "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updatedCalled {
		t.Fatal("expected repository update to be called")
	}
	if resp == nil {
		t.Fatal("expected response, got nil")
	}
}

func TestUpdate_RequiresImageOrHeadingAfterPatch(t *testing.T) {
	bannerID := uuid.New()
	existingHeading := "Only heading"
	existing := &bannermodels.Banner{Heading: &existingHeading, IsActive: true}
	existing.ID = bannerID

	svc := NewBannerService(
		&mockBannerRepository{
			getByIDFn: func(context.Context, uuid.UUID) (*bannermodels.Banner, error) {
				bannerCopy := *existing
				return &bannerCopy, nil
			},
		},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	_, err := svc.Update(context.Background(), bannerID, &dto.UpdateBannerRequest{
		HeadingSet:  true,
		ImageURLSet: true,
	}, "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.image_or_heading_required" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
}

func TestUpdate_RemovesOldImageWhenImageReplaced(t *testing.T) {
	bannerID := uuid.New()
	cityID := uuid.New()
	oldURL := "https://zone.b-cdn.net/banners/old-image.jpg"
	newURL := "https://zone.b-cdn.net/banners/new-image.jpg"

	getCalls := 0
	updatedCalled := false
	deleteCalled := false
	deletedKey := ""

	svc := NewBannerService(
		&mockBannerRepository{
			getByIDFn: func(context.Context, uuid.UUID) (*bannermodels.Banner, error) {
				getCalls++
				b := &bannermodels.Banner{CityID: cityID, IsActive: true}
				b.ID = bannerID
				if getCalls == 1 {
					b.ImageURL = &oldURL
				} else {
					b.ImageURL = &newURL
				}
				return b, nil
			},
			updateFn: func(_ context.Context, banner *bannermodels.Banner) error {
				updatedCalled = true
				if banner.ImageURL == nil || *banner.ImageURL != newURL {
					t.Fatalf("expected image URL to be replaced")
				}
				return nil
			},
		},
		&mockStorage{deleteFn: func(_ context.Context, key string) error {
			deleteCalled = true
			deletedKey = key
			return nil
		}},
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	resp, err := svc.Update(context.Background(), bannerID, &dto.UpdateBannerRequest{
		ImageURLSet: true,
		ImageURL:    &newURL,
	}, "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updatedCalled {
		t.Fatal("expected repository update to be called")
	}
	if !deleteCalled {
		t.Fatal("expected old image delete to be called")
	}
	if deletedKey != "banners/old-image.jpg" {
		t.Fatalf("unexpected deleted key: %s", deletedKey)
	}
	if resp == nil || resp.ImageURL == nil || *resp.ImageURL != newURL {
		t.Fatalf("expected response to include new image URL")
	}
}

func TestUpdate_RollsBackUploadedImageOnTranslationFailure(t *testing.T) {
	bannerID := uuid.New()
	cityID := uuid.New()
	oldURL := "https://zone.b-cdn.net/banners/old-image.jpg"
	newURL := "https://zone.b-cdn.net/banners/new-image.jpg"

	deleteCalled := false
	deletedKey := ""
	enHeading := "Updated heading"

	svc := NewBannerService(
		&mockBannerRepository{
			getByIDFn: func(context.Context, uuid.UUID) (*bannermodels.Banner, error) {
				b := &bannermodels.Banner{CityID: cityID, IsActive: true}
				b.ID = bannerID
				b.ImageURL = &oldURL
				return b, nil
			},
			updateFn: func(_ context.Context, banner *bannermodels.Banner) error {
				banner.ImageURL = &newURL
				return nil
			},
			upsertFn: func(context.Context, []bannermodels.BannerTranslation) error {
				return errors.New("upsert translations failed")
			},
		},
		&mockStorage{deleteFn: func(_ context.Context, key string) error {
			deleteCalled = true
			deletedKey = key
			return nil
		}},
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	_, err := svc.Update(context.Background(), bannerID, &dto.UpdateBannerRequest{
		ImageURLSet:     true,
		ImageURL:        &newURL,
		TranslationsSet: true,
		Translations: []dto.TranslationInput{
			{Lang: "en", Heading: &enHeading},
		},
	}, "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.update_failed" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
	if !deleteCalled {
		t.Fatal("expected uploaded image rollback delete to be called")
	}
	if deletedKey != "banners/new-image.jpg" {
		t.Fatalf("unexpected deleted key: %s", deletedKey)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewBannerService(
		&mockBannerRepository{deleteFn: func(context.Context, uuid.UUID) error { return gorm.ErrRecordNotFound }},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	err := svc.Delete(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.StatusCode != 404 {
		t.Fatalf("status code = %d, want 404", appErr.StatusCode)
	}
}

func TestListActiveByCity_ValidatesCity(t *testing.T) {
	svc := NewBannerService(
		&mockBannerRepository{},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return false, nil }},
	)

	_, err := svc.ListActiveByCity(context.Background(), uuid.New(), "en")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != "banner.city_not_found" {
		t.Fatalf("unexpected error code: %s", appErr.Code)
	}
}

func TestCreate_AcceptsLocalizedHeadingWithoutImage(t *testing.T) {
	created := false
	svc := NewBannerService(
		&mockBannerRepository{
			createFn: func(context.Context, *bannermodels.Banner) error {
				created = true
				return nil
			},
		},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	enHeading := "Weekend offers"
	arHeading := "عروض نهاية الأسبوع"
	resp, err := svc.Create(context.Background(), &dto.CreateBannerRequest{
		CityID: uuid.New(),
		Translations: []dto.TranslationInput{
			{Lang: "en", Heading: &enHeading},
			{Lang: "ar", Heading: &arHeading},
		},
	}, "ar")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !created {
		t.Fatal("expected create to be called")
	}
	if resp.Heading == nil || *resp.Heading != arHeading {
		t.Fatalf("expected Arabic heading in response, got %#v", resp.Heading)
	}
}

func TestCreate_ResolvesLocalizedCtaActionText(t *testing.T) {
	enHeading := "Weekend offers"
	enDesc := "Up to 30 percent off"
	enCTA := "Shop now"
	arHeading := "عروض نهاية الأسبوع"
	arDesc := "خصومات حتى ٣٠ بالمئة"
	arCTA := "تسوق الآن"

	svc := NewBannerService(
		&mockBannerRepository{createFn: func(context.Context, *bannermodels.Banner) error { return nil }},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	resp, err := svc.Create(context.Background(), &dto.CreateBannerRequest{
		CityID: uuid.New(),
		Translations: []dto.TranslationInput{
			{Lang: "en", Heading: &enHeading, Description: &enDesc, CtaActionText: &enCTA},
			{Lang: "ar", Heading: &arHeading, Description: &arDesc, CtaActionText: &arCTA},
		},
	}, "ar")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.CtaActionText == nil || *resp.CtaActionText != arCTA {
		t.Fatalf("expected Arabic CTA text in response, got %#v", resp.CtaActionText)
	}
	if resp.Heading == nil || *resp.Heading != arHeading {
		t.Fatalf("expected Arabic heading in response, got %#v", resp.Heading)
	}
	if resp.Description == nil || *resp.Description != arDesc {
		t.Fatalf("expected Arabic description in response, got %#v", resp.Description)
	}
}

func TestGetByID_FallbacksToEnglishForMissingLanguage(t *testing.T) {
	bannerID := uuid.New()
	cityID := uuid.New()
	enHeading := "Weekend offers"
	enDesc := "Up to 30 percent off"
	enCTA := "Shop now"

	svc := NewBannerService(
		&mockBannerRepository{getByIDFn: func(context.Context, uuid.UUID) (*bannermodels.Banner, error) {
			b := &bannermodels.Banner{CityID: cityID, IsActive: true}
			b.ID = bannerID
			b.Translations = []bannermodels.BannerTranslation{
				{BannerID: bannerID, Field: "heading", Lang: "en", Value: enHeading},
				{BannerID: bannerID, Field: "description", Lang: "en", Value: enDesc},
				{BannerID: bannerID, Field: "cta_action_text", Lang: "en", Value: enCTA},
			}
			return b, nil
		}},
		nil,
		&mockCityChecker{existsFn: func(context.Context, uuid.UUID) (bool, error) { return true, nil }},
	)

	resp, err := svc.GetByID(context.Background(), bannerID, "ar")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Heading == nil || *resp.Heading != enHeading {
		t.Fatalf("expected English heading fallback, got %#v", resp.Heading)
	}
	if resp.CtaActionText == nil || *resp.CtaActionText != enCTA {
		t.Fatalf("expected English CTA fallback, got %#v", resp.CtaActionText)
	}
}
