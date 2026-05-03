-- +goose Up
-- Add fixed service fee column for cities.
ALTER TABLE cities
    ADD COLUMN IF NOT EXISTS service_fee_fixed DECIMAL(10,2) NOT NULL DEFAULT 0;

ALTER TABLE cities
    DROP COLUMN IF EXISTS service_fee_rate;

-- +goose Down
ALTER TABLE cities
    DROP COLUMN IF EXISTS service_fee_fixed;

ALTER TABLE cities
    ADD COLUMN IF NOT EXISTS service_fee_rate DECIMAL(5,4) NOT NULL DEFAULT 0;