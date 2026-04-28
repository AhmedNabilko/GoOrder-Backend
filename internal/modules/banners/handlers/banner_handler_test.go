package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/middleware"
	"github.com/robaa12/goorder-backend/internal/modules/banners/dto"
	bannerservice "github.com/robaa12/goorder-backend/internal/modules/banners/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

type mockBannerService struct {
	createFn           func(ctx context.Context, req *dto.CreateBannerRequest, lang string) (*dto.BannerResponse, error)
	getByIDFn          func(ctx context.Context, id uuid.UUID, lang string) (*dto.BannerResponse, error)
	listFn             func(ctx context.Context, query *dto.ListBannersQuery, lang string) ([]dto.BannerResponse, int64, error)
	updateFn           func(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, lang string) (*dto.BannerResponse, error)
	deleteFn           func(ctx context.Context, id uuid.UUID) error
	listByCityActiveFn func(ctx context.Context, cityID uuid.UUID, lang string) ([]dto.BannerResponse, error)
}

func (m *mockBannerService) Create(ctx context.Context, req *dto.CreateBannerRequest, lang string) (*dto.BannerResponse, error) {
	return m.createFn(ctx, req, lang)
}

func (m *mockBannerService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.BannerResponse, error) {
	if m.getByIDFn == nil {
		return nil, nil
	}
	return m.getByIDFn(ctx, id, lang)
}

func (m *mockBannerService) List(ctx context.Context, query *dto.ListBannersQuery, lang string) ([]dto.BannerResponse, int64, error) {
	if m.listFn == nil {
		return nil, 0, nil
	}
	return m.listFn(ctx, query, lang)
}

func (m *mockBannerService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, lang string) (*dto.BannerResponse, error) {
	if m.updateFn == nil {
		return nil, nil
	}
	return m.updateFn(ctx, id, req, lang)
}

func (m *mockBannerService) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func (m *mockBannerService) ListActiveByCity(ctx context.Context, cityID uuid.UUID, lang string) ([]dto.BannerResponse, error) {
	if m.listByCityActiveFn == nil {
		return nil, nil
	}
	return m.listByCityActiveFn(ctx, cityID, lang)
}

var _ bannerservice.BannerService = (*mockBannerService)(nil)

type mockStorage struct {
	uploadFn func(ctx context.Context, key string, body io.Reader, contentType string) (string, error)
}

func (m *mockStorage) UploadFile(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	if m.uploadFn != nil {
		return m.uploadFn(ctx, key, body, contentType)
	}
	return "", nil
}

func (m *mockStorage) DeleteFile(ctx context.Context, key string) error {
	_ = ctx
	_ = key
	return nil
}

