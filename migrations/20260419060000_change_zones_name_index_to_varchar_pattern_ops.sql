-- +goose Up
-- index with varchar_pattern_ops btree operator class for efficient prefix LIKE
DROP INDEX IF EXISTS idx_zones_name;
CREATE INDEX idx_zones_name_ops ON zones (name varchar_pattern_ops);

-- +goose Down
DROP INDEX IF EXISTS idx_zones_name_ops;

