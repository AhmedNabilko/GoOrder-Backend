-- +goose Up
-- +goose StatementBegin
ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS href  TEXT,
    ADD COLUMN IF NOT EXISTS color VARCHAR(50);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE categories
    DROP COLUMN IF EXISTS href,
    DROP COLUMN IF EXISTS color;
-- +goose StatementEnd
