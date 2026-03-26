-- +goose Up
-- +goose StatementBegin

-- Drop existing FK constraint on stores.category_id -> store_categories (if present)
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'stores'::regclass
          AND contype = 'f'
          AND confrelid = 'store_categories'::regclass
    LOOP
        EXECUTE 'ALTER TABLE stores DROP CONSTRAINT ' || quote_ident(r.conname);
    END LOOP;
END $$;

-- Add new FK pointing to categories table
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

-- Drop legacy delivery_radius column if present
ALTER TABLE stores DROP COLUMN IF EXISTS delivery_radius;

-- Make latitude and longitude nullable
ALTER TABLE stores ALTER COLUMN latitude DROP NOT NULL;
ALTER TABLE stores ALTER COLUMN longitude DROP NOT NULL;

-- Add store_ui_type
ALTER TABLE stores
    ADD COLUMN IF NOT EXISTS store_ui_type VARCHAR(10) NOT NULL DEFAULT 'normal';

ALTER TABLE stores
    DROP CONSTRAINT IF EXISTS stores_store_ui_type_check;

ALTER TABLE stores
    ADD CONSTRAINT stores_store_ui_type_check CHECK (store_ui_type IN ('normal', 'quick'));

-- Drop old city index/constraint paths from legacy schema
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = CURRENT_SCHEMA()
          AND table_name = 'stores'
          AND column_name = 'city'
    ) THEN
        ALTER TABLE stores ALTER COLUMN city DROP NOT NULL;
    END IF;
END $$;
DROP INDEX IF EXISTS idx_stores_city;

-- Drop old check constraints that referenced removed/changed columns
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_delivery_radius_positive;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_latitude_range;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_longitude_range;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE stores DROP CONSTRAINT IF EXISTS fk_stores_category_id;

ALTER TABLE stores
    ADD CONSTRAINT stores_category_id_fkey
    FOREIGN KEY (category_id) REFERENCES store_categories(id) ON DELETE RESTRICT;

ALTER TABLE stores ADD COLUMN IF NOT EXISTS delivery_radius DECIMAL(5,2);

ALTER TABLE stores ALTER COLUMN latitude SET NOT NULL;
ALTER TABLE stores ALTER COLUMN longitude SET NOT NULL;

ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_store_ui_type_check;
ALTER TABLE stores DROP COLUMN IF EXISTS store_ui_type;

CREATE INDEX IF NOT EXISTS idx_stores_city ON stores (city) WHERE deleted_at IS NULL;

ALTER TABLE stores ADD CONSTRAINT stores_latitude_range CHECK (latitude BETWEEN -90 AND 90);
ALTER TABLE stores ADD CONSTRAINT stores_longitude_range CHECK (longitude BETWEEN -180 AND 180);

-- +goose StatementEnd
