-- +goose Up
DELETE FROM users
WHERE phone IS NULL OR phone = '';

ALTER TABLE users
    ALTER COLUMN phone SET NOT NULL;

-- +goose Down
ALTER TABLE users
    ALTER COLUMN phone DROP NOT NULL;
