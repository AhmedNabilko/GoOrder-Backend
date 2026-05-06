package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/robaa12/goorder-backend/internal/modules/ai/dto"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

const idempotencyKeyPrefix = "ai:idempotency:"

// IdempotencyStore persists recently processed responses keyed by client-provided
// idempotency keys. Duplicate requests within the TTL window are served from cache
// without re-invoking the LLM or any tools.
type IdempotencyStore interface {
	// Get returns a cached ChatResponse for the given key, or nil if not found.
	Get(ctx context.Context, key string) (*dto.ChatResponse, error)
	// Set stores a ChatResponse under the given key with the configured TTL.
	Set(ctx context.Context, key string, response *dto.ChatResponse) error
}

// RedisIdempotencyStore implements IdempotencyStore using Redis.
type RedisIdempotencyStore struct {
	redis *cache.RedisClient
	ttl   time.Duration
}

// NewRedisIdempotencyStore creates a store with the given TTL.
// A zero TTL defaults to 5 minutes.
func NewRedisIdempotencyStore(redis *cache.RedisClient, ttl time.Duration) *RedisIdempotencyStore {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &RedisIdempotencyStore{redis: redis, ttl: ttl}
}

// Get retrieves a cached ChatResponse; returns nil, nil when not found.
func (s *RedisIdempotencyStore) Get(ctx context.Context, key string) (*dto.ChatResponse, error) {
	raw, err := s.redis.Get(ctx, idempotencyKeyPrefix+key)
	if err != nil {
		return nil, fmt.Errorf("idempotency Get: %w", err)
	}
	if raw == "" {
		return nil, nil
	}
	var resp dto.ChatResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("idempotency unmarshal: %w", err)
	}
	return &resp, nil
}

// Set stores a ChatResponse under the given key for the configured TTL.
func (s *RedisIdempotencyStore) Set(ctx context.Context, key string, response *dto.ChatResponse) error {
	data, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("idempotency marshal: %w", err)
	}
	if err := s.redis.Set(ctx, idempotencyKeyPrefix+key, string(data), s.ttl); err != nil {
		return fmt.Errorf("idempotency Set: %w", err)
	}
	return nil
}
