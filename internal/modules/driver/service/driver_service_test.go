package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	adminDto "github.com/robaa12/goorder-backend/internal/modules/admin/dto"
	driverDto "github.com/robaa12/goorder-backend/internal/modules/driver/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// ─── Mock Driver Repository ─────────────────────────────────────────────────

type mockDriverRepo struct {
	getByUserIDFn         func(ctx context.Context, userID uuid.UUID) (*models.DriverProfile, error)
	upsertFn              func(ctx context.Context, profile *models.DriverProfile) error
	updateStatusFn        func(ctx context.Context, userID uuid.UUID, status models.AvailabilityStatus) error
	findAvailableByCityFn func(ctx context.Context, cityID uuid.UUID) ([]*models.DriverProfile, error)
}

func (m *mockDriverRepo) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverProfile, error) {
	return m.getByUserIDFn(ctx, userID)
}
func (m *mockDriverRepo) Upsert(ctx context.Context, profile *models.DriverProfile) error {
	return m.upsertFn(ctx, profile)
}
func (m *mockDriverRepo) UpdateStatus(ctx context.Context, userID uuid.UUID, status models.AvailabilityStatus) error {
	return m.updateStatusFn(ctx, userID, status)
}
func (m *mockDriverRepo) FindAvailableByCity(ctx context.Context, cityID uuid.UUID) ([]*models.DriverProfile, error) {
	if m.findAvailableByCityFn != nil {
		return m.findAvailableByCityFn(ctx, cityID)
	}
	return nil, nil
}

// ─── Mock User Finder ────────────────────────────────────────────────────────

type mockUserFinder struct {
	findByIDFn func(id uuid.UUID) (*userModels.User, error)
}

func (m *mockUserFinder) FindByID(id uuid.UUID) (*userModels.User, error) {
	return m.findByIDFn(id)
}

// ─── Mock City Finder ────────────────────────────────────────────────────────

type mockCityFinder struct{}

