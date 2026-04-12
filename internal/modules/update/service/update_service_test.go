package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/update/dto"
	"github.com/robaa12/goorder-backend/internal/modules/update/models"
	"gorm.io/gorm"
)

// ─── Mock Repository ─────────────────────────────────────────────────────────

type mockUpdateRepo struct {
	getAppByKeyFn         func(ctx context.Context, appKey string) (*models.Application, error)
	getOrCreateAppByKeyFn func(ctx context.Context, appKey string) (*models.Application, error)
	getConfigByAppIDFn    func(ctx context.Context, appID uuid.UUID) (*models.UpdateConfiguration, error)
	getConfigByAppKeyFn   func(ctx context.Context, appKey string) (*models.UpdateConfiguration, error)
	upsertConfigFn        func(ctx context.Context, cfg *models.UpdateConfiguration) error
	getAllConfigsFn       func(ctx context.Context) ([]models.UpdateConfiguration, error)
	getAppByIDFn          func(ctx context.Context, id uuid.UUID) (*models.Application, error)
}

func (m *mockUpdateRepo) GetAppByKey(ctx context.Context, appKey string) (*models.Application, error) {
	return m.getAppByKeyFn(ctx, appKey)
}
func (m *mockUpdateRepo) GetOrCreateAppByKey(ctx context.Context, appKey string) (*models.Application, error) {
	return m.getOrCreateAppByKeyFn(ctx, appKey)
}
func (m *mockUpdateRepo) GetConfigByAppID(ctx context.Context, appID uuid.UUID) (*models.UpdateConfiguration, error) {
	return m.getConfigByAppIDFn(ctx, appID)
}
func (m *mockUpdateRepo) GetConfigByAppKey(ctx context.Context, appKey string) (*models.UpdateConfiguration, error) {
	return m.getConfigByAppKeyFn(ctx, appKey)
}
func (m *mockUpdateRepo) UpsertConfig(ctx context.Context, cfg *models.UpdateConfiguration) error {
	return m.upsertConfigFn(ctx, cfg)
}
func (m *mockUpdateRepo) GetAllConfigs(ctx context.Context) ([]models.UpdateConfiguration, error) {
	return m.getAllConfigsFn(ctx)
}
func (m *mockUpdateRepo) GetAppByID(ctx context.Context, id uuid.UUID) (*models.Application, error) {
	return m.getAppByIDFn(ctx, id)
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func errCode(err error) string {
	if ae, ok := err.(*apperrors.AppError); ok {
		return ae.Code
	}
	return ""
}

func appWithID(appKey string, id uuid.UUID) *models.Application {
	return &models.Application{
		AppKey:      appKey,
		DisplayName: appKey,
		IsActive:    true,
	}
}

func boolPtr(v bool) *bool {
	return &v
}

func enabledConfig(appID uuid.UUID, version string, updateType models.UpdateType) *models.UpdateConfiguration {
	return &models.UpdateConfiguration{
		AppID:         appID,
		LatestVersion: version,
		UpdateEnabled: true,
		UpdateType:    updateType,
		UpdateMessage: "New version available",
		LastUpdatedAt: time.Now().UTC(),
		UpdatedBy:     uuid.New(),
	}
}

// ─── IsValidSemver Tests ─────────────────────────────────────────────────────

func TestIsValidSemver(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid basic", "1.0.0", true},
		{"valid large numbers", "10.20.30", true},
		{"valid zeros", "0.0.0", true},
		{"valid single digits", "1.2.3", true},
		{"missing patch", "1.0", false},
		{"missing minor and patch", "1", false},
		{"empty string", "", false},
		{"extra segment", "1.0.0.0", false},
		{"leading zeros", "01.0.0", false},
		{"leading zeros minor", "1.01.0", false},
		{"leading zeros patch", "1.0.01", false},
		{"non-numeric major", "a.0.0", false},
		{"non-numeric minor", "1.b.0", false},
		{"non-numeric patch", "1.0.c", false},
		{"negative number", "-1.0.0", false},
		{"version with v prefix", "v1.0.0", false},
		{"version with hyphen", "1.0.0-beta", false},
		{"version with plus", "1.0.0+build", false},
		{"only dots", "..", false},
		{"partially empty", "1..0", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsValidSemver(tc.input)
			if got != tc.want {
				t.Errorf("IsValidSemver(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// ─── CompareSemver Tests ─────────────────────────────────────────────────────

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		name    string
		a       string
		b       string
		want    int
		wantErr bool
	}{
		{"equal versions", "1.0.0", "1.0.0", 0, false},
		{"a major greater", "2.0.0", "1.0.0", 1, false},
		{"b major greater", "1.0.0", "2.0.0", -1, false},
		{"a minor greater", "1.2.0", "1.1.0", 1, false},
		{"b minor greater", "1.1.0", "1.2.0", -1, false},
		{"a patch greater", "1.0.2", "1.0.1", 1, false},
		{"b patch greater", "1.0.1", "1.0.2", -1, false},
		{"major dominates minor", "2.0.0", "1.9.9", 1, false},
		{"major dominates patch", "2.0.0", "1.0.99", 1, false},
		{"minor dominates patch", "1.2.0", "1.1.99", 1, false},
		{"large numbers", "10.20.30", "10.20.29", 1, false},
		{"invalid a", "1.0", "1.0.0", 0, true},
		{"invalid b", "1.0.0", "abc", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CompareSemver(tc.a, tc.b)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// ─── CheckUpdate Tests ───────────────────────────────────────────────────────

func TestCheckUpdate(t *testing.T) {
	appID := uuid.New()

	tests := []struct {
		name              string
		req               *dto.CheckUpdateRequest
		app               *models.Application
		appErr            error
		cfg               *models.UpdateConfiguration
		cfgErr            error
		wantErr           bool
		wantErrCode       string
		wantUpdateAvail   bool
		wantUpdateReq     bool
		wantTargetVersion string
		wantMessage       string
	}{
		{
			name: "required update when latest is newer",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.0.0",
			},
			app:               appWithID("customer-app", appID),
			cfg:               enabledConfig(appID, "2.0.0", models.UpdateTypeRequired),
			wantUpdateAvail:   true,
			wantUpdateReq:     true,
			wantTargetVersion: "2.0.0",
			wantMessage:       "New version available",
		},
		{
			name: "optional update when latest is newer",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.4.2",
			},
			app:               appWithID("customer-app", appID),
			cfg:               enabledConfig(appID, "1.5.0", models.UpdateTypeOptional),
			wantUpdateAvail:   true,
			wantUpdateReq:     false,
			wantTargetVersion: "1.5.0",
			wantMessage:       "New version available",
		},
		{
			name: "no update when current equals latest",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.5.0",
			},
			app:             appWithID("customer-app", appID),
			cfg:             enabledConfig(appID, "1.5.0", models.UpdateTypeOptional),
			wantUpdateAvail: false,
			wantUpdateReq:   false,
		},
		{
			name: "no update when current is newer than latest",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "2.0.0",
			},
			app:             appWithID("customer-app", appID),
			cfg:             enabledConfig(appID, "1.0.0", models.UpdateTypeRequired),
			wantUpdateAvail: false,
			wantUpdateReq:   false,
		},
		{
			name: "no update when config is disabled",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.0.0",
			},
			app: appWithID("customer-app", appID),
			cfg: &models.UpdateConfiguration{
				AppID:         appID,
				LatestVersion: "2.0.0",
				UpdateEnabled: false,
				UpdateType:    models.UpdateTypeOptional,
			},
			wantUpdateAvail: false,
			wantUpdateReq:   false,
		},
		{
			name: "no update when config not found",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.0.0",
			},
			app:             appWithID("customer-app", appID),
			cfgErr:          gorm.ErrRecordNotFound,
			wantUpdateAvail: false,
			wantUpdateReq:   false,
		},
		{
			name: "error when app not found",
			req: &dto.CheckUpdateRequest{
				AppKey:         "unknown-app",
				CurrentVersion: "1.0.0",
			},
			appErr:      gorm.ErrRecordNotFound,
			wantErr:     true,
			wantErrCode: "NOT_FOUND",
		},
		{
			name: "error when current version is invalid semver",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "invalid",
			},
			wantErr:     true,
			wantErrCode: "BAD_REQUEST",
		},
		{
			name: "error when current version has only two segments",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.0",
			},
			wantErr:     true,
			wantErrCode: "BAD_REQUEST",
		},
		{
			name: "error when current version has leading zeros",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "01.0.0",
			},
			wantErr:     true,
			wantErrCode: "BAD_REQUEST",
		},
		{
			name: "patch-only update detection",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.4.2",
			},
			app:               appWithID("customer-app", appID),
			cfg:               enabledConfig(appID, "1.4.3", models.UpdateTypeOptional),
			wantUpdateAvail:   true,
			wantUpdateReq:     false,
			wantTargetVersion: "1.4.3",
		},
		{
			name: "minor update detection",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.4.9",
			},
			app:               appWithID("customer-app", appID),
			cfg:               enabledConfig(appID, "1.5.0", models.UpdateTypeOptional),
			wantUpdateAvail:   true,
			wantUpdateReq:     false,
			wantTargetVersion: "1.5.0",
		},
		{
			name: "major update detection",
			req: &dto.CheckUpdateRequest{
				AppKey:         "customer-app",
				CurrentVersion: "1.9.9",
			},
			app:               appWithID("customer-app", appID),
			cfg:               enabledConfig(appID, "2.0.0", models.UpdateTypeRequired),
			wantUpdateAvail:   true,
			wantUpdateReq:     true,
			wantTargetVersion: "2.0.0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockUpdateRepo{
				getAppByKeyFn: func(_ context.Context, _ string) (*models.Application, error) {
					if tc.appErr != nil {
						return nil, tc.appErr
					}
					return tc.app, nil
				},
				getConfigByAppIDFn: func(_ context.Context, _ uuid.UUID) (*models.UpdateConfiguration, error) {
					if tc.cfgErr != nil {
						return nil, tc.cfgErr
					}
					return tc.cfg, nil
				},
			}

			svc := NewUpdateService(repo)
			result, err := svc.CheckUpdate(context.Background(), tc.req)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.wantErrCode != "" {
					if got := errCode(err); got != tc.wantErrCode {
						t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.UpdateAvailable != tc.wantUpdateAvail {
				t.Errorf("UpdateAvailable = %v, want %v", result.UpdateAvailable, tc.wantUpdateAvail)
			}
			if result.UpdateRequired != tc.wantUpdateReq {
				t.Errorf("UpdateRequired = %v, want %v", result.UpdateRequired, tc.wantUpdateReq)
			}
			if tc.wantTargetVersion != "" && result.TargetVersion != tc.wantTargetVersion {
				t.Errorf("TargetVersion = %q, want %q", result.TargetVersion, tc.wantTargetVersion)
			}
			if tc.wantMessage != "" && result.Message != tc.wantMessage {
				t.Errorf("Message = %q, want %q", result.Message, tc.wantMessage)
			}
		})
	}
}

