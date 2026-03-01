package validators

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/responses"
)

var validate *validator.Validate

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

// ValidateRequest validates the request body and binds it to the provided struct
func ValidateRequest(c *fiber.Ctx, data interface{}) error {
	// Parse body into struct
	if err := c.BodyParser(data); err != nil {
		return responses.ValidationError(c, map[string]string{
			"body": "Invalid request body",
		})
	}

	// Validate struct
	if err := ValidateStruct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errors := make(map[string]string)
			for _, fieldError := range validationErrors {
				errors[fieldError.Field()] = getErrorMessage(fieldError)
			}
			return responses.ValidationError(c, errors)
		}
		return responses.ValidationError(c, map[string]string{
			"validation": err.Error(),
		})
	}

	return nil
}

// getErrorMessage returns a human-readable error message for validation errors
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