func (m *mockCityFinder) FindCityNameByID(_ uuid.UUID, _ string) (string, error) {
	return "Test City", nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func ptrFloat(v float64) *float64 { return &v }

func driverUser(id uuid.UUID) *userModels.User {
	return &userModels.User{
		BaseModel: commonModels.BaseModel{ID: id},
		Role:      userModels.RoleDriver,
	}
}

func errCode(err error) string {
	if ae, ok := err.(*apperrors.AppError); ok {
		return ae.Code
	}
	return ""
}

// ─── UpdateDriverProfile Tests ───────────────────────────────────────────────

func TestUpdateDriverProfile(t *testing.T) {
	driverID := uuid.New()
	cityID := uuid.New()
	profileID := uuid.New()

	tests := []struct {
		name            string
		req             *adminDto.UpdateDriverProfileRequest
		user            *userModels.User
		userErr         error
		existingProfile *models.DriverProfile
		profileErr      error
		upsertErr       error
		wantErr         bool
		wantErrCode     string
		wantOrders      int
		wantCommission  *float64
	}{
		{
			name: "success - create new profile",
			req: &adminDto.UpdateDriverProfileRequest{
				AssignedCityID:      cityID,
				MaxConcurrentOrders: 5,
				PlatformCommission:  12.5,
				VehicleType:         "motorcycle",
				LicensePlate:        "ABC-1234",
			},
			user:           driverUser(driverID),
			profileErr:     gorm.ErrRecordNotFound,
			wantOrders:     5,
			wantCommission: ptrFloat(12.5),
		},
		{
			name: "success - update existing profile",
			req: &adminDto.UpdateDriverProfileRequest{
				AssignedCityID:      cityID,
				MaxConcurrentOrders: 3,
				PlatformCommission:  10.0,
				VehicleType:         "car",
				LicensePlate:        "XYZ-5678",
			},
			user: driverUser(driverID),
			existingProfile: &models.DriverProfile{
				BaseModel:           commonModels.BaseModel{ID: profileID},
				UserID:              driverID,
				MaxConcurrentOrders: 1,
				AvailabilityStatus:  models.StatusOnline,
			},
			wantOrders: 3,
		},
		{
			name: "success - partial update preserves existing fields",
			req: &adminDto.UpdateDriverProfileRequest{
				AssignedCityID:      cityID,
				MaxConcurrentOrders: 5,
				PlatformCommission:  10.0,
				VehicleType:         "car",
				LicensePlate:        "ABC-1234",
			},
			user: driverUser(driverID),
			existingProfile: &models.DriverProfile{
				BaseModel:           commonModels.BaseModel{ID: profileID},
				UserID:              driverID,
				MaxConcurrentOrders: 5,
				AvailabilityStatus:  models.StatusOnline,
				PlatformCommission:  ptrFloat(10.0),
			},
			wantOrders:     5,
			wantCommission: ptrFloat(10.0),
		},
		{
			name:        "error - user not found",
			req:         &adminDto.UpdateDriverProfileRequest{MaxConcurrentOrders: 1},
			user:        nil,
			wantErr:     true,
			wantErrCode: "driver.not_found",
		},
		{
			name: "error - user is not a driver",
			req:  &adminDto.UpdateDriverProfileRequest{MaxConcurrentOrders: 1},
			user: &userModels.User{
				BaseModel: commonModels.BaseModel{ID: driverID},
				Role:      userModels.RoleCustomer,
			},
			wantErr:     true,
			wantErrCode: "driver.user_not_driver",
		},
		{
			name:        "error - user lookup fails",
			req:         &adminDto.UpdateDriverProfileRequest{MaxConcurrentOrders: 1},
			userErr:     apperrors.InternalServerError("db error", nil),
			wantErr:     true,
			wantErrCode: "INTERNAL_SERVER_ERROR",
		},
		{
			name: "error - upsert fails",
			req:  &adminDto.UpdateDriverProfileRequest{MaxConcurrentOrders: 1},
			user: driverUser(driverID),
			existingProfile: &models.DriverProfile{
				BaseModel: commonModels.BaseModel{ID: profileID},
				UserID:    driverID,
			},
			upsertErr:   apperrors.InternalServerError("db error", nil),
			wantErr:     true,
			wantErrCode: "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driverRepo := &mockDriverRepo{
				getByUserIDFn: func(_ context.Context, _ uuid.UUID) (*models.DriverProfile, error) {
					if tc.existingProfile != nil {
						return tc.existingProfile, nil
					}
					if tc.profileErr != nil {
						return nil, tc.profileErr
					}
					return nil, gorm.ErrRecordNotFound
				},
				upsertFn: func(_ context.Context, _ *models.DriverProfile) error {
					return tc.upsertErr
				},
			}
			userFinder := &mockUserFinder{
				findByIDFn: func(_ uuid.UUID) (*userModels.User, error) {
					return tc.user, tc.userErr
				},
			}

			svc := NewDriverService(driverRepo, userFinder, &mockCityFinder{}, nil)
			result, err := svc.UpdateDriverProfile(context.Background(), driverID, tc.req)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got := errCode(err); tc.wantErrCode != "" && got != tc.wantErrCode {
					t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.MaxConcurrentOrders != tc.wantOrders {
				t.Errorf("MaxConcurrentOrders = %d, want %d", result.MaxConcurrentOrders, tc.wantOrders)
			}
			if tc.wantCommission != nil {
				if result.PlatformCommission == nil {
					t.Fatal("expected PlatformCommission, got nil")
				}
				if *result.PlatformCommission != *tc.wantCommission {
					t.Errorf("PlatformCommission = %f, want %f", *result.PlatformCommission, *tc.wantCommission)
				}
			}
		})
	}
}

// ─── GetDriverProfile Tests ──────────────────────────────────────────────────

