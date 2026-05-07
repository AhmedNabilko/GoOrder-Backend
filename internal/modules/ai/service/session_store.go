package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/robaa12/goorder-backend/internal/pkg/cache"
	"github.com/rs/zerolog/log"
)

// SessionMessage represents a single turn in a conversation thread.
// Role is one of "user", "assistant", or "tool".
type SessionMessage struct {
	Role       string         `json:"role"`
	Content    string         `json:"content"`
	ToolCalls  []ToolCallEntry `json:"tool_calls,omitempty"`
	ToolName   string         `json:"tool_name,omitempty"`    // for role="tool"
	ToolCallID string         `json:"tool_call_id,omitempty"` // for role="tool"
}

// ToolCallEntry mirrors the LLM's tool_call object stored in session history.
type ToolCallEntry struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// PendingIntent records the user's original request while waiting for a missing
// parameter (slot-filling). It is stored in the session and restored on follow-up.
type PendingIntent struct {
	OriginalQuery string            `json:"original_query"`
	IntentName    string            `json:"intent_name"`
	MissingFields []string          `json:"missing_fields"`
	CollectedData map[string]string `json:"collected_data"`
}

// ConversationSession is the Redis-persisted state for an active AI conversation.
type ConversationSession struct {
	ConversationID string           `json:"conversation_id"`
	UserID         string           `json:"user_id"`
	Messages       []SessionMessage `json:"messages"`
	PendingIntent  *PendingIntent   `json:"pending_intent,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

// SessionStore defines the contract for persisting conversation sessions.
type SessionStore interface {
	// Load retrieves an existing session; returns nil (no error) when not found.
	Load(ctx context.Context, userID, conversationID string) (*ConversationSession, error)
	// Save persists (or refreshes the TTL of) a session.
	Save(ctx context.Context, session *ConversationSession, ttl time.Duration) error
	// Delete removes a session explicitly (e.g. after order completion).
	Delete(ctx context.Context, userID, conversationID string) error
}

// RedisSessionStore implements SessionStore using Redis via the project's cache package.
type RedisSessionStore struct {
	redis      *cache.RedisClient
	maxMessages int
}

// NewRedisSessionStore creates a session store backed by the given Redis client.
// maxMessages is the sliding-window cap on the number of messages kept per session.
func NewRedisSessionStore(redis *cache.RedisClient, maxMessages int) *RedisSessionStore {
	if maxMessages <= 0 {
		maxMessages = 20
	}
	return &RedisSessionStore{redis: redis, maxMessages: maxMessages}
}

func sessionKey(userID, conversationID string) string {
	return fmt.Sprintf("ai:session:%s:%s", userID, conversationID)
}

// Load retrieves a ConversationSession from Redis. Returns nil, nil if not found.
func (s *RedisSessionStore) Load(ctx context.Context, userID, conversationID string) (*ConversationSession, error) {
	raw, err := s.redis.Get(ctx, sessionKey(userID, conversationID))
	if err != nil {
		log.Ctx(ctx).Error().Err(err).Str("conversation_id", conversationID).Msg("ai: failed to load session from redis")
		return nil, fmt.Errorf("session store Load: %w", err)
	}
	if raw == "" {
		return nil, nil
	}
	var session ConversationSession
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, fmt.Errorf("session store unmarshal: %w", err)
	}
	return &session, nil
}

// Save serialises and stores the session in Redis with the given TTL.
// It also applies the sliding-window trim to keep at most maxMessages entries.
func (s *RedisSessionStore) Save(ctx context.Context, session *ConversationSession, ttl time.Duration) error {
	// Apply sliding window: keep only the most recent N messages.
	if len(session.Messages) > s.maxMessages {
		trimIndex := len(session.Messages) - s.maxMessages
		// Ensure we don't start the sequence with an orphaned "tool" response.
		for trimIndex < len(session.Messages) && session.Messages[trimIndex].Role == "tool" {
			trimIndex++
		}
		session.Messages = session.Messages[trimIndex:]
	}
	session.UpdatedAt = time.Now().UTC()

	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("session store marshal: %w", err)
	}
	if err := s.redis.Set(ctx, sessionKey(session.UserID, session.ConversationID), string(data), ttl); err != nil {
		return fmt.Errorf("session store Save: %w", err)
	}
	return nil
}

// Delete removes a session from Redis.
func (s *RedisSessionStore) Delete(ctx context.Context, userID, conversationID string) error {
	if err := s.redis.Del(ctx, sessionKey(userID, conversationID)); err != nil {
		return fmt.Errorf("session store Delete: %w", err)
	}
	return nil
}
