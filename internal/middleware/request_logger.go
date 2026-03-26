package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

const requestIDHeader = "X-Request-ID"

// RequestLogger logs request/response details with a request ID for easier debugging.
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		requestID := c.Get(requestIDHeader)
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set(requestIDHeader, requestID)
		c.Locals("request_id", requestID)

		err := c.Next()

		latencyMs := time.Since(start).Milliseconds()
		statusCode := c.Response().StatusCode()
		path := c.Path()
		if route := c.Route(); route != nil && route.Path != "" {
			path = route.Path
		}

		msg := fmt.Sprintf("%s HTTP %s %s -> %d (%dms)", statusEmoji(statusCode), c.Method(), path, statusCode, latencyMs)

		event := logger.GetLogger().With().
			Str("rid", requestID).
			Str("method", c.Method()).
			Str("path", path).
			Int("status", statusCode).
			Int64("latency_ms", latencyMs).
			Str("ip", c.IP()).
			Logger()

		if userID := c.Locals("userID"); userID != nil {
			event = event.With().Interface("uid", userID).Logger()
		}
		if role := c.Locals("role"); role != nil {
			event = event.With().Interface("role", role).Logger()
		}
		if sessionID := c.Locals("session_id"); sessionID != nil {
			event = event.With().Interface("sid", sessionID).Logger()
		}
		if ua := c.Get("User-Agent"); ua != "" && statusCode >= fiber.StatusBadRequest {
			event = event.With().Str("ua", ua).Logger()
		}

		switch {
		case statusCode >= fiber.StatusInternalServerError:
			if err != nil {
				event.Error().Err(err).Msg(msg)
			} else {
				event.Error().Msg(msg)
			}
		case statusCode >= fiber.StatusBadRequest:
			event.Warn().Msg(msg)
		default:
			event.Info().Msg(msg)
		}

		return err
	}
}

func statusEmoji(statusCode int) string {
	if !logger.ConsoleColorsEnabled() {
		return ""
	}

	switch {
	case statusCode >= fiber.StatusInternalServerError:
		return "🔴"
	case statusCode >= fiber.StatusBadRequest:
		return "🟠"
	case statusCode >= fiber.StatusMultipleChoices:
		return "🟣"
	default:
		return "🟢"
	}
}
