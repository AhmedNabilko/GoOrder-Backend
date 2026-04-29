-- +goose Up
-- Alter users table to change phone field from VARCHAR to TEXT
ALTER TABLE users
ALTER COLUMN phone TYPE TEXT;

-- +goose Down
-- Revert users table to change phone field from TEXT to VARCHAR
ALTER TABLE users
ALTER COLUMN phone TYPE VARCHAR(20);
