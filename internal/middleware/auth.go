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
	if jwtManager == nil {
		panic("AuthMiddleware: jwtManager must not be nil")
	}
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return responses.Error(c, errors.Unauthorized("Missing authorization header", nil))
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return responses.Error(c, errors.Unauthorized("Invalid authorization header format", nil))
		}

		tokenString := parts[1]
		if tokenString == "" {
			return responses.Error(c, errors.Unauthorized("Missing token", nil))
		}

		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			return responses.Error(c, errors.Unauthorized("Invalid or expired token", err))
		}

		if claims.Type != "access" {
			return responses.Error(c, errors.Unauthorized("Invalid token type", nil))
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// OptionalAuthMiddleware is similar to AuthMiddleware but doesn't fail if token is missing
// It's useful for endpoints that work differently for authenticated vs anonymous users
func OptionalAuthMiddleware(jwtManager *jwt.JWTManager) fiber.Handler {
	if jwtManager == nil {
		panic("OptionalAuthMiddleware: jwtManager must not be nil")
	}
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Next()
		}

		tokenString := parts[1]
		if tokenString == "" {
			return c.Next()
		}

		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			return c.Next()
		}

		if claims.Type != "access" {
			return c.Next()
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}
