package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	"github.com/robaa12/goorder-backend/internal/modules/auth/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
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
// @Description Register a new user account with email/password. Sends a verification OTP to the email. The account must be activated via OTP verification before login.
// @ID           register
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.RegisterRequest true "Registration details"
// @Success 201 {object} responses.Response{data=dto.MessageResponse} "User successfully registered, please activate your account"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 409 {object} responses.ErrorResponse "Email already exists"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.RegisterRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	meta := extractSessionMetadata(c)

	result, err := h.authService.Register(&req, meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Registration failed", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "auth.register_success"), result)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user with email or phone and password. Returns JWT access and refresh tokens along with the user profile. Each login creates a new session, allowing simultaneous logins from multiple devices. An optional Accept-Language header (en|ar) can be provided for response translations. For web clients (X-Client-Type: web), the refresh token is set as an HttpOnly cookie instead of being returned in the response body.
// @ID           login
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param X-Client-Type header string false "Client type: web or mobile (default: mobile)"
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "User successfully authenticated"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Invalid credentials"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.LoginRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	meta := extractSessionMetadata(c)

	result, err := h.authService.Login(&req, meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Login failed", err), lang)
	}

	if getClientType(c) == "web" {
		setRefreshCookie(c, result.RefreshToken, int(h.authService.GetRefreshExpiry().Seconds()))
		result.RefreshToken = ""
	}

	return responses.OK(c, i18n.T(lang, "auth.login_success"), result)
}

// VerifyOTP godoc
// @Summary Verify OTP
// @Description Verify a 6-digit OTP sent to email or phone. Upon successful verification, the account is activated and ready for login.
// @ID           verify-otp
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.VerifyOTPRequest true "OTP verification details"
// @Success 200 {object} responses.Response{data=dto.MessageResponse} "OTP verified successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/verify-otp [post]
func (h *AuthHandler) VerifyOTP(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.VerifyOTPRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.VerifyOTP(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("OTP verification failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.verify_otp_success"), result)
}

// ResendOTP godoc
// @Summary Resend OTP
// @Description Resend a verification OTP by email or phone SMS. Either email or phone must be provided.
// @ID           resend-otp
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.ResendOTPRequest true "OTP resend details"
// @Success 200 {object} responses.Response{data=dto.MessageResponse} "OTP resend request accepted"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/resend-otp [post]
func (h *AuthHandler) ResendOTP(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.ResendOTPRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.ResendOTP(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("OTP resend failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.resend_otp_success"), result)
}

// ForgotPassword godoc
// @Summary Send password reset OTP
// @Description Send a password reset OTP to the user's email or phone. Either email or phone must be provided.
// @ID           forgot-password
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.ForgotPasswordRequest true "Forgot password request"
// @Success 200 {object} responses.Response{data=dto.MessageResponse} "Password reset OTP sent"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.ForgotPasswordRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.ForgotPassword(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Password reset request failed", err), lang)
	}

	return responses.OK(c, result.Message, result)
}

// ResetPassword godoc
// @Summary Reset password
// @Description Reset the user password using a password reset OTP. Either email or phone must be provided.
// @ID           reset-password
// @Tags auth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.ResetPasswordRequest true "Reset password request"
// @Success 200 {object} responses.Response{data=dto.MessageResponse} "Password reset successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.ResetPasswordRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.authService.ResetPassword(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Password reset failed", err), lang)
	}

	return responses.OK(c, result.Message, result)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Obtain a new access token using a valid refresh token. The refresh token is rotated on each use. For web clients (X-Client-Type: web), the refresh token is read from the HttpOnly cookie and a new one is set automatically. For mobile clients, send the refresh token in the request body.
// @ID           refresh-token
// @Tags auth
// @Accept json
// @Produce json
// @Param X-Client-Type header string false "Client type: web or mobile (default: mobile)"
// @Param request body dto.RefreshTokenRequest false "Refresh token (mobile only)"
// @Success 200 {object} responses.Response{data=dto.TokenResponse} "Token successfully refreshed"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Invalid or expired refresh token"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	lang := getLang(c)

	var refreshToken string
	isWeb := getClientType(c) == "web"

	if isWeb {
		refreshToken = c.Cookies(refreshTokenCookieName)
		if refreshToken == "" {
			return responses.I18nError(c, errors.ErrMissingRefreshToken, lang)
		}
	} else {
		var req dto.RefreshTokenRequest
		if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
			return err
		}
		refreshToken = req.RefreshToken
	}

	result, err := h.authService.RefreshToken(&dto.RefreshTokenRequest{RefreshToken: refreshToken})
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Token refresh failed", err), lang)
	}

	if isWeb {
		setRefreshCookie(c, result.RefreshToken, int(h.authService.GetRefreshExpiry().Seconds()))
		result.RefreshToken = ""
	}

	return responses.OK(c, i18n.T(lang, "auth.token_refreshed"), result)
}

