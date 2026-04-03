package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/update/dto"
	"github.com/robaa12/goorder-backend/internal/modules/update/service"
)

// ─── Mock Service ────────────────────────────────────────────────────────────

type mockUpdateService struct {
	checkUpdateFn  func(ctx context.Context, req *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error)
	upsertConfigFn func(ctx context.Context, appKey string, adminID uuid.UUID, req *dto.UpsertUpdateConfigRequest) (*dto.UpdateConfigResponse, error)
	getConfigFn    func(ctx context.Context, appKey string) (*dto.UpdateConfigResponse, error)
	listConfigFn   func(ctx context.Context) ([]dto.UpdateConfigResponse, error)
}

func (m *mockUpdateService) CheckUpdate(ctx context.Context, req *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
	return m.checkUpdateFn(ctx, req)
}
func (m *mockUpdateService) UpsertConfiguration(ctx context.Context, appKey string, adminID uuid.UUID, req *dto.UpsertUpdateConfigRequest) (*dto.UpdateConfigResponse, error) {
	return m.upsertConfigFn(ctx, appKey, adminID, req)
}
func (m *mockUpdateService) GetConfiguration(ctx context.Context, appKey string) (*dto.UpdateConfigResponse, error) {
	return m.getConfigFn(ctx, appKey)
}
func (m *mockUpdateService) ListConfigurations(ctx context.Context) ([]dto.UpdateConfigResponse, error) {
	return m.listConfigFn(ctx)
}

// Ensure mockUpdateService implements service.UpdateService
var _ service.UpdateService = (*mockUpdateService)(nil)

// ─── Test Helpers ────────────────────────────────────────────────────────────

func setupApp() *fiber.App {
	validators.InitValidator()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			if err == validators.ErrValidationHandled {
				return nil // response already written by validator
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		},
	})
	return app
}

func appWithSvc(svc service.UpdateService) (*fiber.App, *UpdateHandler) {
	app := setupApp()
	handler := NewUpdateHandler(svc)
	return app, handler
}

// ─── CheckUpdate Handler Tests ───────────────────────────────────────────────

func TestCheckUpdate_Success(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return &dto.CheckUpdateResponse{
				UpdateAvailable: true,
				UpdateRequired:  false,
				TargetVersion:   "2.0.0",
				Message:         "New version available",
			}, nil
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "1.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Error("expected success=true")
	}
	if result.Message != "Update status fetched" {
		t.Errorf("message = %q, want %q", result.Message, "Update status fetched")
	}
}

func TestCheckUpdate_InvalidBody(t *testing.T) {
	svc := &mockUpdateService{}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusUnprocessableEntity)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestCheckUpdate_MissingAppKey(t *testing.T) {
	svc := &mockUpdateService{}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"current_version": "1.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusUnprocessableEntity)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestCheckUpdate_AppNotFound(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return nil, apperrors.NotFound("Unknown application key", nil)
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "unknown-app", "current_version": "1.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestCheckUpdate_InvalidSemver(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return nil, apperrors.BadRequest("Invalid semantic version format, expected major.minor.patch", nil)
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "invalid"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestCheckUpdate_NoUpdateNeeded(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return &dto.CheckUpdateResponse{
				UpdateAvailable: false,
				UpdateRequired:  false,
			}, nil
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "2.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Error("expected success=true")
	}
}

func TestCheckUpdate_RequiredUpdate(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return &dto.CheckUpdateResponse{
				UpdateAvailable: true,
				UpdateRequired:  true,
				TargetVersion:   "3.0.0",
				Message:         "Critical security update required",
			}, nil
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "2.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Error("expected success=true")
	}

	dataMap, ok := result.Data.(map[string]interface{})
	if !ok {
		t.Fatal("data is not a map")
	}
	if dataMap["update_required"] != true {
		t.Error("expected update_required=true")
	}
}

func TestCheckUpdate_InvalidJSON(t *testing.T) {
	svc := &mockUpdateService{}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusUnprocessableEntity)
	}
}

