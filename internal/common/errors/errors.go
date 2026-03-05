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
var (
	ErrInvalidCredentials      = Unauthorized("Invalid credentials", nil)
	ErrTokenExpired            = Unauthorized("Token expired", nil)
	ErrTokenInvalid            = Unauthorized("Invalid token", nil)
	ErrInsufficientPermissions = Forbidden("Insufficient permissions", nil)
	ErrResourceNotFound        = NotFound("Resource not found", nil)
	ErrUserNotFound            = NotFound("User not found", nil)
	ErrStoreNotFound           = NotFound("Store not found", nil)
	ErrProductNotFound         = NotFound("Product not found", nil)
	ErrOrderNotFound           = NotFound("Order not found", nil)
	ErrEmailAlreadyExists      = Conflict("Email already exists", nil)
	ErrPhoneAlreadyExists      = Conflict("Phone number already exists", nil)
	ErrValidationFailed        = UnprocessableEntity("Validation failed", nil)
	ErrInvalidInput            = BadRequest("Invalid input", nil)
	ErrInternalServer          = InternalServerError("Internal server error", nil)
	ErrDatabaseError           = InternalServerError("Database error", nil)
	ErrTranslationNotFound     = NotFound("Translation not found", nil)
	ErrTranslationKeyExists    = Conflict("Translation key already exists", nil)
)