// Logout godoc
// @Summary Logout user
// @Description Invalidates the user's current session only. Other sessions on different devices remain active. For web clients (X-Client-Type: web), the refresh token cookie is also cleared.
// @ID           logout
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param X-Client-Type header string false "Client type: web or mobile (default: mobile)"
// @Success 200 {object} responses.EmptyResponse "User successfully logged out"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	lang := getLang(c)
	sessionID, err := getSessionIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}

	if err := h.authService.Logout(sessionID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Logout failed", err), lang)
	}

	if getClientType(c) == "web" {
		clearRefreshCookie(c)
	}

	return responses.OK(c, i18n.T(lang, "auth.logout_success"), nil)
}

// ChangePassword godoc
// @Summary Change password
// @Description Change the authenticated user's password. Both the current and new passwords must be provided. The new password must be at least 8 characters long. All other sessions are invalidated after a password change.
// @ID           change-password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.ChangePasswordRequest true "Password change details"
// @Success 200 {object} responses.EmptyResponse "Password successfully changed"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized or incorrect current password"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}
	sessionID, err := getSessionIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}

	var req dto.ChangePasswordRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.authService.ChangePassword(userID, sessionID, &req); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Password change failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.password_changed"), nil)
}

// GetSessions godoc
// @Summary Get active sessions
// @Description Retrieve all active sessions for the authenticated user. Each session includes device info, IP address, and whether it is the current session.
// @ID           get-sessions
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response{data=dto.SessionListResponse} "Sessions retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/sessions [get]
func (h *AuthHandler) GetSessions(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}
	sessionID, err := getSessionIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}

	result, err := h.authService.GetActiveSessions(userID, sessionID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get sessions", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.sessions_fetched"), result)
}

// RevokeSession godoc
// @Summary Revoke a specific session
// @Description Revoke (delete) a specific session by its ID. Only sessions belonging to the authenticated user can be revoked.
// @ID           revoke-session
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Session ID"
// @Success 200 {object} responses.EmptyResponse "Session revoked successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 404 {object} responses.ErrorResponse "Session not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/sessions/{id} [delete]
func (h *AuthHandler) RevokeSession(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
	}

	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid session ID", err), lang)
	}

	if err := h.authService.RevokeSession(userID, sessionID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to revoke session", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.session_revoked"), nil)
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

// getSessionIDFromContext extracts session ID from Fiber context
func getSessionIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetSessionID(c)
}

const refreshTokenCookieName = "refresh_token"

// getClientType reads the X-Client-Type header and returns "web" or "mobile".
// Defaults to "mobile" for any missing or unrecognised value.
func getClientType(c *fiber.Ctx) string {
	if c.Get("X-Client-Type") == "web" {
		return "web"
	}
	return "mobile"
}

// extractSessionMetadata builds a SessionMetadata from the HTTP request
func extractSessionMetadata(c *fiber.Ctx) *dto.SessionMetadata {
	return &dto.SessionMetadata{
		IPAddress:  c.IP(),
		UserAgent:  c.Get("User-Agent"),
		ClientType: getClientType(c),
	}
}

// setRefreshCookie sets the refresh token as an HttpOnly cookie.
// Secure is enabled only when the request is over HTTPS.
func setRefreshCookie(c *fiber.Ctx, token string, maxAge int) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshTokenCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		MaxAge:   maxAge,
		HTTPOnly: true,
		Secure:   true, // Required for SameSite=None
		SameSite: "None",
	})
}

// clearRefreshCookie expires the refresh token cookie immediately.
func clearRefreshCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshTokenCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		Expires:  time.Now().Add(-24 * time.Hour),
		HTTPOnly: true,
		Secure:   true, // Required for SameSite=None
		SameSite: "None",
	})
}
