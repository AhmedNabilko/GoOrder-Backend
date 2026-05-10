package handlers

import (
	"context"
	"mime/multipart"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	adminDto "github.com/robaa12/goorder-backend/internal/modules/admin/dto"
	driverservice "github.com/robaa12/goorder-backend/internal/modules/driver/service"
	userdto "github.com/robaa12/goorder-backend/internal/modules/user/dto"
	userservice "github.com/robaa12/goorder-backend/internal/modules/user/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

type driverProfileService interface {
	GetDriverProfile(ctx context.Context, userID uuid.UUID, lang string) (*adminDto.DriverProfileResponse, error)
	UpdateDriverProfileWithImages(
		ctx context.Context,
		driverUserID uuid.UUID,
		req *adminDto.UpdateDriverProfileRequest,
		images [3]multipart.File,
		headers [3]*multipart.FileHeader,
	) (*adminDto.DriverProfileResponse, error)
}

type userListService interface {
	ListUsers(ctx context.Context, req userdto.UserListQueryRequest) (*userdto.PaginatedUserResponse, error)
}

// AdminDriverHandler handles admin-facing driver profile endpoints.
type AdminDriverHandler struct {
	driverService driverProfileService
	userService   userListService
}

// NewAdminDriverHandler creates a new AdminDriverHandler.
func NewAdminDriverHandler(driverService *driverservice.DriverService, userService *userservice.UserService) *AdminDriverHandler {
	return &AdminDriverHandler{
		driverService: driverService,
		userService:   userService,
	}
}

// GetDriverProfile godoc
// @Summary      Get a driver's profile
// @Description  Returns the configured operational profile of a driver by user ID.
// @Description  This endpoint is intended for admins and returns 404 when the driver profile does not exist.
// @ID           admin-get-driver-profile
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        driverId path string true "Driver's User ID (UUID format)" format(uuid) example(f47ac10b-58cc-4372-a567-0e02b2c3d479)
// @Success      200 {object} responses.Response{data=adminDto.DriverProfileResponse} "Driver profile retrieved successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid driver ID format"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      403 {object} responses.ErrorResponse "Authenticated user does not have admin role"
// @Failure      404 {object} responses.ErrorResponse "Driver profile not found"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/admin/drivers/{driverId}/profile [get]
func (h *AdminDriverHandler) GetDriverProfile(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	driverUserID, err := uuid.Parse(c.Params("driverId"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid driver ID", err), lang)
	}

	result, err := h.driverService.GetDriverProfile(c.Context(), driverUserID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch driver profile", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "driver.profile_fetched"), result)
}

// UpdateDriverProfile godoc
// @Summary      Configure a driver's profile
// @Description  Allows an admin to create or update a driver's operational profile.
// @Description  All profile fields (assigned_city_id, max_concurrent_orders, platform_commission, vehicle_type, license_plate) are REQUIRED.
// @Description  Optionally upload up to 3 identity images (ID front, ID back, driving license) as JPEG/PNG files (max 5MB each).
// @Description  If the target user does not have the "driver" role, a 404 error is returned.
// @Description  A new driver profile is automatically created if one does not yet exist for the given user.
// @ID           admin-update-driver-profile
// @Tags         admin
// @Accept       mpfd
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language        header   string false "Response language (en or ar)" default(en)
// @Param        driverId               path     string true  "Driver's User ID (UUID format)" format(uuid) example(f47ac10b-58cc-4372-a567-0e02b2c3d479)
// @Param        assigned_city_id       formData string true  "Assigned city UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param        max_concurrent_orders  formData int    true  "Maximum concurrent orders (minimum: 1)" minimum(1) example(5)
// @Param        platform_commission    formData number true  "Platform commission percentage (0-100)" minimum(0) maximum(100) example(15.5)
// @Param        vehicle_type           formData string true  "Vehicle type (max 50 chars)" maxLength(50) example(motorcycle)
// @Param        license_plate          formData string true  "License plate number (max 50 chars)" maxLength(50) example(ABC-1234)
// @Param        id_image_front         formData file   false "ID card front image (JPEG/PNG, max 5MB)"
// @Param        id_image_back          formData file   false "ID card back image (JPEG/PNG, max 5MB)"
// @Param        driving_licence_image  formData file   false "Driving license image (JPEG/PNG, max 5MB)"
// @Success      200 {object} responses.Response{data=adminDto.DriverProfileResponse} "Driver profile configured successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid driver ID format or invalid file"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      403 {object} responses.ErrorResponse "Authenticated user does not have admin role"
// @Failure      404 {object} responses.ErrorResponse "User not found or user does not have the driver role"
// @Failure      422 {object} responses.ErrorResponse "Request body validation failed (e.g. commission > 100, missing required fields, file too large)"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/admin/drivers/{driverId}/profile [put]
func (h *AdminDriverHandler) UpdateDriverProfile(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	driverUserID, err := uuid.Parse(c.Params("driverId"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid driver ID", err), lang)
	}

	// Parse form data
	var req adminDto.UpdateDriverProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid request body", err), lang)
	}

	// Validate
	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	// Extract optional image files
	var images [3]multipart.File
	var headers [3]*multipart.FileHeader

	fileNames := []string{"id_image_front", "id_image_back", "driving_licence_image"}
	for i, fileName := range fileNames {
		header, err := c.FormFile(fileName)
		if err == nil && header != nil {
			file, err := header.Open()
			if err != nil {
				return responses.I18nError(c, apperrors.BadRequest("Invalid "+fileName, err), lang)
			}
			images[i] = file
			headers[i] = header
		}
	}

	result, err := h.driverService.UpdateDriverProfileWithImages(c.Context(), driverUserID, &req, images, headers)

	// Close files
	for _, file := range images {
		if file != nil {
			_ = file.Close()
		}
	}

	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update driver profile", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "driver.profile_updated"), result)
}

// ListDrivers godoc
// @Summary      List drivers (admin or store owner)
// @Description  Returns a paginated list of users with role forced to `driver`.
// @Description  Accessible by admin and store_owner roles.
// @ID           list-drivers
// @Tags         driver
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language   header string false "Response language (en or ar)" default(en)
// @Param        page              query  int    false "Page number (default: 1)"
// @Param        limit             query  int    false "Items per page (default: 20, max: 100)"
// @Param        search            query  string false "Search by name, email, or phone"
// @Param        email             query  string false "Filter by email (partial match)"
// @Param        phone             query  string false "Filter by phone (partial match)"
// @Param        name              query  string false "Filter by name (partial match)"
// @Param        status            query  string false "Filter by status (active, inactive, suspended, pending)"
// @Param        profile_completed query  bool   false "Filter drivers by profile completion (true/false)"
// @Param        sort_by           query  string false "Sort field: created_at, email, first_name, role, status" default(created_at)
// @Param        sort_dir          query  string false "Sort direction: asc, desc" default(desc)
// @Success      200 {object} responses.Response{data=userdto.PaginatedUserResponse}
// @Failure      401 {object} responses.ErrorResponse
// @Failure      403 {object} responses.ErrorResponse
// @Failure      400 {object} responses.ErrorResponse
// @Router       /api/v1/drivers [get]
func (h *AdminDriverHandler) ListDrivers(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req userdto.UserListQueryRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid query parameters", err), lang)
	}

	// Force role filter for this endpoint regardless of caller input.
	req.Role = "driver"

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.ListUsers(c.Context(), req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to list drivers", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "users.fetched"), result)
}
