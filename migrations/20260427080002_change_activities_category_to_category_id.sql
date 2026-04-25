-- +goose Up
-- +goose StatementBegin

-- 5) Drop legacy category column + constraint + index (if present)
ALTER TABLE activities
    DROP CONSTRAINT IF EXISTS activities_category_check;

DROP INDEX IF EXISTS idx_activities_category;

ALTER TABLE activities
    DROP COLUMN IF EXISTS category;

-- 1) Add new category_id column (nullable during backfill)
ALTER TABLE activities
    ADD COLUMN IF NOT EXISTS category_id UUID NOT NULL ;

ALTER TABLE activities
    ADD CONSTRAINT activities_category_id_fk
        FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_activities_category_id ON activities (category_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Recreate legacy category column (best-effort) and remove FK
ALTER TABLE activities
    ADD COLUMN IF NOT EXISTS category VARCHAR(20);

UPDATE activities a
SET category = upper(c.slug)
FROM categories c
WHERE a.category_id = c.id
  AND c.slug IN ('sports', 'music', 'art', 'education', 'entertainment');

ALTER TABLE activities
    ALTER COLUMN category SET NOT NULL;

ALTER TABLE activities
    ADD CONSTRAINT activities_category_check
        CHECK (category IN ('SPORTS', 'MUSIC', 'ART', 'EDUCATION', 'ENTERTAINMENT'));

CREATE INDEX IF NOT EXISTS idx_activities_category ON activities (category);

ALTER TABLE activities
    DROP CONSTRAINT IF EXISTS activities_category_id_fk;

DROP INDEX IF EXISTS idx_activities_category_id;

ALTER TABLE activities
    DROP COLUMN IF EXISTS category_id;

-- +goose StatementEnd

