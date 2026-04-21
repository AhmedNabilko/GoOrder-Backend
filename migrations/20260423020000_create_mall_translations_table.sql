-- +goose Up
CREATE TABLE IF NOT EXISTS mall_translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mall_id UUID NOT NULL REFERENCES malls(id) ON DELETE CASCADE,
    field VARCHAR(100) NOT NULL,
    lang VARCHAR(10) NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_mall_translations_lookup ON mall_translations(mall_id, field, lang);

-- Backfill EN translations from malls table.
INSERT INTO mall_translations (mall_id, field, lang, value, created_at, updated_at)
SELECT id, 'name', 'en', name, now(), now()
FROM malls
WHERE name IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM mall_translations mt
    WHERE mt.mall_id = malls.id AND mt.field = 'name' AND mt.lang = 'en' AND mt.deleted_at IS NULL
);

INSERT INTO mall_translations (mall_id, field, lang, value, created_at, updated_at)
SELECT id, 'description', 'en', description, now(), now()
FROM malls
WHERE description IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM mall_translations mt
    WHERE mt.mall_id = malls.id AND mt.field = 'description' AND mt.lang = 'en' AND mt.deleted_at IS NULL
);

-- +goose Down
DROP TABLE IF EXISTS mall_translations;
