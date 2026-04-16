package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	adminDto "github.com/robaa12/goorder-backend/internal/modules/admin/dto"
	driverDto "github.com/robaa12/goorder-backend/internal/modules/driver/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/models"
	"github.com/robaa12/goorder-backend/internal/modules/driver/repository"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

const maxImageSize = 5 * 1024 * 1024 // 5MB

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
	storage    storage.StorageBackend
}

// NewDriverService creates a new DriverService.
func NewDriverService(driverRepo repository.DriverRepository, userFinder UserFinder, cityFinder CityFinder, storageBackend storage.StorageBackend) *DriverService {
	return &DriverService{
		driverRepo: driverRepo,
		userFinder: userFinder,
		cityFinder: cityFinder,
		storage:    storageBackend,
	}
}

// UpdateDriverProfile configures a driver's profile (admin action).
// It validates that the target user exists and has the driver role, then
// upserts the profile with the provided required fields.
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

	// Apply required fields from the request (all are now required)
	profile.AssignedCityID = &req.AssignedCityID
	profile.MaxConcurrentOrders = req.MaxConcurrentOrders
	profile.PlatformCommission = &req.PlatformCommission
	profile.VehicleType = &req.VehicleType
	profile.LicensePlate = &req.LicensePlate

	if err := s.driverRepo.Upsert(ctx, profile); err != nil {
		return nil, apperrors.InternalServerError("Failed to update driver profile", err)
	}

	return toDriverProfileResponse(profile, s.cityFinder, "en"), nil
}

// UpdateDriverProfileWithImages configures a driver's profile with optional image uploads (admin action).
// It validates that the target user exists and has the driver role, then
// upserts the profile with the provided required fields and uploads any provided images to S3.
func (s *DriverService) UpdateDriverProfileWithImages(
	ctx context.Context,
	driverUserID uuid.UUID,
	req *adminDto.UpdateDriverProfileRequest,
	images [3]multipart.File,
	headers [3]*multipart.FileHeader,
) (*adminDto.DriverProfileResponse, error) {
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

	// Apply required fields from the request
	profile.AssignedCityID = &req.AssignedCityID
	profile.MaxConcurrentOrders = req.MaxConcurrentOrders
	profile.PlatformCommission = &req.PlatformCommission
	profile.VehicleType = &req.VehicleType
	profile.LicensePlate = &req.LicensePlate

	// Handle optional image uploads
	imageFields := []*(*string){
		&profile.IDImageFront,
		&profile.IDImageBack,
		&profile.DrivingLicenceImage,
	}

	for i, file := range images {
		if file != nil && headers[i] != nil {
			// Validate image
			if err := s.validateImage(headers[i]); err != nil {
				return nil, err
			}

			// Delete old image if exists
			if *imageFields[i] != nil && **imageFields[i] != "" {
				oldKey := parseS3Key(**imageFields[i])
				if oldKey != "" {
					_ = s.storage.DeleteFile(ctx, oldKey)
				}
			}

			// Upload new image
			ext := getImageExtension(headers[i])
			key := fmt.Sprintf("driver-documents/%s%s", uuid.New().String(), ext)
			contentType := headers[i].Header.Get("Content-Type")

			url, err := s.storage.UploadFile(ctx, key, file, contentType)
			if err != nil {
				return nil, apperrors.InternalServerError("Failed to upload image", err)
			}

			*imageFields[i] = &url
		}
	}

	// Save to database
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
		IDImageFront:        p.IDImageFront,
		IDImageBack:         p.IDImageBack,
		DrivingLicenceImage: p.DrivingLicenceImage,
	}
}

// validateImage validates that an uploaded image file meets requirements (JPEG/PNG, max 5MB).
func (s *DriverService) validateImage(header *multipart.FileHeader) error {
	if header.Size > maxImageSize {
		return apperrors.BadRequest("Image file size must be <= 5MB", nil)
	}

	contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" {
		return apperrors.BadRequest("Image must be JPEG or PNG", nil)
	}

	return nil
}

// getImageExtension determines the file extension for an uploaded image.
func getImageExtension(header *multipart.FileHeader) string {
	contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if contentType == "image/jpeg" {
		return ".jpg"
	}
	if contentType == "image/png" {
		return ".png"
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == ".jpeg" {
		return ".jpg"
	}
	if ext == ".jpg" || ext == ".png" {
		return ext
	}

	// Default to jpg if we can't determine
	return ".jpg"
}

// parseS3Key extracts the S3 object key from a full URL.
// Example: "https://bucket.s3.amazonaws.com/driver-documents/abc.jpg" -> "driver-documents/abc.jpg"
func parseS3Key(url string) string {
	urlPath := strings.TrimSpace(url)
	urlPath = strings.TrimPrefix(urlPath, "https://")
	parts := strings.SplitN(urlPath, "/", 2)
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}