// ─── ParseSemver Tests ───────────────────────────────────────────────────────

func TestParseSemver(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantMajor int
		wantMinor int
		wantPatch int
		wantErr   bool
	}{
		{"valid version", "1.2.3", 1, 2, 3, false},
		{"valid zeros", "0.0.0", 0, 0, 0, false},
		{"valid large", "100.200.300", 100, 200, 300, false},
		{"invalid two segments", "1.2", 0, 0, 0, true},
		{"invalid one segment", "1", 0, 0, 0, true},
		{"invalid non-numeric", "a.b.c", 0, 0, 0, true},
		{"invalid partially non-numeric", "1.2.c", 0, 0, 0, true},
		{"invalid empty", "", 0, 0, 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			major, minor, patch, err := ParseSemver(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if major != tc.wantMajor || minor != tc.wantMinor || patch != tc.wantPatch {
				t.Errorf("ParseSemver(%q) = (%d, %d, %d), want (%d, %d, %d)",
					tc.input, major, minor, patch, tc.wantMajor, tc.wantMinor, tc.wantPatch)
			}
		})
	}
}

// ─── UpsertConfiguration Tests ───────────────────────────────────────────────

func TestUpsertConfiguration(t *testing.T) {
	appID := uuid.New()
	adminID := uuid.New()

	tests := []struct {
		name        string
		appKey      string
		req         *dto.UpsertUpdateConfigRequest
		app         *models.Application
		appErr      error
		upsertErr   error
		wantErr     bool
		wantErrCode string
	}{
		{
			name:   "success creating new config",
			appKey: "customer-app",
			req: &dto.UpsertUpdateConfigRequest{
				UpdateEnabled: boolPtr(true),
				LatestVersion: "2.0.0",
				UpdateType:    "required",
				UpdateMessage: "Critical update",
			},
			app: appWithID("customer-app", appID),
		},
		{
			name:   "success creating config for new app key",
			appKey: "new-app-key",
			req: &dto.UpsertUpdateConfigRequest{
				UpdateEnabled: boolPtr(true),
				LatestVersion: "2.0.0",
				UpdateType:    "required",
			},
			app: appWithID("new-app-key", appID),
		},
		{
			name:   "error when invalid semver",
			appKey: "customer-app",
			req: &dto.UpsertUpdateConfigRequest{
				UpdateEnabled: boolPtr(true),
				LatestVersion: "invalid",
				UpdateType:    "required",
			},
			wantErr:     true,
			wantErrCode: "BAD_REQUEST",
		},
		{
			name:   "error when invalid update type",
			appKey: "customer-app",
			req: &dto.UpsertUpdateConfigRequest{
				UpdateEnabled: boolPtr(true),
				LatestVersion: "2.0.0",
				UpdateType:    "invalid",
			},
			app:         appWithID("customer-app", appID),
			wantErr:     true,
			wantErrCode: "BAD_REQUEST",
		},
		{
			name:   "error when upsert fails",
			appKey: "customer-app",
			req: &dto.UpsertUpdateConfigRequest{
				UpdateEnabled: boolPtr(true),
				LatestVersion: "2.0.0",
				UpdateType:    "optional",
			},
			app:         appWithID("customer-app", appID),
			upsertErr:   errors.New("database error"),
			wantErr:     true,
			wantErrCode: "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockUpdateRepo{
				getOrCreateAppByKeyFn: func(_ context.Context, _ string) (*models.Application, error) {
					if tc.appErr != nil {
						return nil, tc.appErr
					}
					return tc.app, nil
				},
				upsertConfigFn: func(_ context.Context, _ *models.UpdateConfiguration) error {
					return tc.upsertErr
				},
				getConfigByAppIDFn: func(_ context.Context, _ uuid.UUID) (*models.UpdateConfiguration, error) {
					return &models.UpdateConfiguration{
						AppID:         appID,
						LatestVersion: tc.req.LatestVersion,
						UpdateEnabled: *tc.req.UpdateEnabled,
						UpdateType:    models.UpdateType(tc.req.UpdateType),
						UpdateMessage: tc.req.UpdateMessage,
						LastUpdatedAt: time.Now().UTC(),
						UpdatedBy:     adminID,
					}, nil
				},
			}

			svc := NewUpdateService(repo)
			result, err := svc.UpsertConfiguration(context.Background(), tc.appKey, adminID, tc.req)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.wantErrCode != "" {
					if got := errCode(err); got != tc.wantErrCode {
						t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("expected non-nil result")
			}
			if result.LatestVersion != tc.req.LatestVersion {
				t.Errorf("LatestVersion = %q, want %q", result.LatestVersion, tc.req.LatestVersion)
			}
		})
	}
}

