package errors

import (
	"fmt"
	"net/http"
)

// AppError represents an application error with HTTP status code
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	Internal   error  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Internal)
	}
	return e.Message
}

// Unwrap implements the Unwrap interface for error wrapping
func (e *AppError) Unwrap() error {
	return e.Internal
}

// NewAppError creates a new AppError
func NewAppError(code, message string, statusCode int, internal error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Internal:   internal,
	}
}

// Common error constructors
func BadRequest(message string, internal error) *AppError {
	return NewAppError("BAD_REQUEST", message, http.StatusBadRequest, internal)
}

func Unauthorized(message string, internal error) *AppError {
	return NewAppError("UNAUTHORIZED", message, http.StatusUnauthorized, internal)
}

func Forbidden(message string, internal error) *AppError {
	return NewAppError("FORBIDDEN", message, http.StatusForbidden, internal)
}

func NotFound(message string, internal error) *AppError {
	return NewAppError("NOT_FOUND", message, http.StatusNotFound, internal)
}

func Conflict(message string, internal error) *AppError {
	return NewAppError("CONFLICT", message, http.StatusConflict, internal)
}

func UnprocessableEntity(message string, internal error) *AppError {
	return NewAppError("UNPROCESSABLE_ENTITY", message, http.StatusUnprocessableEntity, internal)
}

func InternalServerError(message string, internal error) *AppError {
	return NewAppError("INTERNAL_SERVER_ERROR", message, http.StatusInternalServerError, internal)
}

func ServiceUnavailable(message string, internal error) *AppError {
	return NewAppError("SERVICE_UNAVAILABLE", message, http.StatusServiceUnavailable, internal)
}

// Predefined common errors
// Codes match i18n translation keys so I18nError can translate them automatically.
var (
	ErrInvalidCredentials      = NewAppError("auth.invalid_credentials", "Invalid credentials", http.StatusUnauthorized, nil)
	ErrTokenExpired            = NewAppError("auth.token_expired", "Token expired", http.StatusUnauthorized, nil)
	ErrTokenInvalid            = NewAppError("auth.token_invalid", "Invalid token", http.StatusUnauthorized, nil)
	ErrInsufficientPermissions = NewAppError("auth.insufficient_permissions", "Insufficient permissions", http.StatusForbidden, nil)
	ErrResourceNotFound        = NewAppError("error.not_found", "Resource not found", http.StatusNotFound, nil)
	ErrUserNotFound            = NewAppError("auth.user_not_found", "User not found", http.StatusNotFound, nil)
	ErrStoreNotFound           = NewAppError("error.not_found", "Store not found", http.StatusNotFound, nil)
	ErrProductNotFound         = NewAppError("error.not_found", "Product not found", http.StatusNotFound, nil)
	ErrOrderNotFound           = NewAppError("error.not_found", "Order not found", http.StatusNotFound, nil)
	ErrEmailAlreadyExists      = NewAppError("auth.email_already_exists", "Email already exists", http.StatusConflict, nil)
	ErrPhoneAlreadyExists      = NewAppError("auth.phone_already_exists", "Phone number already exists", http.StatusConflict, nil)
	ErrValidationFailed        = NewAppError("error.validation_failed", "Validation failed", http.StatusUnprocessableEntity, nil)
	ErrInvalidInput            = NewAppError("error.bad_request", "Invalid input", http.StatusBadRequest, nil)
	ErrInternalServer          = NewAppError("error.internal", "Internal server error", http.StatusInternalServerError, nil)
	ErrDatabaseError           = NewAppError("error.internal", "Database error", http.StatusInternalServerError, nil)
	ErrTranslationNotFound     = NewAppError("error.not_found", "Translation not found", http.StatusNotFound, nil)
	ErrTranslationKeyExists    = NewAppError("error.conflict", "Translation key already exists", http.StatusConflict, nil)
	ErrOtpInvalid              = NewAppError("auth.otp_invalid", "Invalid OTP code", http.StatusBadRequest, nil)

	// AI-specific errors
	ErrAILLMUnavailable = NewAppError("AI_LLM_UNAVAILABLE", "LLM provider unavailable", http.StatusServiceUnavailable, nil)
	ErrAIToolTimeout    = NewAppError("AI_TOOL_TIMEOUT", "Tool execution timed out", http.StatusServiceUnavailable, nil)
	ErrAISessionExpired = NewAppError("AI_SESSION_EXPIRED", "AI session expired", http.StatusUnauthorized, nil)
	ErrAIRateLimited    = NewAppError("AI_RATE_LIMITED", "AI rate limit exceeded", http.StatusTooManyRequests, nil)

	// Auth-specific errors
	ErrAccountNotActive    = NewAppError("auth.account_not_active", "Account is not active", http.StatusForbidden, nil)
	ErrAccountNotVerified  = NewAppError("auth.account_not_verified", "Account is not verified", http.StatusForbidden, nil)
	ErrOAuthLoginRequired  = NewAppError("auth.oauth_login_required", "This account uses OAuth sign-in. Please log in with your OAuth provider.", http.StatusBadRequest, nil)
	ErrIncorrectPassword   = NewAppError("auth.incorrect_password", "Current password is incorrect", http.StatusBadRequest, nil)
	ErrMissingRefreshToken = NewAppError("auth.missing_refresh_token", "Missing refresh token", http.StatusUnauthorized, nil)
	ErrMissingAuthHeader   = NewAppError("auth.missing_auth_header", "Missing authorization header", http.StatusUnauthorized, nil)
	ErrInvalidAuthFormat   = NewAppError("auth.invalid_auth_format", "Invalid authorization header format", http.StatusUnauthorized, nil)
	ErrTokenRevoked        = NewAppError("auth.token_revoked", "Token has been revoked", http.StatusUnauthorized, nil)

	// Session-specific errors
	ErrSessionNotFound = NewAppError("auth.session_not_found", "Session not found", http.StatusNotFound, nil)
	ErrSessionExpired  = NewAppError("auth.session_expired", "Session expired", http.StatusUnauthorized, nil)
)
