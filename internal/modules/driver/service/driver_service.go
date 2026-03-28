package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	adminDto "github.com/robaa12/goorder-backend/internal/modules/admin/dto"
	driverDto "github.com/robaa12/goorder-backend/internal/modules/driver/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/models"
	"github.com/robaa12/goorder-backend/internal/modules/driver/repository"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// UserFinder abstracts the user lookup required by DriverService.
type UserFinder interface {
	FindByID(id uuid.UUID) (*userModels.User, error)
}

// CityFinder abstracts the city lookup required by DriverService.
type CityFinder interface {
	FindCityNameByID(cityID uuid.UUID, lang string) (string, error)
}

// DriverService handles business logic for driver profiles.
type DriverService struct {
	driverRepo repository.DriverRepository
	userFinder UserFinder
	cityFinder CityFinder
}

// NewDriverService creates a new DriverService.
func NewDriverService(driverRepo repository.DriverRepository, userFinder UserFinder, cityFinder CityFinder) *DriverService {
	return &DriverService{
		driverRepo: driverRepo,
		userFinder: userFinder,
		cityFinder: cityFinder,
	}
}

// UpdateDriverProfile configures a driver's profile (admin action).
// It validates that the target user exists and has the driver role, then
// upserts the profile with the provided fields.
func (s *DriverService) UpdateDriverProfile(ctx context.Context, driverUserID uuid.UUID, req *adminDto.UpdateDriverProfileRequest) (*adminDto.DriverProfileResponse, error) {
	// Verify user exists and has driver role
	user, err := s.userFinder.FindByID(driverUserID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, apperrors.NewAppError("driver.not_found", "Driver not found", 404, nil)
	}
	if user.Role != userModels.RoleDriver {
		return nil, apperrors.NewAppError("driver.user_not_driver", "User does not have the driver role", 404, nil)
	}

	// Fetch existing profile or start fresh
	profile, err := s.driverRepo.GetByUserID(ctx, driverUserID)
	if err != nil {
		// Not found is fine — we'll create one
		profile = &models.DriverProfile{
			UserID:             driverUserID,
			AvailabilityStatus: models.StatusOffline,
		}
	}

	// Apply fields from the request
	if req.AssignedCityID != nil {
		profile.AssignedCityID = req.AssignedCityID
	}
	if req.MaxConcurrentOrders != nil {
		profile.MaxConcurrentOrders = *req.MaxConcurrentOrders
	}
	if req.PlatformCommission != nil {
		profile.PlatformCommission = req.PlatformCommission
	}
	if req.VehicleType != nil {
		profile.VehicleType = req.VehicleType
	}
	if req.LicensePlate != nil {
		profile.LicensePlate = req.LicensePlate
	}

	if err := s.driverRepo.Upsert(ctx, profile); err != nil {
		return nil, apperrors.InternalServerError("Failed to update driver profile", err)
	}

	return toDriverProfileResponse(profile, s.cityFinder, "en"), nil
}

// GetDriverProfile fetches a driver profile by user ID.
func (s *DriverService) GetDriverProfile(ctx context.Context, userID uuid.UUID, lang string) (*adminDto.DriverProfileResponse, error) {
	profile, err := s.driverRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, apperrors.NewAppError("driver.profile_not_found", "Driver profile not found", 404, err)
	}
	return toDriverProfileResponse(profile, s.cityFinder, lang), nil
}

// UpdateStatus toggles a driver's availability status (driver action).
func (s *DriverService) UpdateStatus(ctx context.Context, userID uuid.UUID, req *driverDto.UpdateStatusRequest) (*driverDto.StatusResponse, error) {
	status := req.ToAvailabilityStatus()

	if err := s.driverRepo.UpdateStatus(ctx, userID, status); err != nil {
		return nil, apperrors.NewAppError("driver.profile_not_found", "Driver profile not found", 404, err)
	}

	return &driverDto.StatusResponse{Status: string(status)}, nil
}

func toDriverProfileResponse(p *models.DriverProfile, cityFinder CityFinder, lang string) *adminDto.DriverProfileResponse {
	var cityName *string
	if p.AssignedCityID != nil && cityFinder != nil {
		name, err := cityFinder.FindCityNameByID(*p.AssignedCityID, lang)
		if err == nil && name != "" {
			cityName = &name
		}
	}
	return &adminDto.DriverProfileResponse{
		ID:                  p.ID,
		UserID:              p.UserID,
		AssignedCityID:      p.AssignedCityID,
		AssignedCityName:    cityName,
		MaxConcurrentOrders: p.MaxConcurrentOrders,
		AvailabilityStatus:  string(p.AvailabilityStatus),
		PlatformCommission:  p.PlatformCommission,
		VehicleType:         p.VehicleType,
		LicensePlate:        p.LicensePlate,
	}
}