func TestCheckUpdate_InternalError(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return nil, apperrors.InternalServerError("Internal failure", nil)
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "1.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusInternalServerError)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestCheckUpdate_ServiceError(t *testing.T) {
	svc := &mockUpdateService{
		checkUpdateFn: func(_ context.Context, _ *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
			return nil, apperrors.NewAppError("SERVICE_ERROR", "Something went wrong", 503, nil)
		},
	}

	app, handler := appWithSvc(svc)
	app.Post("/updates/check", handler.CheckUpdate)

	body := `{"app_key": "customer-app", "current_version": "1.0.0"}`
	req := httptest.NewRequest("POST", "/updates/check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 503 {
		t.Errorf("status = %d, want %d", resp.StatusCode, 503)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

// ─── Auth/Authorization Tests for Admin Endpoints ──────────────────────────

// mockAuthMiddleware creates a Fiber middleware that sets userID and role in locals.
func mockAuthMiddleware(userID uuid.UUID, role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals("userID", userID)
		c.Locals("role", role)
		return c.Next()
	}
}

func setupAdminApp(svc service.UpdateService) *fiber.App {
	validators.InitValidator()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			if err == validators.ErrValidationHandled {
				return nil
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		},
	})
	return app
}

func TestUpsertConfiguration_AdminAccess(t *testing.T) {
	svc := &mockUpdateService{
		upsertConfigFn: func(_ context.Context, _ string, _ uuid.UUID, _ *dto.UpsertUpdateConfigRequest) (*dto.UpdateConfigResponse, error) {
			return &dto.UpdateConfigResponse{
				AppKey:        "customer-app",
				UpdateEnabled: true,
				LatestVersion: "2.0.0",
				UpdateType:    "required",
			}, nil
		},
	}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)
	adminID := uuid.New()

	// Simulate auth + admin RBAC middleware
	app.Put("/admin/updates/:app_key",
		mockAuthMiddleware(adminID, "admin"),
		func(c *fiber.Ctx) error {
			role := c.Locals("role")
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
			}
			return c.Next()
		},
		handler.UpsertConfiguration,
	)

	body := `{"update_enabled": true, "latest_version": "2.0.0", "update_type": "required"}`
	req := httptest.NewRequest("PUT", "/admin/updates/customer-app", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Error("expected success=true for admin")
	}
}

func TestUpsertConfiguration_NonAdminRejected(t *testing.T) {
	svc := &mockUpdateService{}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	// Simulate auth middleware with customer role + admin RBAC check
	app.Put("/admin/updates/:app_key",
		mockAuthMiddleware(uuid.New(), "customer"),
		func(c *fiber.Ctx) error {
			role := c.Locals("role")
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"success": false,
					"error":   fiber.Map{"code": "FORBIDDEN", "message": "Insufficient permissions"},
				})
			}
			return c.Next()
		},
		handler.UpsertConfiguration,
	)

	body := `{"update_enabled": true, "latest_version": "2.0.0", "update_type": "required"}`
	req := httptest.NewRequest("PUT", "/admin/updates/customer-app", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false for non-admin")
	}
}

func TestUpsertConfiguration_UnauthenticatedRejected(t *testing.T) {
	svc := &mockUpdateService{}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	// No auth middleware — admin RBAC check will see no role
	app.Put("/admin/updates/:app_key",
		func(c *fiber.Ctx) error {
			role := c.Locals("role")
			if role == nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error":   fiber.Map{"code": "UNAUTHORIZED", "message": "Token is invalid"},
				})
			}
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"success": false,
					"error":   fiber.Map{"code": "FORBIDDEN", "message": "Insufficient permissions"},
				})
			}
			return c.Next()
		},
		handler.UpsertConfiguration,
	)

	body := `{"update_enabled": true, "latest_version": "2.0.0", "update_type": "required"}`
	req := httptest.NewRequest("PUT", "/admin/updates/customer-app", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}

