-- +goose Up

-- Remove legacy single-category relation from stores in favor of many-to-many links.
DROP INDEX IF EXISTS idx_stores_category_id;

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'stores'::regclass
          AND contype = 'f'
          AND conkey = ARRAY[
              (SELECT attnum FROM pg_attribute WHERE attrelid = 'stores'::regclass AND attname = 'category_id')
          ]
    LOOP
        EXECUTE 'ALTER TABLE stores DROP CONSTRAINT ' || quote_ident(r.conname);
    END LOOP;
END $$;
-- +goose StatementEnd

ALTER TABLE stores DROP COLUMN IF EXISTS category_id;

-- +goose Down

ALTER TABLE stores ADD COLUMN IF NOT EXISTS category_id UUID;

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_stores_category_id'
          AND conrelid = 'stores'::regclass
    ) THEN
        ALTER TABLE stores
            ADD CONSTRAINT fk_stores_category_id
            FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT;
    END IF;
END $$;
-- +goose StatementEnd

CREATE INDEX IF NOT EXISTS idx_stores_category_id ON stores (category_id) WHERE deleted_at IS NULL;
