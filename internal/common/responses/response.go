package responses

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

// Response represents a standard API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// EmptyResponse is used in swagger docs for endpoints that return no data payload.
type EmptyResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Operation successful"`
}

// ErrorResponse is used in swagger docs for error responses.
type ErrorResponse struct {
	Success bool            `json:"success" example:"false"`
	Error   *ErrorInfoFixed `json:"error"`
}

// ErrorInfoFixed is used in swagger docs for error detail with example values.
type ErrorInfoFixed struct {
	Code    string `json:"code" example:"auth.invalid_credentials"`
	Message string `json:"message" example:"Invalid credentials"`
}

// ErrorInfo represents error details in the response
type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Meta represents pagination and other metadata
type Meta struct {
	Page       int   `json:"page,omitempty"`
	Limit      int   `json:"limit,omitempty"`
	Total      int64 `json:"total,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
}

// Success sends a successful response
func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SuccessWithMeta sends a successful response with pagination metadata
func SuccessWithMeta(c *fiber.Ctx, statusCode int, message string, data interface{}, meta *Meta) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// Error sends an error response
func Error(c *fiber.Ctx, appError *errors.AppError) error {
	if appError.Internal != nil {
		logger.Logger.Error().
			Err(appError.Internal).
			Str("app_error_code", appError.Code).
			Int("status", appError.StatusCode).
			Msg(appError.Message)
	}

	return c.Status(appError.StatusCode).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    appError.Code,
			Message: appError.Message,
		},
	})
}

// ErrorWithDetails sends an error response with additional details
func ErrorWithDetails(c *fiber.Ctx, appError *errors.AppError, details interface{}) error {
	return c.Status(appError.StatusCode).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    appError.Code,
			Message: appError.Message,
			Details: details,
		},
	})
}

// ValidationError sends a validation error response
func ValidationError(c *fiber.Ctx, details interface{}) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: details,
		},
	})
}

// OK sends a 200 OK response
func OK(c *fiber.Ctx, message string, data interface{}) error {
	return Success(c, fiber.StatusOK, message, data)
}

// Created sends a 201 Created response
func Created(c *fiber.Ctx, message string, data interface{}) error {
	return Success(c, fiber.StatusCreated, message, data)
}

// NoContent sends a 204 No Content response
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// CalculateTotalPages calculates total pages for pagination
func CalculateTotalPages(total int64, limit int) int {
	if limit == 0 {
		return 0
	}
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}
	return totalPages
}

// NewMeta creates a new Meta struct with pagination info
func NewMeta(page, limit int, total int64) *Meta {
	return &Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: CalculateTotalPages(total, limit),
	}
}

// I18nError translates appErr.Message using the i18n engine and sends an error
// response. It uses appErr.Code as the translation key; if no translation is
// found the key falls back to appErr.Message (the T() function returns the key
// unchanged when no row exists, and that would differ from the message — so we
// check whether the result equals the key and fall back to the original message).
func I18nError(c *fiber.Ctx, appErr *errors.AppError, lang string) error {
	if appErr.Internal != nil {
		logger.Logger.Error().
			Err(appErr.Internal).
			Str("app_error_code", appErr.Code).
			Int("status", appErr.StatusCode).
			Str("lang", lang).
			Msg(appErr.Message)
	}

	translated := i18n.T(lang, appErr.Code)
	// i18n.T returns the key unchanged when no translation is found.
	// In that case fall back to the original English message.
	if translated == appErr.Code {
		translated = appErr.Message
	}
	return c.Status(appErr.StatusCode).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    appErr.Code,
			Message: translated,
		},
	})
}

// I18nValidationError sends a translated validation error response.
func I18nValidationError(c *fiber.Ctx, details interface{}, lang string) error {
	message := i18n.T(lang, "error.validation_failed")
	if message == "error.validation_failed" {
		message = "Validation failed"
	}
	return c.Status(fiber.StatusUnprocessableEntity).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    "VALIDATION_ERROR",
			Message: message,
			Details: details,
		},
	})
}
