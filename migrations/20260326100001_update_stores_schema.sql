-- Migration: update stores schema
-- 1. Change category_id FK from store_categories to categories
-- 2. Drop delivery_radius column
-- 3. Make latitude and longitude nullable
-- 4. Add store_ui_type column

-- Drop existing FK constraint on stores.category_id → store_categories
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
ALTER TABLE stores
    ADD CONSTRAINT fk_stores_category_id
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT;

-- Drop delivery_radius column (was delivery_radius_km)
ALTER TABLE stores DROP COLUMN IF EXISTS delivery_radius;

-- Make latitude and longitude nullable
ALTER TABLE stores ALTER COLUMN latitude DROP NOT NULL;
ALTER TABLE stores ALTER COLUMN longitude DROP NOT NULL;

-- Add store_ui_type column
ALTER TABLE stores
    ADD COLUMN IF NOT EXISTS store_ui_type VARCHAR(10) NOT NULL DEFAULT 'normal'
    CHECK (store_ui_type IN ('normal', 'quick'));

-- Drop old city string column (replaced by city_id FK)
ALTER TABLE stores ALTER COLUMN city DROP NOT NULL;
DROP INDEX IF EXISTS idx_stores_city;

-- Drop old check constraints that referenced removed columns
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_delivery_radius_positive;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_latitude_range;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS stores_longitude_range;
