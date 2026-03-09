package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	"github.com/robaa12/goorder-backend/internal/modules/auth/service"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user account with email/password. Returns JWT access and refresh tokens along with the user profile. A customer role is assigned by default. All fields are validated and an optional Accept-Language header (en|ar) can be provided to set the user's preferred language.
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.RegisterRequest true "Registration details"
// @Success 201 {object} responses.Response{data=dto.AuthResponse} "User successfully registered"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 409 {object} responses.Response "Email already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.RegisterRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.Register(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Registration failed", err), lang)
	}

	return responses.Created(c, "User registered successfully", result)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user with email and password. Returns JWT access and refresh tokens along with the user profile. An optional Accept-Language header (en|ar) can be provided for response translations.
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "User successfully authenticated"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Invalid credentials"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.LoginRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.Login(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Login failed", err), lang)
	}

	return responses.OK(c, "Login successful", result)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Obtain a new access token using a valid refresh token. Returns a new access token with the same expiration window (15 minutes).
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} responses.Response{data=dto.TokenResponse} "Token successfully refreshed"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Invalid or expired refresh token"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.RefreshTokenRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.RefreshToken(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Token refresh failed", err), lang)
	}

	return responses.OK(c, "Token refreshed successfully", result)
}

// Logout godoc
// @Summary Logout user
// @Description Invalidates the user's current session tokens. The refresh token is blacklisted and cannot be reused. An optional Accept-Language header can be provided for response translations.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response "User successfully logged out"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	lang := getLang(c)
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	if err := h.authService.Logout(userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Logout failed", err), lang)
	}

	return responses.OK(c, "Logout successful", nil)
}

// ChangePassword godoc
// @Summary Change password
// @Description Change the authenticated user's password. Both the current and new passwords must be provided. The new password must be at least 8 characters long.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.ChangePasswordRequest true "Password change details"
// @Success 200 {object} responses.Response "Password successfully changed"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized or incorrect current password"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	lang := getLang(c)
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.ChangePasswordRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.authService.ChangePassword(userID, &req); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Password change failed", err), lang)
	}

	return responses.OK(c, "Password changed successfully", nil)
}

// GetProfile godoc
// @Summary Get user profile
// @Description Retrieve the authenticated user's complete profile information including email, name, phone, avatar, and account status.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response{data=usermodels.PublicUser} "User profile retrieved successfully"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.Response "User not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	profile, err := h.authService.GetProfile(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get profile", err), lang)
	}

	return responses.OK(c, "Profile retrieved successfully", profile)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update the authenticated user's profile information. All fields are optional and only provided fields will be updated. Supports updating name, phone, avatar, date of birth, gender, and language preference.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body object true "Profile update details (first_name, last_name, phone, avatar, date_of_birth, gender, language - all optional)"
// @Success 200 {object} responses.Response{data=usermodels.PublicUser} "User profile updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized - invalid or missing token"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.UpdateProfileRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	profile, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Profile update failed", err), lang)
	}

	return responses.OK(c, "Profile updated successfully", profile)
}

// getLang extracts the resolved language from the Fiber context.
// It is set by I18nMiddleware on every request and defaults to "en".
func getLang(c *fiber.Ctx) string {
	return contextutil.GetLang(c)
}

// getUserIDFromContext extracts user ID from Fiber context
func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetUserID(c)
}
