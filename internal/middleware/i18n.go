package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// PreferenceReader is a minimal interface that allows the i18n middleware to
// look up a user's saved language preference without importing the full i18n
// module (avoids circular dependencies).
type PreferenceReader interface {
	GetLanguageByUserID(userID uuid.UUID) (string, error)
}

// supportedLang returns the language string if it is a supported language
// ("en" or "ar"), otherwise returns "".
func supportedLang(lang string) string {
	switch lang {
	case "en", "ar":
		return lang
	}
	return ""
}

// I18nMiddleware resolves the request language and stores it in c.Locals("lang").
// Resolution priority (first non-empty supported value wins):
//  1. ?lang= query parameter
//  2. Primary tag from the Accept-Language header
//  3. Authenticated user's saved preference (prefRepo may be nil — skipped when nil)
//  4. Default: "en"
func I18nMiddleware(prefRepo PreferenceReader) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Query param
		if lang := supportedLang(c.Query("lang")); lang != "" {
			c.Locals("lang", lang)
			return c.Next()
		}

		// 2. Accept-Language header — use only the primary language tag
		if acceptLang := c.Get("Accept-Language"); acceptLang != "" {
			// The primary tag is everything before the first comma or semicolon.
			primary := acceptLang
			if idx := strings.IndexAny(primary, ",;"); idx != -1 {
				primary = primary[:idx]
			}
			primary = strings.TrimSpace(strings.ToLower(primary))
			// Normalise regional tags like "ar-EG" → "ar"
			if idx := strings.Index(primary, "-"); idx != -1 {
				primary = primary[:idx]
			}
			if lang := supportedLang(primary); lang != "" {
				c.Locals("lang", lang)
				return c.Next()
			}
		}

		// 3. Authenticated user's saved preference
		if prefRepo != nil {
			if userIDValue := c.Locals("userID"); userIDValue != nil {
				var userID uuid.UUID
				switch v := userIDValue.(type) {
				case uuid.UUID:
					userID = v
				case string:
					if parsed, err := uuid.Parse(v); err == nil {
						userID = parsed
					}
				}
				if userID != uuid.Nil {
					if lang, err := prefRepo.GetLanguageByUserID(userID); err == nil {
						if sl := supportedLang(lang); sl != "" {
							c.Locals("lang", sl)
							return c.Next()
						}
					}
				}
			}
		}

		// 4. Default
		c.Locals("lang", "en")
		return c.Next()
	}
}

// PreferenceLanguageMiddleware upgrades the lang already stored by I18nMiddleware
// with the authenticated user's saved preference, but only when neither a query
// parameter nor an Accept-Language header was present (i.e. lang is still "en"
// from the default fallback). It must be registered AFTER AuthMiddleware so that
// c.Locals("userID") is already populated.
func PreferenceLanguageMiddleware(prefRepo PreferenceReader) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Only attempt preference lookup when lang is still at the default value.
		// If the caller explicitly requested "en" via query param or header that
		// preference is already set and we honour it as-is.
		if prefRepo == nil {
			return c.Next()
		}
		// If a query param or Accept-Language already determined the lang,
		// don't override it.
		if c.Query("lang") != "" || c.Get("Accept-Language") != "" {
			return c.Next()
		}

		if userIDValue := c.Locals("userID"); userIDValue != nil {
			var userID uuid.UUID
			switch v := userIDValue.(type) {
			case uuid.UUID:
				userID = v
			case string:
				if parsed, err := uuid.Parse(v); err == nil {
					userID = parsed
				}
			}
			if userID != uuid.Nil {
				if lang, err := prefRepo.GetLanguageByUserID(userID); err == nil {
					if sl := supportedLang(lang); sl != "" {
						c.Locals("lang", sl)
					}
				}
			}
		}
		return c.Next()
	}
}