func TestCreateMultipartSuccess(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}
	cityID := uuid.New()

	uploadCalled := false
	serviceCalled := false

	storage := &mockStorage{uploadFn: func(_ context.Context, _ string, _ io.Reader, _ string) (string, error) {
		uploadCalled = true
		return "https://zone.b-cdn.net/banners/new-banner.jpg", nil
	}}

	svc := &mockBannerService{createFn: func(_ context.Context, req *dto.CreateBannerRequest, _ string) (*dto.BannerResponse, error) {
		serviceCalled = true
		if req.ImageURL == nil || *req.ImageURL == "" {
			t.Fatalf("expected image URL to be set from upload")
		}
		return &dto.BannerResponse{ID: uuid.New().String(), CityID: req.CityID.String(), ImageURL: req.ImageURL, IsActive: true}, nil
	}}

	handler := NewBannerHandler(svc, storage)
	app := fiber.New()
	app.Post("/api/v1/admin/banners", handler.Create)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("city_id", cityID.String())
	_ = writer.WriteField("heading", "Weekend Offers")

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="image"; filename="banner.jpg"`)
	h.Set("Content-Type", "image/jpeg")
	part, err := writer.CreatePart(h)
	if err != nil {
		t.Fatalf("failed to create multipart part: %v", err)
	}
	if _, err := part.Write([]byte("fake-image-content")); err != nil {
		t.Fatalf("failed to write multipart image: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	req := httptest.NewRequest("POST", "/api/v1/admin/banners", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}
	if !uploadCalled {
		t.Fatal("expected upload to be called")
	}
	if !serviceCalled {
		t.Fatal("expected service create to be called")
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Fatal("expected success=true")
	}
}

func TestCreateNonAdminRejected(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}

	svc := &mockBannerService{createFn: func(_ context.Context, _ *dto.CreateBannerRequest, _ string) (*dto.BannerResponse, error) {
		t.Fatal("service should not be called for non-admin")
		return nil, nil
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()

	adminOnly := app.Group("/api/v1/admin/banners",
		func(c *fiber.Ctx) error {
			c.Locals("role", "customer")
			return c.Next()
		},
		middleware.RequireAdmin(),
	)
	adminOnly.Post("", handler.Create)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("city_id", uuid.New().String())
	_ = writer.WriteField("heading", "Only heading")
	_ = writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/admin/banners", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Fatal("expected success=false")
	}
	if result.Error == nil || result.Error.Code != "auth.insufficient_permissions" {
		t.Fatalf("unexpected error code: %+v", result.Error)
	}
}

func TestCreateLocalization_Arabic(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}

	cityID := uuid.New()

	svc := &mockBannerService{createFn: func(_ context.Context, req *dto.CreateBannerRequest, _ string) (*dto.BannerResponse, error) {
		return &dto.BannerResponse{ID: uuid.New().String(), CityID: req.CityID.String(), IsActive: true}, nil
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("lang", c.Get("Accept-Language"))
		return c.Next()
	})
	app.Post("/api/v1/admin/banners", handler.Create)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("city_id", cityID.String())
	_ = writer.WriteField("heading", "عرض نهاية الأسبوع")
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	req := httptest.NewRequest("POST", "/api/v1/admin/banners", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept-Language", "ar")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Message != "تم إنشاء البانر بنجاح" {
		t.Fatalf("message = %q, want Arabic translation", result.Message)
	}
}

func TestGetByIDLocalization_NotFoundArabic(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}
	bannerID := uuid.New()

	svc := &mockBannerService{getByIDFn: func(_ context.Context, _ uuid.UUID, _ string) (*dto.BannerResponse, error) {
		return nil, apperrors.NewAppError("banner.not_found", "Banner not found", fiber.StatusNotFound, nil)
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("lang", c.Get("Accept-Language"))
		return c.Next()
	})
	app.Get("/api/v1/admin/banners/:id", handler.GetByID)

	req := httptest.NewRequest("GET", "/api/v1/admin/banners/"+bannerID.String(), nil)
	req.Header.Set("Accept-Language", "ar")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Error == nil {
		t.Fatal("expected error payload")
	}
	if result.Error.Code != "banner.not_found" {
		t.Fatalf("error code = %q, want banner.not_found", result.Error.Code)
	}
	if result.Error.Message != "البانر غير موجود" {
		t.Fatalf("error message = %q, want Arabic translation", result.Error.Message)
	}
}

func TestAdminLifecycleEndpoints(t *testing.T) {
	validators.InitValidator()
	bannerID := uuid.New()
	cityID := uuid.New()

	svc := &mockBannerService{
		listFn: func(_ context.Context, query *dto.ListBannersQuery, _ string) ([]dto.BannerResponse, int64, error) {
			if query.Page != 1 || query.Limit != 20 {
				t.Fatalf("unexpected pagination defaults: page=%d limit=%d", query.Page, query.Limit)
			}
			return []dto.BannerResponse{{ID: bannerID.String(), CityID: cityID.String(), IsActive: true}}, 1, nil
		},
		getByIDFn: func(_ context.Context, id uuid.UUID, _ string) (*dto.BannerResponse, error) {
			if id != bannerID {
				t.Fatalf("unexpected id: %s", id)
			}
			return &dto.BannerResponse{ID: id.String(), CityID: cityID.String(), IsActive: true}, nil
		},
		updateFn: func(_ context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, _ string) (*dto.BannerResponse, error) {
			if id != bannerID {
				t.Fatalf("unexpected id: %s", id)
			}
			if !req.HeadingSet {
				t.Fatal("expected heading to be marked as set")
			}
			if req.Heading != nil {
				t.Fatal("expected heading clear to set nil")
			}
			active := false
			return &dto.BannerResponse{ID: id.String(), CityID: cityID.String(), IsActive: active}, nil
		},
		deleteFn: func(_ context.Context, id uuid.UUID) error {
			if id != bannerID {
				t.Fatalf("unexpected id: %s", id)
			}
			return nil
		},
	}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	admin := app.Group("/api/v1/admin/banners")
	admin.Get("", handler.ListAdmin)
	admin.Get("/:id", handler.GetByID)
	admin.Put("/:id", handler.Update)
	admin.Delete("/:id", handler.Delete)

	listReq := httptest.NewRequest("GET", "/api/v1/admin/banners", nil)
	listResp, err := app.Test(listReq, -1)
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	if listResp.StatusCode != fiber.StatusOK {
		t.Fatalf("list status = %d, want %d", listResp.StatusCode, fiber.StatusOK)
	}

	getReq := httptest.NewRequest("GET", "/api/v1/admin/banners/"+bannerID.String(), nil)
	getResp, err := app.Test(getReq, -1)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if getResp.StatusCode != fiber.StatusOK {
		t.Fatalf("get status = %d, want %d", getResp.StatusCode, fiber.StatusOK)
	}

	updateBody := &bytes.Buffer{}
	updateWriter := multipart.NewWriter(updateBody)
	_ = updateWriter.WriteField("heading", "")
	if err := updateWriter.Close(); err != nil {
		t.Fatalf("failed to close update multipart writer: %v", err)
	}
	updateReq := httptest.NewRequest("PUT", "/api/v1/admin/banners/"+bannerID.String(), updateBody)
	updateReq.Header.Set("Content-Type", updateWriter.FormDataContentType())
	updateResp, err := app.Test(updateReq, -1)
	if err != nil {
		t.Fatalf("update error: %v", err)
	}
	if updateResp.StatusCode != fiber.StatusOK {
		t.Fatalf("update status = %d, want %d", updateResp.StatusCode, fiber.StatusOK)
	}

	deleteReq := httptest.NewRequest("DELETE", "/api/v1/admin/banners/"+bannerID.String(), nil)
	deleteResp, err := app.Test(deleteReq, -1)
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}
	if deleteResp.StatusCode != fiber.StatusOK {
		t.Fatalf("delete status = %d, want %d", deleteResp.StatusCode, fiber.StatusOK)
	}
}

func TestUpdateMultipartImageSetsImageURLPatch(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}

	bannerID := uuid.New()
	uploadedURL := "https://zone.b-cdn.net/banners/replacement.jpg"
	uploadCalled := false
	updateCalled := false

	storage := &mockStorage{uploadFn: func(_ context.Context, _ string, _ io.Reader, _ string) (string, error) {
		uploadCalled = true
		return uploadedURL, nil
	}}

	svc := &mockBannerService{updateFn: func(_ context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, _ string) (*dto.BannerResponse, error) {
		updateCalled = true
		if id != bannerID {
			t.Fatalf("unexpected id: %s", id)
		}
		if !req.ImageURLSet {
			t.Fatal("expected image_url to be marked as set")
		}
		if req.ImageURL == nil || *req.ImageURL != uploadedURL {
			t.Fatalf("unexpected image_url: %#v", req.ImageURL)
		}
		return &dto.BannerResponse{ID: id.String(), CityID: uuid.New().String(), ImageURL: req.ImageURL, IsActive: true}, nil
	}}

	handler := NewBannerHandler(svc, storage)
	app := fiber.New()
	app.Put("/api/v1/admin/banners/:id", handler.Update)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="image"; filename="banner.jpg"`)
	h.Set("Content-Type", "image/jpeg")
	part, err := writer.CreatePart(h)
	if err != nil {
		t.Fatalf("failed to create multipart part: %v", err)
	}
	if _, err := part.Write([]byte("fake-image-content")); err != nil {
		t.Fatalf("failed to write multipart image: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	req := httptest.NewRequest("PUT", "/api/v1/admin/banners/"+bannerID.String(), body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !uploadCalled {
		t.Fatal("expected upload to be called")
	}
	if !updateCalled {
		t.Fatal("expected service update to be called")
	}
}

