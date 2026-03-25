package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/user/dto"
	"github.com/robaa12/goorder-backend/internal/modules/user/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetProfile godoc
// @Summary      Get user profile
// @Description  Retrieve the authenticated user's complete profile information including email, name, phone, role,
// @Description  account status, and language preference.
// @Description  **Driver profile extension**: When the authenticated user has the "driver" role and a driver profile
// @Description  has been configured by an admin, the response includes an additional `driver_profile` object containing
// @Description  the driver's assigned city, max concurrent orders, platform commission, availability status, and
// @Description  vehicle details. For non-driver users, the `driver_profile` field is omitted entirely.
// @ID           get-user-profile
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Success      200 {object} responses.Response{data=dto.ProfileResponse} "User profile retrieved successfully — includes driver_profile block for driver users"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      404 {object} responses.ErrorResponse "User not found"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/users/profile [get]
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	result, err := h.userService.GetProfile(userID, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get profile", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.profile_fetched"), result)
}

// UpdateProfile godoc
// @Summary      Update user profile
// @Description  Update the authenticated user's profile information. All fields are optional — only provided fields
// @Description  are updated; omitted fields retain their current values. Supports updating name, phone, avatar URL,
// @Description  date of birth, gender, and language preference.
// @ID           update-user-profile
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        request body dto.UpdateProfileRequest true "Profile fields to update (all optional)"
// @Success      200 {object} responses.Response{data=dto.UserResponse} "User profile updated successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid request body"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      422 {object} responses.ErrorResponse "Validation error (e.g. invalid phone format, gender value)"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.UpdateProfileRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpdateProfile(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update profile", err), lang)
	}

	return responses.OK(c, "Profile updated successfully", result)
}

// UploadAvatar godoc
// @Summary Upload user avatar
// @Description Upload a profile picture for the authenticated user. The image is stored in S3 and the URL is returned. Supports JPEG, PNG, and GIF formats.
// @Tags users
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param avatar formData file true "Avatar image file"
// @Success 200 {object} responses.Response{data=object} "Avatar uploaded successfully"
// @Failure 400 {object} responses.Response "Invalid or missing avatar file"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/avatar [post]
func (h *UserHandler) UploadAvatar(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	header, err := c.FormFile("avatar")
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Avatar file is required", err), lang)
	}

	file, err := header.Open()
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid avatar file", err), lang)
	}
	defer func() {
		_ = file.Close()
	}()

	avatarURL, err := h.userService.UploadAvatar(userID, file, header)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to upload avatar", err), lang)
	}

	return responses.OK(c, "Avatar uploaded successfully", fiber.Map{"avatar": avatarURL})
}

// DeleteAvatar godoc
// @Summary Delete user avatar
// @Description Remove the authenticated user's profile picture. The image is deleted from S3 storage.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response "Avatar deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/avatar [delete]
func (h *UserHandler) DeleteAvatar(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	if err := h.userService.DeleteAvatar(userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete avatar", err), lang)
	}

	return responses.OK(c, "Avatar deleted successfully", nil)
}

// CreateAddress godoc
// @Summary Create a new address
// @Description Create a new delivery address for the authenticated user. Can optionally set this address as the default for future deliveries.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateAddressRequest true "Address details"
// @Success 201 {object} responses.Response{data=dto.AddressResponse} "Address created successfully"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses [post]
func (h *UserHandler) CreateAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.CreateAddressRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.CreateAddress(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to create address", err), lang)
	}

	return responses.Created(c, "Address created successfully", result)
}

// GetAddresses godoc
// @Summary Get all user addresses
// @Description Retrieve all delivery addresses saved by the authenticated user.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response{data=[]dto.AddressResponse} "Addresses retrieved successfully"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses [get]
func (h *UserHandler) GetAddresses(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	result, err := h.userService.GetAddresses(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get addresses", err), lang)
	}

	return responses.OK(c, "Addresses retrieved successfully", result)
}

// GetAddress godoc
// @Summary Get a specific address
// @Description Retrieve details of a specific delivery address by ID.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Address ID (UUID)"
// @Success 200 {object} responses.Response{data=dto.AddressResponse} "Address retrieved successfully"
// @Failure 400 {object} responses.Response "Invalid address ID"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.Response "Address not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses/{id} [get]
func (h *UserHandler) GetAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	result, err := h.userService.GetAddress(userID, addressID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get address", err), lang)
	}

	return responses.OK(c, "Address retrieved successfully", result)
}

// UpdateAddress godoc
// @Summary Update a delivery address
// @Description Update an existing delivery address. All fields are optional and only provided fields will be updated.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Address ID (UUID)"
// @Param request body object true "Address update details (label, address_line1, address_line2, city, state, postal_code, country, latitude, longitude, is_default - all optional)"
// @Success 200 {object} responses.Response{data=dto.AddressResponse} "Address updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or address ID"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.Response "Address not found"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses/{id} [put]
func (h *UserHandler) UpdateAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	var req dto.UpdateAddressRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpdateAddress(userID, addressID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update address", err), lang)
	}

	return responses.OK(c, "Address updated successfully", result)
}

// DeleteAddress godoc
// @Summary Delete a delivery address
// @Description Remove a delivery address. The address is soft-deleted and cannot be used for future deliveries.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Address ID (UUID)"
// @Success 200 {object} responses.Response "Address deleted successfully"
// @Failure 400 {object} responses.Response "Invalid address ID"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.Response "Address not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses/{id} [delete]
func (h *UserHandler) DeleteAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	if err := h.userService.DeleteAddress(userID, addressID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete address", err), lang)
	}

	return responses.OK(c, "Address deleted successfully", nil)
}

// SetDefaultAddress godoc
// @Summary Set default delivery address
// @Description Mark a specific address as the user's default address for future deliveries.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Address ID (UUID)"
// @Success 200 {object} responses.Response "Default address set successfully"
// @Failure 400 {object} responses.Response "Invalid address ID"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.Response "Address not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/users/addresses/{id}/default [patch]
func (h *UserHandler) SetDefaultAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	if err := h.userService.SetDefaultAddress(userID, addressID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to set default address", err), lang)
	}

	return responses.OK(c, "Default address set successfully", nil)
}

// UpgradeUserRole godoc
// @Summary      Upgrade a user's role (admin only)
// @Description  Upgrades a customer to driver or store_owner. Returns fresh tokens for the upgraded user.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path     string                  true  "User ID"
// @Param        request body dto.UpgradeRoleRequest   true  "New role"
// @Success      200  {object} responses.Response{data=dto.RoleUpgradeResponse}
// @Failure      400  {object} responses.Response
// @Failure      401  {object} responses.Response
// @Failure      403  {object} responses.Response
// @Failure      404  {object} responses.Response
// @Failure      500  {object} responses.Response
// @Router       /api/v1/users/{id}/role [patch]
func (h *UserHandler) UpgradeUserRole(c *fiber.Ctx) error {
	lang := getLang(c)

	targetUserID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid user ID", err), lang)
	}

	var req dto.UpgradeRoleRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpgradeUserRole(targetUserID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to upgrade user role", err), lang)
	}

	return responses.OK(c, "User role upgraded successfully", result)
}

func getLang(c *fiber.Ctx) string {
	return contextutil.GetLang(c)
}

func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetUserID(c)
}
