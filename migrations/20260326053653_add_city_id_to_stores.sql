-- +goose Up
-- +goose StatementBegin

-- Add city_id column (nullable initially for data migration)
ALTER TABLE stores ADD COLUMN city_id UUID REFERENCES cities(id) ON DELETE RESTRICT;

-- Create index on city_id
CREATE INDEX IF NOT EXISTS idx_stores_city_id ON stores (city_id) WHERE deleted_at IS NULL;

-- Drop the old city column index
DROP INDEX IF EXISTS idx_stores_city;

-- Drop the old city column
ALTER TABLE stores DROP COLUMN IF EXISTS city;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Add back the city column
ALTER TABLE stores ADD COLUMN city VARCHAR(100);

-- Recreate the old index
CREATE INDEX IF NOT EXISTS idx_stores_city ON stores (city) WHERE deleted_at IS NULL;

-- Drop the city_id index
DROP INDEX IF EXISTS idx_stores_city_id;

-- Drop the city_id column
ALTER TABLE stores DROP COLUMN IF EXISTS city_id;

-- +goose StatementEnd
