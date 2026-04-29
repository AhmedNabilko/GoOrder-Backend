-- +goose Up
ALTER TABLE malls
    ADD COLUMN IF NOT EXISTS zone_id UUID NULL REFERENCES zones(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_malls_zone_id ON malls(zone_id);

-- +goose Down
DROP INDEX IF EXISTS idx_malls_zone_id;
ALTER TABLE malls DROP COLUMN IF EXISTS zone_id;