package service

import (
	"sync"
	"time"
)

const (
	// MaxDownloadsPerHour is the maximum number of template downloads per user per hour.
	MaxDownloadsPerHour = 10
	// RateLimitWindow is the duration of the rate limit window.
	RateLimitWindow = time.Hour
)

type windowEntry struct {
	count   int
	resetAt time.Time
}

// RateLimiter tracks download attempts per user with fixed 1-hour windows.
type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*windowEntry
}

// NewRateLimiter creates a new RateLimiter.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		attempts: make(map[string]*windowEntry),
	}
}

// Allow checks if the user is allowed to make a request.
// Returns true if allowed, false if rate limited.
func (r *RateLimiter) Allow(userID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	entry, exists := r.attempts[userID]

	if !exists || now.After(entry.resetAt) {
		r.attempts[userID] = &windowEntry{
			count:   1,
			resetAt: now.Add(RateLimitWindow),
		}
		return true
	}

	if entry.count >= MaxDownloadsPerHour {
		return false
	}

	entry.count++
	return true
}

// Remaining returns the number of remaining requests for a user in the current window.
func (r *RateLimiter) Remaining(userID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	entry, exists := r.attempts[userID]

	if !exists || now.After(entry.resetAt) {
		return MaxDownloadsPerHour
	}

	remaining := MaxDownloadsPerHour - entry.count
	if remaining < 0 {
		return 0
	}
	return remaining
}