// ─── GetConfiguration Tests ───────────────────────────────────────────────────

func TestGetConfiguration(t *testing.T) {
	appID := uuid.New()

	tests := []struct {
		name        string
		appKey      string
		app         *models.Application
		appErr      error
		cfg         *models.UpdateConfiguration
		cfgErr      error
		wantErr     bool
		wantErrCode string
	}{
		{
			name:   "success",
			appKey: "customer-app",
			app:    appWithID("customer-app", appID),
			cfg:    enabledConfig(appID, "2.0.0", models.UpdateTypeRequired),
		},
		{
			name:        "error when app not found",
			appKey:      "unknown-app",
			appErr:      gorm.ErrRecordNotFound,
			wantErr:     true,
			wantErrCode: "NOT_FOUND",
		},
		{
			name:        "error when config not found",
			appKey:      "customer-app",
			app:         appWithID("customer-app", appID),
			cfgErr:      gorm.ErrRecordNotFound,
			wantErr:     true,
			wantErrCode: "NOT_FOUND",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockUpdateRepo{
				getAppByKeyFn: func(_ context.Context, _ string) (*models.Application, error) {
					if tc.appErr != nil {
						return nil, tc.appErr
					}
					return tc.app, nil
				},
				getConfigByAppIDFn: func(_ context.Context, _ uuid.UUID) (*models.UpdateConfiguration, error) {
					if tc.cfgErr != nil {
						return nil, tc.cfgErr
					}
					return tc.cfg, nil
				},
			}

			svc := NewUpdateService(repo)
			result, err := svc.GetConfiguration(context.Background(), tc.appKey)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.wantErrCode != "" {
					if got := errCode(err); got != tc.wantErrCode {
						t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("expected non-nil result")
			}
			if result.AppKey != tc.appKey {
				t.Errorf("AppKey = %q, want %q", result.AppKey, tc.appKey)
			}
		})
	}
}