func TestPublicListCityActive(t *testing.T) {
	validators.InitValidator()
	cityID := uuid.New()

	svc := &mockBannerService{
		listByCityActiveFn: func(_ context.Context, id uuid.UUID, _ string) ([]dto.BannerResponse, error) {
			if id != cityID {
				t.Fatalf("unexpected city id: %s", id)
			}
			return []dto.BannerResponse{{ID: uuid.New().String(), CityID: cityID.String(), IsActive: true}}, nil
		},
	}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Get("/api/v1/cities/:city_id/banners", handler.ListCityActive)

	req := httptest.NewRequest("GET", "/api/v1/cities/"+cityID.String()+"/banners", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Fatal("expected success=true")
	}
}

func TestAdminGetByID_NotFound(t *testing.T) {
	validators.InitValidator()
	bannerID := uuid.New()

	svc := &mockBannerService{getByIDFn: func(_ context.Context, _ uuid.UUID, _ string) (*dto.BannerResponse, error) {
		return nil, apperrors.NewAppError("banner.not_found", "Banner not found", fiber.StatusNotFound, nil)
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Get("/api/v1/admin/banners/:id", handler.GetByID)

	req := httptest.NewRequest("GET", "/api/v1/admin/banners/"+bannerID.String(), nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}
}

func TestCreate_WithTranslationsPayload_UsesAcceptLanguage(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}

	cityID := uuid.New()
	enHeading := "Weekend Offers"
	arHeading := "عروض نهاية الأسبوع"
	arCTA := "تسوق الآن"

	svc := &mockBannerService{createFn: func(_ context.Context, req *dto.CreateBannerRequest, lang string) (*dto.BannerResponse, error) {
		if lang != "ar" {
			t.Fatalf("lang = %q, want ar", lang)
		}
		if len(req.Translations) != 2 {
			t.Fatalf("expected 2 translations, got %d", len(req.Translations))
		}
		return &dto.BannerResponse{ID: uuid.New().String(), CityID: cityID.String(), Heading: &arHeading, CtaActionText: &arCTA, IsActive: true}, nil
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("lang", c.Get("Accept-Language"))
		return c.Next()
	})
	app.Post("/api/v1/admin/banners", handler.Create)

	translationsJSON := `[{"lang":"en","heading":"` + enHeading + `"},{"lang":"ar","heading":"` + arHeading + `","cta_action_text":"` + arCTA + `"}]`
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("city_id", cityID.String())
	_ = writer.WriteField("translations", translationsJSON)
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	req := httptest.NewRequest("POST", "/api/v1/admin/banners", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept-Language", "ar")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}
}

func TestCreate_WithInvalidTranslationsJSON_ReturnsBadRequest(t *testing.T) {
	validators.InitValidator()
	if err := i18n.InitFromFiles("../../i18n/locales"); err != nil {
		t.Fatalf("failed to init translations: %v", err)
	}

	svc := &mockBannerService{createFn: func(_ context.Context, _ *dto.CreateBannerRequest, _ string) (*dto.BannerResponse, error) {
		t.Fatal("service should not be called on invalid translations JSON")
		return nil, nil
	}}

	handler := NewBannerHandler(svc, &mockStorage{})
	app := fiber.New()
	app.Post("/api/v1/admin/banners", handler.Create)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("city_id", uuid.New().String())
	_ = writer.WriteField("translations", "{not-json")
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	req := httptest.NewRequest("POST", "/api/v1/admin/banners", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Error == nil || !strings.Contains(strings.ToLower(result.Error.Message), "invalid") {
		t.Fatalf("expected parse error, got %+v", result.Error)
	}
}
