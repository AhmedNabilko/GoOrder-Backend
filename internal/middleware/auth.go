package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
)

// AuthMiddleware creates a JWT authentication middleware
func AuthMiddleware(jwtManager *jwt.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get the Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return responses.Error(c, errors.Unauthorized("Missing authorization header", nil))
		}

		// Check if the header starts with "Bearer "
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return responses.Error(c, errors.Unauthorized("Invalid authorization header format", nil))
		}

		tokenString := parts[1]
		if tokenString == "" {
			return responses.Error(c, errors.Unauthorized("Missing token", nil))
		}

		// Validate the token
		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			return responses.Error(c, errors.Unauthorized("Invalid or expired token", err))
		}

		// Check token type
		if claims.Type != "access" {
			return responses.Error(c, errors.Unauthorized("Invalid token type", nil))
		}

		// Store user information in context for use in handlers
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		// Continue to the next handler
		return c.Next()
	}
}

// OptionalAuthMiddleware is similar to AuthMiddleware but doesn't fail if token is missing
// It's useful for endpoints that work differently for authenticated vs anonymous users
func OptionalAuthMiddleware(jwtManager *jwt.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get the Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// No token provided, continue without authentication
			return c.Next()
		}

		// Check if the header starts with "Bearer "
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			// Invalid format, continue without authentication
			return c.Next()
		}

		tokenString := parts[1]
		if tokenString == "" {
			// No token, continue without authentication
			return c.Next()
		}

		// Try to validate the token
		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			// Invalid token, continue without authentication
			return c.Next()
		}

		// Check token type
		if claims.Type != "access" {
			// Invalid type, continue without authentication
			return c.Next()
		}

		// Store user information in context
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}
