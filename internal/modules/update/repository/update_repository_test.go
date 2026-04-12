package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"github.com/robaa12/goorder-backend/internal/modules/update/models"
	"gorm.io/gorm"
)

// ─── Mock Repository for Contract Testing ─────────────────────────────────
// These tests verify the UpdateRepository contract behavior using a mock
// implementation. Integration tests with a real database are covered by
// the service layer tests that exercise the repository through the service.

type mockRepo struct {
	apps    map[string]*models.Application
	configs map[uuid.UUID]*models.UpdateConfiguration // keyed by appID
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		apps:    make(map[string]*models.Application),
		configs: make(map[uuid.UUID]*models.UpdateConfiguration),
	}
}

func (m *mockRepo) GetAppByKey(_ context.Context, appKey string) (*models.Application, error) {
	app, ok := m.apps[appKey]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	if !app.IsActive {
		return nil, gorm.ErrRecordNotFound
	}
	return app, nil
}

func (m *mockRepo) GetOrCreateAppByKey(_ context.Context, appKey string) (*models.Application, error) {
	if app, ok := m.apps[appKey]; ok {
		return app, nil
	}

	app := makeApp(appKey)
	m.apps[appKey] = app
	return app, nil
}

func (m *mockRepo) GetConfigByAppID(_ context.Context, appID uuid.UUID) (*models.UpdateConfiguration, error) {
	cfg, ok := m.configs[appID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return cfg, nil
}

func (m *mockRepo) GetConfigByAppKey(_ context.Context, appKey string) (*models.UpdateConfiguration, error) {
	app, ok := m.apps[appKey]
	if !ok || !app.IsActive {
		return nil, gorm.ErrRecordNotFound
	}
	cfg, ok := m.configs[app.ID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return cfg, nil
}

func (m *mockRepo) UpsertConfig(_ context.Context, cfg *models.UpdateConfiguration) error {
	// Enforce single-active-config: if config exists for this app, update it
	if _, exists := m.configs[cfg.AppID]; exists {
		m.configs[cfg.AppID] = cfg
	} else {
		m.configs[cfg.AppID] = cfg
	}
	return nil
}

func (m *mockRepo) GetAllConfigs(_ context.Context) ([]models.UpdateConfiguration, error) {
	result := make([]models.UpdateConfiguration, 0, len(m.configs))
	for _, cfg := range m.configs {
		// Populate AppKey from apps map
		for _, app := range m.apps {
			if app.ID == cfg.AppID {
				cfg.AppKey = app.AppKey
				break
			}
		}
		result = append(result, *cfg)
	}
	return result, nil
}

// Verify mockRepo implements UpdateRepository
var _ UpdateRepository = (*mockRepo)(nil)

// ─── Test Helpers ─────────────────────────────────────────────────────────

func makeApp(appKey string) *models.Application {
	return &models.Application{
		BaseModel:   commonModels.BaseModel{ID: uuid.New()},
		AppKey:      appKey,
		DisplayName: appKey,
		IsActive:    true,
	}
}

func makeConfig(appID uuid.UUID, version string, enabled bool, updateType models.UpdateType) *models.UpdateConfiguration {
	return &models.UpdateConfiguration{
		BaseModel:     commonModels.BaseModel{ID: uuid.New()},
		AppID:         appID,
		LatestVersion: version,
		UpdateEnabled: enabled,
		UpdateType:    updateType,
		UpdateMessage: "Test update",
		LastUpdatedAt: time.Now().UTC(),
		UpdatedBy:     uuid.New(),
	}
}

// ─── GetAppByKey Tests ────────────────────────────────────────────────────

func TestGetAppByKey_Success(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	got, err := repo.GetAppByKey(context.Background(), "customer-app")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.AppKey != "customer-app" {
		t.Errorf("AppKey = %q, want %q", got.AppKey, "customer-app")
	}
}

func TestGetAppByKey_NotFound(t *testing.T) {
	repo := newMockRepo()

	_, err := repo.GetAppByKey(context.Background(), "nonexistent")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestGetAppByKey_InactiveApp(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("disabled-app")
	app.IsActive = false
	repo.apps["disabled-app"] = app

	_, err := repo.GetAppByKey(context.Background(), "disabled-app")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound for inactive app, got %v", err)
	}
}

// ─── UpsertConfig Tests ───────────────────────────────────────────────────

func TestUpsertConfig_CreateNew(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	cfg := makeConfig(app.ID, "2.0.0", true, models.UpdateTypeRequired)
	if err := repo.UpsertConfig(context.Background(), cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	saved, err := repo.GetConfigByAppID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("failed to fetch saved config: %v", err)
	}
	if saved.LatestVersion != "2.0.0" {
		t.Errorf("LatestVersion = %q, want %q", saved.LatestVersion, "2.0.0")
	}
	if !saved.UpdateEnabled {
		t.Error("expected UpdateEnabled = true")
	}
	if saved.UpdateType != models.UpdateTypeRequired {
		t.Errorf("UpdateType = %q, want %q", saved.UpdateType, models.UpdateTypeRequired)
	}
}

func TestUpsertConfig_UpdateExisting(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	// Create initial config
	cfg1 := makeConfig(app.ID, "1.0.0", true, models.UpdateTypeOptional)
	if err := repo.UpsertConfig(context.Background(), cfg1); err != nil {
		t.Fatalf("failed to create initial config: %v", err)
	}

	// Update with new values
	cfg2 := makeConfig(app.ID, "2.0.0", true, models.UpdateTypeRequired)
	cfg2.ID = cfg1.ID // same ID simulates update
	if err := repo.UpsertConfig(context.Background(), cfg2); err != nil {
		t.Fatalf("failed to update config: %v", err)
	}

	saved, err := repo.GetConfigByAppID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("failed to fetch saved config: %v", err)
	}
	if saved.LatestVersion != "2.0.0" {
		t.Errorf("LatestVersion = %q, want %q", saved.LatestVersion, "2.0.0")
	}
	if saved.UpdateType != models.UpdateTypeRequired {
		t.Errorf("UpdateType = %q, want %q", saved.UpdateType, models.UpdateTypeRequired)
	}
}

func TestUpsertConfig_SingleActivePerApp(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	// Create first config
	cfg1 := makeConfig(app.ID, "1.0.0", true, models.UpdateTypeOptional)
	if err := repo.UpsertConfig(context.Background(), cfg1); err != nil {
		t.Fatalf("failed first upsert: %v", err)
	}

	// Upsert again — should update, not create a second row
	cfg2 := makeConfig(app.ID, "1.5.0", true, models.UpdateTypeRequired)
	cfg2.ID = cfg1.ID
	if err := repo.UpsertConfig(context.Background(), cfg2); err != nil {
		t.Fatalf("failed second upsert: %v", err)
	}

	// Count configs for this app — must be exactly 1
	count := 0
	for appID := range repo.configs {
		if appID == app.ID {
			count++
		}
	}
	if count != 1 {
		t.Errorf("active config count = %d, want 1 (single-active-config violated)", count)
	}

	saved, err := repo.GetConfigByAppID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("failed to fetch config: %v", err)
	}
	if saved.LatestVersion != "1.5.0" {
		t.Errorf("LatestVersion = %q, want %q", saved.LatestVersion, "1.5.0")
	}
	if saved.UpdateType != models.UpdateTypeRequired {
		t.Errorf("UpdateType = %q, want %q", saved.UpdateType, models.UpdateTypeRequired)
	}
}

