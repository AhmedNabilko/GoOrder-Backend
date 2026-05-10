package handlers

import (
	"mime/multipart"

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
// @Description  the driver's assigned city ID and name (translated per `Accept-Language`, falls back to "en"),
// @Description  max concurrent orders, platform commission, availability status, and vehicle details.
// @Description  For non-driver users, the `driver_profile` field is omitted entirely.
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
// @Summary      Update user profile with optional avatar upload
// @Description  Update the authenticated user's profile information including optional avatar upload.
// @Description  All fields are optional — only provided fields are updated; omitted fields retain their current values.
// @Description  Supports updating name, phone, date of birth, gender, language preference, and avatar image.
// @Description  To upload a new avatar, include an "avatar" file field (JPEG/PNG, max 5MB).
// @Description  To remove the existing avatar, set "remove_avatar" to true.
// @Description  The endpoint accepts both JSON and multipart/form-data content types for maximum flexibility.
// @ID           update-user-profile
// @Tags         users
// @Accept       mpfd
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        first_name formData string false "User's first name (2-100 chars)" default(Ahmed)
// @Param        last_name formData string false "User's last name (2-100 chars)" default(Hassan)
// @Param        phone formData string false "Phone number in E.164 format" default(+201001234567)
// @Param        date_of_birth formData string false "Date of birth (YYYY-MM-DD format)" default(1990-05-15)
// @Param        gender formData string false "Gender (male or female only)" Enums(male, female) default(male)
// @Param        language formData string false "Preferred language (en or ar)" Enums(en, ar) default(ar)
// @Param        street formData string false "Street address (max 255 chars)"
// @Param        city formData string false "City name (max 100 chars)"
// @Param        state formData string false "State or governorate (max 100 chars)"
// @Param        postal_code formData string false "Postal code (max 20 chars)"
// @Param        country formData string false "Country name (max 100 chars)"
// @Param        latitude formData number false "Latitude (-90 to 90)"
// @Param        longitude formData number false "Longitude (-180 to 180)"
// @Param        remove_avatar formData boolean false "Set to true to remove current avatar" default(false)
// @Param        avatar formData file false "New avatar image file (JPEG/PNG, max 5MB)"
// @Success      200 {object} responses.Response{data=dto.ProfileResponse} "User profile updated successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid request body or file"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      422 {object} responses.ErrorResponse "Validation error (e.g. invalid phone format, gender value, unsupported file type, file too large)"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	// Parse form data (supports both JSON and multipart/form-data)
	var req dto.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid request body", err), lang)
	}

	// Validate the request
	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	// Check if avatar file is present
	var avatarFile multipart.File
	var avatarHeader *multipart.FileHeader
	header, err := c.FormFile("avatar")
	if err == nil && header != nil {
		// Avatar file provided
		file, err := header.Open()
		if err != nil {
			return responses.I18nError(c, errors.BadRequest("Invalid avatar file", err), lang)
		}
		avatarFile = file
		avatarHeader = header
	}

	result, err := h.userService.UpdateProfileWithAvatar(userID, &req, avatarFile, avatarHeader)
	if avatarFile != nil {
		_ = avatarFile.Close()
	}

	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update profile", err), lang)
	}

	return responses.OK(c, "Profile updated successfully", result)
}

// DeleteMyAccount godoc
// @Summary      Delete my account
// @Description  Soft-deletes the authenticated user's account and removes related user-owned data.
// @Description  Historical orders are preserved for audit and reporting.
// @ID           delete-my-account
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Success      200 {object} responses.Response "Account deleted successfully"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      404 {object} responses.ErrorResponse "User not found"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/users/profile [delete]
func (h *UserHandler) DeleteMyAccount(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	if err := h.userService.DeleteMyAccount(userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete account", err), lang)
	}

	return responses.OK(c, "Account deleted successfully", nil)
}

// CreateAddress godoc
// @Summary Create a new address
// @Description Create a new delivery address for the authenticated user. Can optionally set this address as the default for future deliveries.
// @ID           create-address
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
// @ID           get-addresses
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
// @ID           get-address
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
// @ID           update-address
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
// @ID           delete-address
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
// @ID           set-default-address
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
// @ID           upgrade-user-role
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

