package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RateLimiter returns a simple in-process, fixed-window rate-limiting middleware.
// max is the maximum number of requests allowed per IP within window.
//
// Note: this implementation is in-process only and is suitable for a single
// instance deployment. For multi-instance deployments use a Redis-backed limiter.
func RateLimiter(max int, window time.Duration) fiber.Handler {
	store := &rateLimitStore{
		window: window,
		max:    max,
		data:   make(map[string]*windowEntry),
	}

	return func(c *fiber.Ctx) error {
		ip := c.IP()
		if !store.allow(ip) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many requests. Please try again later.",
				},
			})
		}
		return c.Next()
	}
}

// rateLimitStore is an in-memory, per-IP, fixed-window rate-limit store.
type rateLimitStore struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	data   map[string]*windowEntry
}

type windowEntry struct {
	count   int
	resetAt time.Time
}

// allow returns true if the given key is below the rate limit for the current window.
func (s *rateLimitStore) allow(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	entry, exists := s.data[key]
	if !exists || now.After(entry.resetAt) {
		s.data[key] = &windowEntry{
			count:   1,
			resetAt: now.Add(s.window),
		}
		return true
	}

	if entry.count >= s.max {
		return false
	}

	entry.count++
	return true
}
