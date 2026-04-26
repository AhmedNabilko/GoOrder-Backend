-- +goose Up
-- Create user_fcm_tokens table
CREATE TABLE IF NOT EXISTS user_fcm_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token TEXT NOT NULL,
    platform VARCHAR(20), -- android, ios, web
    device_name VARCHAR(100),
    last_active_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE(user_id, token) -- prevent duplicate tokens per user
);

-- Create indexes
CREATE INDEX idx_user_fcm_tokens_user_id ON user_fcm_tokens(user_id);
CREATE INDEX idx_user_fcm_tokens_token ON user_fcm_tokens(token);
CREATE INDEX idx_user_fcm_tokens_last_active ON user_fcm_tokens(last_active_at);
CREATE INDEX idx_user_fcm_tokens_deleted_at ON user_fcm_tokens(deleted_at);

-- +goose Down
-- Recreate the fcm_tokens column
ALTER TABLE users ADD COLUMN fcm_tokens TEXT[];

-- Migrate data back from user_fcm_tokens table
UPDATE users
SET fcm_tokens = (
    SELECT array_agg(token ORDER BY created_at)
    FROM user_fcm_tokens
    WHERE user_fcm_tokens.user_id = users.id
    AND user_fcm_tokens.deleted_at IS NULL
);

-- Drop the table
DROP TABLE IF EXISTS user_fcm_tokens;