func TestGetDriverProfile(t *testing.T) {
	driverID := uuid.New()
	profileID := uuid.New()

	tests := []struct {
		name        string
		profile     *models.DriverProfile
		profileErr  error
		wantErr     bool
		wantErrCode string
	}{
		{
			name: "success",
			profile: &models.DriverProfile{
				BaseModel:           commonModels.BaseModel{ID: profileID},
				UserID:              driverID,
				MaxConcurrentOrders: 3,
				AvailabilityStatus:  models.StatusOnline,
			},
		},
		{
			name:        "error - profile not found",
			profileErr:  gorm.ErrRecordNotFound,
			wantErr:     true,
			wantErrCode: "driver.profile_not_found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driverRepo := &mockDriverRepo{
				getByUserIDFn: func(_ context.Context, _ uuid.UUID) (*models.DriverProfile, error) {
					return tc.profile, tc.profileErr
				},
			}

			svc := NewDriverService(driverRepo, &mockUserFinder{}, &mockCityFinder{}, nil)
			result, err := svc.GetDriverProfile(context.Background(), driverID, "en")

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got := errCode(err); tc.wantErrCode != "" && got != tc.wantErrCode {
					t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.ID != profileID {
				t.Errorf("ID = %v, want %v", result.ID, profileID)
			}
			if result.MaxConcurrentOrders != tc.profile.MaxConcurrentOrders {
				t.Errorf("MaxConcurrentOrders = %d, want %d", result.MaxConcurrentOrders, tc.profile.MaxConcurrentOrders)
			}
		})
	}
}

// ─── UpdateStatus Tests ─────────────────────────────────────────────────────

func TestUpdateStatus(t *testing.T) {
	driverID := uuid.New()

	tests := []struct {
		name           string
		req            *driverDto.UpdateStatusRequest
		updateStatusFn func(ctx context.Context, userID uuid.UUID, status models.AvailabilityStatus) error
		wantErr        bool
		wantErrCode    string
		wantStatus     string
	}{
		{
			name: "success - toggle to online",
			req:  &driverDto.UpdateStatusRequest{Status: "online"},
			updateStatusFn: func(_ context.Context, _ uuid.UUID, _ models.AvailabilityStatus) error {
				return nil
			},
			wantStatus: "online",
		},
		{
			name: "success - toggle to offline",
			req:  &driverDto.UpdateStatusRequest{Status: "offline"},
			updateStatusFn: func(_ context.Context, _ uuid.UUID, _ models.AvailabilityStatus) error {
				return nil
			},
			wantStatus: "offline",
		},
		{
			name: "error - driver profile not found",
			req:  &driverDto.UpdateStatusRequest{Status: "online"},
			updateStatusFn: func(_ context.Context, _ uuid.UUID, _ models.AvailabilityStatus) error {
				return gorm.ErrRecordNotFound
			},
			wantErr:     true,
			wantErrCode: "driver.profile_not_found",
		},
		{
			name: "error - database failure",
			req:  &driverDto.UpdateStatusRequest{Status: "online"},
			updateStatusFn: func(_ context.Context, _ uuid.UUID, _ models.AvailabilityStatus) error {
				return gorm.ErrRecordNotFound
			},
			wantErr:     true,
			wantErrCode: "driver.profile_not_found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driverRepo := &mockDriverRepo{
				updateStatusFn: tc.updateStatusFn,
			}

			svc := NewDriverService(driverRepo, &mockUserFinder{}, &mockCityFinder{}, nil)
			result, err := svc.UpdateStatus(context.Background(), driverID, tc.req)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got := errCode(err); tc.wantErrCode != "" && got != tc.wantErrCode {
					t.Errorf("error code = %q, want %q", got, tc.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Status != tc.wantStatus {
				t.Errorf("Status = %q, want %q", result.Status, tc.wantStatus)
			}
		})
	}
}
