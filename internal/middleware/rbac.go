package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// RequireRole creates a middleware that checks if the user has one of the required roles
func RequireRole(allowedRoles ...usermodels.UserRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		lang := contextutil.GetLang(c)

		// Get role from context (set by AuthMiddleware)
		roleValue := c.Locals("role")
		if roleValue == nil {
			return responses.I18nError(c, errors.ErrTokenInvalid, lang)
		}

		// Try to get role as UserRole type first
		var userRole usermodels.UserRole
		if role, ok := roleValue.(usermodels.UserRole); ok {
			userRole = role
		} else if roleStr, ok := roleValue.(string); ok {
			userRole = usermodels.UserRole(roleStr)
		} else {
			return responses.I18nError(c, errors.ErrTokenInvalid, lang)
		}

		// Admin can access everything (role bypass)
		if userRole == usermodels.RoleAdmin {
			return c.Next()
		}

		// Check if user's role is in the allowed roles
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				return c.Next()
			}
		}

		return responses.I18nError(c, errors.ErrInsufficientPermissions, lang)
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

// RequireAdminOrStoreOwner allows both admin and store_owner roles
func RequireAdminOrStoreOwner() fiber.Handler {
	return RequireRole(usermodels.RoleAdmin, usermodels.RoleStoreOwner)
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
