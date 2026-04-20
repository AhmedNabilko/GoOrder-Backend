-- +goose Up
-- Add zone_id column to stores and foreign key constraint
ALTER TABLE stores
    ADD COLUMN zone_id uuid;

CREATE INDEX IF NOT EXISTS idx_stores_zone_id ON stores(zone_id);

ALTER TABLE stores
    ADD CONSTRAINT fk_stores_zone_id
    FOREIGN KEY (zone_id)
    REFERENCES zones (id)
    ON UPDATE CASCADE
    ON DELETE SET NULL;

-- +goose Down
ALTER TABLE stores DROP CONSTRAINT IF EXISTS fk_stores_zone_id;
DROP INDEX IF EXISTS idx_stores_zone_id;
ALTER TABLE stores DROP COLUMN IF EXISTS zone_id;

-- Note: zone_id is nullable to allow existing stores without assigned zones.