func TestGetConfiguration_AdminAccess(t *testing.T) {
	svc := &mockUpdateService{
		getConfigFn: func(_ context.Context, appKey string) (*dto.UpdateConfigResponse, error) {
			return &dto.UpdateConfigResponse{
				AppKey:        appKey,
				UpdateEnabled: true,
				LatestVersion: "1.5.0",
				UpdateType:    "required",
			}, nil
		},
	}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	app.Get("/admin/updates/:app_key",
		mockAuthMiddleware(uuid.New(), "admin"),
		func(c *fiber.Ctx) error {
			if c.Locals("role") != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
			}
			return c.Next()
		},
		handler.GetConfiguration,
	)

	req := httptest.NewRequest("GET", "/admin/updates/customer-app", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestGetConfiguration_NotFound(t *testing.T) {
	svc := &mockUpdateService{
		getConfigFn: func(_ context.Context, _ string) (*dto.UpdateConfigResponse, error) {
			return nil, apperrors.NotFound("Unknown application key", nil)
		},
	}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	app.Get("/admin/updates/:app_key",
		mockAuthMiddleware(uuid.New(), "admin"),
		func(c *fiber.Ctx) error {
			if c.Locals("role") != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
			}
			return c.Next()
		},
		handler.GetConfiguration,
	)

	req := httptest.NewRequest("GET", "/admin/updates/unknown-app", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Success {
		t.Error("expected success=false")
	}
}

func TestGetConfiguration_NonAdminRejected(t *testing.T) {
	svc := &mockUpdateService{}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	app.Get("/admin/updates/:app_key",
		mockAuthMiddleware(uuid.New(), "customer"),
		func(c *fiber.Ctx) error {
			role := c.Locals("role")
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"success": false,
					"error":   fiber.Map{"code": "FORBIDDEN", "message": "Insufficient permissions"},
				})
			}
			return c.Next()
		},
		handler.GetConfiguration,
	)

	req := httptest.NewRequest("GET", "/admin/updates/customer-app", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}

func TestListConfigurations_AdminAccess(t *testing.T) {
	svc := &mockUpdateService{
		listConfigFn: func(_ context.Context) ([]dto.UpdateConfigResponse, error) {
			return []dto.UpdateConfigResponse{
				{AppKey: "customer-app", LatestVersion: "1.5.0"},
				{AppKey: "driver-app", LatestVersion: "2.0.0"},
			}, nil
		},
	}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	app.Get("/admin/updates",
		mockAuthMiddleware(uuid.New(), "admin"),
		func(c *fiber.Ctx) error {
			if c.Locals("role") != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
			}
			return c.Next()
		},
		handler.ListConfigurations,
	)

	req := httptest.NewRequest("GET", "/admin/updates", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !result.Success {
		t.Error("expected success=true")
	}

	dataArr, ok := result.Data.([]interface{})
	if !ok {
		t.Fatal("data is not an array")
	}
	if len(dataArr) != 2 {
		t.Errorf("data length = %d, want 2", len(dataArr))
	}
}

func TestListConfigurations_NonAdminRejected(t *testing.T) {
	svc := &mockUpdateService{}

	app := setupAdminApp(svc)
	handler := NewUpdateHandler(svc)

	app.Get("/admin/updates",
		mockAuthMiddleware(uuid.New(), "driver"),
		func(c *fiber.Ctx) error {
			role := c.Locals("role")
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"success": false,
					"error":   fiber.Map{"code": "FORBIDDEN", "message": "Insufficient permissions"},
				})
			}
			return c.Next()
		},
		handler.ListConfigurations,
	)

	req := httptest.NewRequest("GET", "/admin/updates", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}

// ─── GetUserIDFromContext Tests ───────────────────────────────────────────────

func TestGetUserIDFromContext_UUID(t *testing.T) {
	app := setupApp()
	userID := uuid.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		c.Locals("userID", userID)
		id, appErr := getUserIDFromContext(c)
		if appErr != nil {
			return responses.Error(c, appErr)
		}
		return c.JSON(fiber.Map{"id": id.String()})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestGetUserIDFromContext_Missing(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		_, appErr := getUserIDFromContext(c)
		if appErr != nil {
			return responses.Error(c, appErr)
		}
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("status = %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}
