-- +goose Up
CREATE TABLE zones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    name VARCHAR(255) NOT NULL,
    city_id UUID NOT NULL,
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7)
);

ALTER TABLE zones ADD CONSTRAINT fk_zones_city FOREIGN KEY (city_id) REFERENCES cities(id) ON UPDATE CASCADE ON DELETE CASCADE;
CREATE INDEX idx_zones_name ON zones (name);
CREATE INDEX idx_zones_city_id ON zones (city_id);

-- +goose Down
DROP INDEX IF EXISTS idx_zones_name;
DROP INDEX IF EXISTS idx_zones_city_id;
ALTER TABLE zones DROP CONSTRAINT IF EXISTS fk_zones_city;
DROP TABLE IF EXISTS zones;
