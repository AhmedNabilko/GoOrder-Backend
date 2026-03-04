-- +goose Up
-- +goose StatementBegin
-- Convert TIMESTAMP columns to TIMESTAMPTZ for correct timezone-aware storage.
-- Also drop the redundant index on (provider, provider_user_id) because the
-- UNIQUE constraint already creates an implicit index on those columns.
ALTER TABLE oauth_providers
    ALTER COLUMN expires_at  TYPE TIMESTAMPTZ USING expires_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at  TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
    ALTER COLUMN updated_at  TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC';

DROP INDEX IF EXISTS idx_oauth_providers_provider;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE oauth_providers
    ALTER COLUMN expires_at  TYPE TIMESTAMP USING expires_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at  TYPE TIMESTAMP USING created_at AT TIME ZONE 'UTC',
    ALTER COLUMN updated_at  TYPE TIMESTAMP USING updated_at AT TIME ZONE 'UTC';

CREATE INDEX IF NOT EXISTS idx_oauth_providers_provider ON oauth_providers(provider, provider_user_id);
-- +goose StatementEnd
