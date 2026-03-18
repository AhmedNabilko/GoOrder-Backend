package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
)

// AuthMiddleware creates a JWT authentication middleware that also validates the session
func AuthMiddleware(jwtManager *jwt.JWTManager, userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository) fiber.Handler {
	if jwtManager == nil {
		panic("AuthMiddleware: jwtManager must not be nil")
	}
	if userRepo == nil {
		panic("AuthMiddleware: userRepo must not be nil")
	}
	if sessionRepo == nil {
		panic("AuthMiddleware: sessionRepo must not be nil")
	}
	return func(c *fiber.Ctx) error {
		lang := contextutil.GetLang(c)

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return responses.I18nError(c, errors.ErrMissingAuthHeader, lang)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return responses.I18nError(c, errors.ErrInvalidAuthFormat, lang)
		}

		tokenString := parts[1]
		if tokenString == "" {
			return responses.I18nError(c, errors.ErrTokenInvalid, lang)
		}

		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			return responses.I18nError(c, errors.ErrTokenInvalid, lang)
		}

		if claims.Type != "access" {
			return responses.I18nError(c, errors.ErrTokenInvalid, lang)
		}

		user, err := userRepo.FindByID(claims.UserID)
		if err != nil {
			return responses.I18nError(c, errors.InternalServerError("Failed to validate token", err), lang)
		}
		if user == nil {
			return responses.I18nError(c, errors.ErrUserNotFound, lang)
		}

		if user.TokenVersion != claims.TokenVersion {
			return responses.I18nError(c, errors.ErrTokenRevoked, lang)
		}

		// Validate session exists and is not expired
		if claims.SessionID != uuid.Nil {
			session, err := sessionRepo.FindByID(claims.SessionID)
			if err != nil {
				return responses.I18nError(c, errors.InternalServerError("Failed to validate session", err), lang)
			}
			if session == nil {
				return responses.I18nError(c, errors.ErrSessionExpired, lang)
			}
			if session.UserID != claims.UserID {
				return responses.I18nError(c, errors.ErrTokenInvalid, lang)
			}
			if session.ExpiresAt.Before(time.Now()) {
				return responses.I18nError(c, errors.ErrSessionExpired, lang)
			}
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)
		c.Locals("session_id", claims.SessionID)

		return c.Next()
	}
}

// OptionalAuthMiddleware is similar to AuthMiddleware but doesn't fail if token is missing
// It's useful for endpoints that work differently for authenticated vs anonymous users
func OptionalAuthMiddleware(jwtManager *jwt.JWTManager, userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository) fiber.Handler {
	if jwtManager == nil {
		panic("OptionalAuthMiddleware: jwtManager must not be nil")
	}
	if userRepo == nil {
		panic("OptionalAuthMiddleware: userRepo must not be nil")
	}
	if sessionRepo == nil {
		panic("OptionalAuthMiddleware: sessionRepo must not be nil")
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

		user, err := userRepo.FindByID(claims.UserID)
		if err != nil || user == nil {
			return c.Next()
		}

		if user.TokenVersion != claims.TokenVersion {
			return c.Next()
		}

		// Validate session
		if claims.SessionID != uuid.Nil {
			session, err := sessionRepo.FindByID(claims.SessionID)
			if err != nil || session == nil || session.UserID != claims.UserID || session.ExpiresAt.Before(time.Now()) {
				return c.Next()
			}
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)
		c.Locals("session_id", claims.SessionID)

		return c.Next()
	}
}
