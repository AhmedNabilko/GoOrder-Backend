package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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
// @Description Register a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration details"
// @Success 201 {object} responses.Response{data=dto.AuthResponse}
// @Failure 400 {object} responses.Response
// @Failure 409 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.authService.Register(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Registration failed", err))
	}

	return responses.Created(c, "User registered successfully", result)
}

// Login godoc
// @Summary Login user
// @Description Login with email/phone and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} responses.Response{data=dto.AuthResponse}
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.authService.Login(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Login failed", err))
	}

	return responses.OK(c, "Login successful", result)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} responses.Response{data=dto.TokenResponse}
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req dto.RefreshTokenRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.authService.RefreshToken(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Token refresh failed", err))
	}

	return responses.OK(c, "Token refreshed successfully", result)
}

// OAuthLogin godoc
// @Summary OAuth login
// @Description Login or register using OAuth provider (Google, Facebook)
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.OAuthLoginRequest true "OAuth login details"
// @Success 200 {object} responses.Response{data=dto.AuthResponse}
// @Failure 400 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth [post]
func (h *AuthHandler) OAuthLogin(c *fiber.Ctx) error {
	var req dto.OAuthLoginRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.authService.OAuthLogin(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("OAuth login failed", err))
	}

	return responses.OK(c, "OAuth login successful", result)
}

// Logout godoc
// @Summary Logout user
// @Description Logout current user (invalidate tokens)
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", err))
	}

	if err := h.authService.Logout(userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Logout failed", err))
	}

	return responses.OK(c, "Logout successful", nil)
}

// ChangePassword godoc
// @Summary Change password
// @Description Change user password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ChangePasswordRequest true "Password change details"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", err))
	}

	var req dto.ChangePasswordRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	if err := h.authService.ChangePassword(userID, &req); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Password change failed", err))
	}

	return responses.OK(c, "Password changed successfully", nil)
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get current user profile
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response{data=usermodels.PublicUser}
// @Failure 401 {object} responses.Response
// @Failure 404 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", err))
	}

	profile, err := h.authService.GetProfile(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to get profile", err))
	}

	return responses.OK(c, "Profile retrieved successfully", profile)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update current user profile
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "Profile update details"
// @Success 200 {object} responses.Response{data=usermodels.PublicUser}
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", err))
	}

	var req dto.UpdateProfileRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	profile, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Profile update failed", err))
	}

	return responses.OK(c, "Profile updated successfully", profile)
}

// getUserIDFromContext extracts user ID from Fiber context
func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return uuid.Nil, errors.Unauthorized("User ID not found in context", nil)
	}

	// Check if it's already a UUID
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID, nil
	}

	// Try to parse as string
	if userIDStr, ok := userIDValue.(string); ok {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return uuid.Nil, errors.Unauthorized("Invalid user ID format", err)
		}
		return userID, nil
	}

	return uuid.Nil, errors.Unauthorized("Invalid user ID type in context", nil)
}
