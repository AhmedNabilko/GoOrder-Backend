-- +goose Up

CREATE TABLE zone_translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    zone_id UUID NOT NULL,
    field VARCHAR(100) NOT NULL,
    lang VARCHAR(10) NOT NULL,
    value TEXT NOT NULL
);

CREATE INDEX idx_zone_translations_zone_id ON zone_translations (zone_id);
CREATE INDEX idx_zone_translations_field_lang_value ON zone_translations (field, lang, value);
CREATE UNIQUE INDEX uniq_zone_translations_zone_field_lang ON zone_translations (zone_id, field, lang);
ALTER TABLE zone_translations ADD CONSTRAINT fk_zone_translations_zone FOREIGN KEY (zone_id) REFERENCES zones(id) ON UPDATE CASCADE ON DELETE CASCADE;

-- Migrate existing zone names into translations (use 'en' as default language)
INSERT INTO zone_translations (id, created_at, updated_at, zone_id, field, lang, value)
SELECT gen_random_uuid(), created_at, updated_at, id, 'name', 'en', name FROM zones WHERE name IS NOT NULL;

-- Drop name indexes and column from zones
DROP INDEX IF EXISTS idx_zones_name_ops;
DROP INDEX IF EXISTS idx_zones_name;
ALTER TABLE zones DROP COLUMN IF EXISTS name;

-- +goose Down

-- Recreate the name column on zones
ALTER TABLE zones ADD COLUMN IF NOT EXISTS name VARCHAR(255);

-- Restore names from translations (prefer 'en')
UPDATE zones SET name = zt.value
FROM (
    SELECT zone_id, value FROM zone_translations WHERE field = 'name' AND lang = 'en'
) zt
WHERE zones.id = zt.zone_id;

-- Recreate index on zones.name
CREATE INDEX IF NOT EXISTS idx_zones_name ON zones (name);

-- Drop translations table
DROP TABLE IF EXISTS zone_translations;