// ListUsers godoc
// @Summary      List users (admin only)
// @Description  Returns a paginated list of all users in the system with optional sorting. Admin role required.
// @Description  For driver users, includes a `profile_completed` boolean field indicating whether their driver profile is complete.
// @Description  A driver profile is complete when assigned_city_id, max_concurrent_orders, platform_commission, vehicle_type, and license_plate are all set.
// @Description  Images are optional and do NOT affect completion status.
// @Description  Includes each user's `wallet_id` when a wallet exists.
// @ID           list-users
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language   header string false "Response language (en or ar)" default(en)
// @Param        page              query  int    false "Page number (default: 1)"
// @Param        limit             query  int    false "Items per page (default: 20, max: 100)"
// @Param        search            query  string false "Search by name, email, or phone"
// @Param        email             query  string false "Filter by email (partial match)"
// @Param        phone             query  string false "Filter by phone (partial match)"
// @Param        name              query  string false "Filter by name (partial match)"
// @Param        role              query  string false "Filter by role (customer, store_owner, driver, admin)"
// @Param        status            query  string false "Filter by status (active, inactive, suspended, pending)"
// @Param        profile_completed query  bool   false "Filter drivers by profile completion (true/false). Automatically filters for role=driver when provided."
// @Param        sort_by           query  string false "Sort field: created_at, email, first_name, role, status" default(created_at)
// @Param        sort_dir          query  string false "Sort direction: asc, desc" default(desc)
// @Success      200 {object} responses.Response{data=dto.PaginatedUserResponse}
// @Failure      401 {object} responses.ErrorResponse
// @Failure      403 {object} responses.ErrorResponse
// @Failure      400 {object} responses.ErrorResponse
// @Router       /api/v1/users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	lang := getLang(c)

	var req dto.UserListQueryRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid query parameters", err), lang)
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.ListUsers(c.Context(), req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to list users", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "users.fetched"), result)
}

func getLang(c *fiber.Ctx) string {
	return contextutil.GetLang(c)
}

func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetUserID(c)
}

// CreateCard godoc
// @Summary Create a new card
// @Description Save a new payment card for the authenticated user.
// @ID create-card
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.CreateCardRequest true "Card details"
// @Success 201 {object} responses.Response{data=dto.CardResponse} "Card created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards [post]
func (h *UserHandler) CreateCard(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.CreateCardRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.CreateCard(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to create card", err), lang)
	}

	return responses.Created(c, "Card created successfully", result)
}

// GetCards godoc
// @Summary Get all user cards
// @Description Retrieve all payment cards saved by the authenticated user.
// @ID get-cards
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=[]dto.CardResponse} "Cards retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards [get]
func (h *UserHandler) GetCards(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	result, err := h.userService.GetCards(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get cards", err), lang)
	}

	return responses.OK(c, "Cards retrieved", result)
}

// GetCard godoc
// @Summary Get a card
// @Description Retrieve a specific payment card by ID.
// @ID get-card
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Card UUID"
// @Success 200 {object} responses.Response{data=dto.CardResponse} "Card retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Card not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards/{id} [get]
func (h *UserHandler) GetCard(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	cardID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid card ID", err), lang)
	}

	card, err := h.userService.GetCards(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get card", err), lang)
	}

	for _, cardItem := range card {
		if cardItem.ID == cardID {
			return responses.OK(c, "Card retrieved", cardItem)
		}
	}

	return responses.I18nError(c, errors.NotFound("Card not found", nil), lang)
}

// UpdateCard godoc
// @Summary Update a card
// @Description Update an existing payment card.
// @ID update-card
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Card UUID"
// @Param request body dto.UpdateCardRequest true "Card details"
// @Success 200 {object} responses.Response{data=dto.CardResponse} "Card updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Not authorized"
// @Failure 404 {object} responses.ErrorResponse "Card not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards/{id} [put]
func (h *UserHandler) UpdateCard(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	cardID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid card ID", err), lang)
	}

	var req dto.UpdateCardRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpdateCard(userID, cardID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update card", err), lang)
	}

	return responses.OK(c, "Card updated successfully", result)
}

// DeleteCard godoc
// @Summary Delete a card
// @Description Delete a payment card.
// @ID delete-card
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Card UUID"
// @Success 200 {object} responses.Response "Card deleted successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Not authorized"
// @Failure 404 {object} responses.ErrorResponse "Card not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards/{id} [delete]
func (h *UserHandler) DeleteCard(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	cardID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid card ID", err), lang)
	}

	if err := h.userService.DeleteCard(userID, cardID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete card", err), lang)
	}

	return responses.OK(c, "Card deleted successfully", nil)
}

// SetDefaultCard godoc
// @Summary Set card as default
// @Description Set a payment card as the default payment method.
// @ID set-default-card
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Card UUID"
// @Success 200 {object} responses.Response "Default card set successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Not authorized"
// @Failure 404 {object} responses.ErrorResponse "Card not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/users/cards/{id}/default [patch]
func (h *UserHandler) SetDefaultCard(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	cardID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid card ID", err), lang)
	}

	if err := h.userService.SetDefaultCard(userID, cardID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to set default card", err), lang)
	}

	return responses.OK(c, "Default card set successfully", nil)
}
