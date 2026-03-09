package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// RequireRole creates a middleware that checks if the user has one of the required roles
func RequireRole(allowedRoles ...usermodels.UserRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get role from context (set by AuthMiddleware)
		roleValue := c.Locals("role")
		if roleValue == nil {
			return responses.Error(c, errors.Unauthorized("Role not found in context", nil))
		}

		// Try to get role as UserRole type first
		var userRole usermodels.UserRole
		if role, ok := roleValue.(usermodels.UserRole); ok {
			userRole = role
		} else if roleStr, ok := roleValue.(string); ok {
			userRole = usermodels.UserRole(roleStr)
		} else {
			return responses.Error(c, errors.Unauthorized("Invalid role type in context", nil))
		}

		// Check if user's role is in the allowed roles
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				return c.Next()
			}
		}

		lang := contextutil.GetLang(c)

		return responses.Error(c, errors.Forbidden(i18n.T(lang, "auth.insufficient_permissions"), nil))
	}
}

// RequireCustomer ensures the user has customer role
func RequireCustomer() fiber.Handler {
	return RequireRole(usermodels.RoleCustomer)
}

// RequireStoreOwner ensures the user has store_owner role
func RequireStoreOwner() fiber.Handler {
	return RequireRole(usermodels.RoleStoreOwner)
}

// RequireDriver ensures the user has driver role
func RequireDriver() fiber.Handler {
	return RequireRole(usermodels.RoleDriver)
}

// RequireAdmin ensures the user has admin role
func RequireAdmin() fiber.Handler {
	return RequireRole(usermodels.RoleAdmin)
}

// RequireCustomerOrStoreOwner allows both customer and store_owner roles
func RequireCustomerOrStoreOwner() fiber.Handler {
	return RequireRole(usermodels.RoleCustomer, usermodels.RoleStoreOwner)
}

// RequireAnyRole allows any authenticated user (any role)
func RequireAnyRole() fiber.Handler {
	return RequireRole(
		usermodels.RoleCustomer,
		usermodels.RoleStoreOwner,
		usermodels.RoleDriver,
		usermodels.RoleAdmin,
	)
}