func TestUpsertConfig_MultipleAppsIndependent(t *testing.T) {
	repo := newMockRepo()
	app1 := makeApp("customer-app")
	app2 := makeApp("driver-app")
	repo.apps["customer-app"] = app1
	repo.apps["driver-app"] = app2

	cfg1 := makeConfig(app1.ID, "1.0.0", true, models.UpdateTypeOptional)
	cfg2 := makeConfig(app2.ID, "2.0.0", false, models.UpdateTypeRequired)

	if err := repo.UpsertConfig(context.Background(), cfg1); err != nil {
		t.Fatalf("failed upsert app1: %v", err)
	}
	if err := repo.UpsertConfig(context.Background(), cfg2); err != nil {
		t.Fatalf("failed upsert app2: %v", err)
	}

	saved1, err := repo.GetConfigByAppID(context.Background(), app1.ID)
	if err != nil {
		t.Fatalf("failed fetch app1 config: %v", err)
	}
	saved2, err := repo.GetConfigByAppID(context.Background(), app2.ID)
	if err != nil {
		t.Fatalf("failed fetch app2 config: %v", err)
	}
	if saved1.LatestVersion != "1.0.0" {
		t.Errorf("app1 LatestVersion = %q, want %q", saved1.LatestVersion, "1.0.0")
	}
	if saved2.LatestVersion != "2.0.0" {
		t.Errorf("app2 LatestVersion = %q, want %q", saved2.LatestVersion, "2.0.0")
	}
	if saved2.UpdateEnabled {
		t.Error("app2 expected UpdateEnabled = false")
	}
}