// ─── ListConfigurations Tests ────────────────────────────────────────────────

func TestListConfigurations(t *testing.T) {
	appID := uuid.New()

	tests := []struct {
		name        string
		configs     []models.UpdateConfiguration
		repoErr     error
		wantLen     int
		wantErr     bool
		wantErrCode string
	}{
		{
			name: "returns all configs",
			configs: []models.UpdateConfiguration{
				{
					AppID:         appID,
					AppKey:        "customer-app",
					LatestVersion: "2.0.0",
					UpdateEnabled: true,
					UpdateType:    models.UpdateTypeRequired,
				},
			},
			wantLen: 1,
		},
		{
			name:    "returns empty list",
			configs: []models.UpdateConfiguration{},
			wantLen: 0,
		},
		{
			name:        "error from repo",
			repoErr:     errors.New("database error"),
			wantErr:     true,
			wantErrCode: "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockUpdateRepo{
				getAllConfigsFn: func(_ context.Context) ([]models.UpdateConfiguration, error) {
					return tc.configs, tc.repoErr
				},
			}

			svc := NewUpdateService(repo)
			result, err := svc.ListConfigurations(context.Background())

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.wantErrCode != "" {
					if got := errCode(err); got != tc.wantErrCode {
						t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result) != tc.wantLen {
				t.Errorf("len(result) = %d, want %d", len(result), tc.wantLen)
			}
		})
	}
}
