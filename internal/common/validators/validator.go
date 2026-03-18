package validators

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

var validate *validator.Validate

// ErrValidationHandled is a sentinel error returned by ValidateRequest and
// ValidateRequestI18n after they have already written a validation error
// response to the client. Handlers should return this error to stop execution;
// the global error handler silently ignores it (the response is already sent).
var ErrValidationHandled = errors.New("validation error: response already written")

// InitValidator initializes the validator
func InitValidator() {
	validate = validator.New()
}

// GetValidator returns the validator instance
func GetValidator() *validator.Validate {
	if validate == nil {
		InitValidator()
	}
	return validate
}

// ValidateStruct validates a struct and returns validation errors
func ValidateStruct(s interface{}) error {
	v := GetValidator()
	return v.Struct(s)
}

// ValidateRequest validates the request body and binds it to the provided struct.
// Error messages are in the server default language (English).
// Preserved unchanged for backward compatibility.
func ValidateRequest(c *fiber.Ctx, data interface{}) error {
	// Parse body into struct
	if err := c.BodyParser(data); err != nil {
		responses.ValidationError(c, map[string]string{ //nolint:errcheck
			"body": "Invalid request body",
		})
		return ErrValidationHandled
	}

	// Validate struct
	if err := ValidateStruct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errs := make(map[string]string)
			for _, fieldError := range validationErrors {
				errs[fieldError.Field()] = getErrorMessage(fieldError)
			}
			responses.ValidationError(c, errs) //nolint:errcheck
			return ErrValidationHandled
		}
		responses.ValidationError(c, map[string]string{ //nolint:errcheck
			"validation": err.Error(),
		})
		return ErrValidationHandled
	}

	return nil
}

// ValidateRequestI18n is identical to ValidateRequest but returns field-level
// error messages translated into lang (typically obtained from c.Locals("lang")).
func ValidateRequestI18n(c *fiber.Ctx, data interface{}, lang string) error {
	// Parse body into struct
	if err := c.BodyParser(data); err != nil {
		responses.I18nValidationError(c, map[string]string{ //nolint:errcheck
			"body": i18n.T(lang, "error.bad_request"),
		}, lang)
		return ErrValidationHandled
	}

	// Validate struct
	if err := ValidateStruct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errs := make(map[string]string)
			for _, fieldError := range validationErrors {
				errs[fieldError.Field()] = getErrorMessageI18n(fieldError, lang)
			}
			responses.I18nValidationError(c, errs, lang) //nolint:errcheck
			return ErrValidationHandled
		}
		responses.I18nValidationError(c, map[string]string{ //nolint:errcheck
			"validation": err.Error(),
		}, lang)
		return ErrValidationHandled
	}

	return nil
}

// getErrorMessage returns a hard-coded English error message for a validation error.
// Used by the original ValidateRequest (backward compat).
func getErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email address"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	case "oneof":
		return "Invalid value"
	case "url":
		return "Invalid URL"
	case "uuid":
		return "Invalid UUID"
	case "e164":
		return "Invalid phone number format (E.164 required)"
	case "latitude":
		return "Invalid latitude"
	case "longitude":
		return "Invalid longitude"
	case "gte":
		return "Value must be greater than or equal to " + fe.Param()
	case "lte":
		return "Value must be less than or equal to " + fe.Param()
	case "gt":
		return "Value must be greater than " + fe.Param()
	case "lt":
		return "Value must be less than " + fe.Param()
	default:
		return "Invalid value"
	}
}

// ValidateStructI18n validates an already-populated struct and writes a
// translated field-level error response if validation fails.
// Use this instead of ValidateRequestI18n when the struct is populated
// manually (e.g. from multipart/form-data) rather than via BodyParser.
func ValidateStructI18n(c *fiber.Ctx, data interface{}, lang string) error {
	if err := ValidateStruct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errs := make(map[string]string)
			for _, fe := range validationErrors {
				errs[fe.Field()] = getErrorMessageI18n(fe, lang)
			}
			responses.I18nValidationError(c, errs, lang) //nolint:errcheck
			return ErrValidationHandled
		}
		responses.I18nValidationError(c, map[string]string{ //nolint:errcheck
			"validation": err.Error(),
		}, lang)
		return ErrValidationHandled
	}
	return nil
}

// getErrorMessageKey returns the i18n translation key for a validation tag.
func getErrorMessageKey(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "validation.required"
	case "email":
		return "validation.email"
	case "min":
		return "validation.min"
	case "max":
		return "validation.max"
	case "oneof":
		return "validation.oneof"
	case "url":
		return "validation.url"
	case "uuid":
		return "validation.uuid"
	case "e164":
		return "validation.e164"
	case "latitude":
		return "validation.latitude"
	case "longitude":
		return "validation.longitude"
	case "gte":
		return "validation.gte"
	case "lte":
		return "validation.lte"
	case "gt":
		return "validation.gt"
	case "lt":
		return "validation.lt"
	default:
		return "validation.oneof"
	}
}

// getErrorMessageI18n translates a validation error into the given language.
func getErrorMessageI18n(fe validator.FieldError, lang string) string {
	return i18n.T(lang, getErrorMessageKey(fe))
}