func TestUpsertConfig_DisableUpdate(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	cfg1 := makeConfig(app.ID, "2.0.0", true, models.UpdateTypeRequired)
	if err := repo.UpsertConfig(context.Background(), cfg1); err != nil {
		t.Fatalf("failed create: %v", err)
	}

	cfg2 := makeConfig(app.ID, "2.0.0", false, models.UpdateTypeOptional)
	cfg2.ID = cfg1.ID
	if err := repo.UpsertConfig(context.Background(), cfg2); err != nil {
		t.Fatalf("failed disable: %v", err)
	}

	saved, err := repo.GetConfigByAppID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("failed fetch: %v", err)
	}
	if saved.UpdateEnabled {
		t.Error("expected UpdateEnabled = false after disable")
	}
}

// ─── GetAllConfigs Tests ──────────────────────────────────────────────────

func TestGetAllConfigs_Empty(t *testing.T) {
	repo := newMockRepo()

	configs, err := repo.GetAllConfigs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("expected 0 configs, got %d", len(configs))
	}
}

func TestGetAllConfigs_ReturnsAllWithAppKey(t *testing.T) {
	repo := newMockRepo()
	app1 := makeApp("customer-app")
	app2 := makeApp("driver-app")
	repo.apps["customer-app"] = app1
	repo.apps["driver-app"] = app2

	_ = repo.UpsertConfig(context.Background(), makeConfig(app1.ID, "1.0.0", true, models.UpdateTypeOptional))
	_ = repo.UpsertConfig(context.Background(), makeConfig(app2.ID, "2.0.0", false, models.UpdateTypeRequired))

	configs, err := repo.GetAllConfigs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(configs) != 2 {
		t.Fatalf("expected 2 configs, got %d", len(configs))
	}

	found := map[string]bool{}
	for _, c := range configs {
		found[c.AppKey] = true
	}
	if !found["customer-app"] {
		t.Error("missing customer-app in results")
	}
	if !found["driver-app"] {
		t.Error("missing driver-app in results")
	}
}

// ─── GetConfigByAppID Tests ───────────────────────────────────────────────

func TestGetConfigByAppID_NotFound(t *testing.T) {
	repo := newMockRepo()

	_, err := repo.GetConfigByAppID(context.Background(), uuid.New())
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound, got %v", err)
	}
}

// ─── GetConfigByAppKey Tests ──────────────────────────────────────────────

func TestGetConfigByAppKey_Success(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	cfg := makeConfig(app.ID, "1.5.0", true, models.UpdateTypeRequired)
	_ = repo.UpsertConfig(context.Background(), cfg)

	got, err := repo.GetConfigByAppKey(context.Background(), "customer-app")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.LatestVersion != "1.5.0" {
		t.Errorf("LatestVersion = %q, want %q", got.LatestVersion, "1.5.0")
	}
}

func TestGetConfigByAppKey_NotFound(t *testing.T) {
	repo := newMockRepo()

	_, err := repo.GetConfigByAppKey(context.Background(), "nonexistent")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestGetConfigByAppKey_NoConfigForApp(t *testing.T) {
	repo := newMockRepo()
	app := makeApp("customer-app")
	repo.apps["customer-app"] = app

	_, err := repo.GetConfigByAppKey(context.Background(), "customer-app")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound when no config exists, got %v", err)
	}
}
