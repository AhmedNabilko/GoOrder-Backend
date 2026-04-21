-- +goose Up
CREATE TABLE IF NOT EXISTS malls (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    map_url TEXT,
    address TEXT NOT NULL,
    opening_hours JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_malls_name ON malls(name);
CREATE INDEX IF NOT EXISTS idx_malls_deleted_at ON malls(deleted_at);

CREATE TABLE IF NOT EXISTS mall_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mall_id UUID NOT NULL REFERENCES malls(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT false,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_mall_images_mall_id ON mall_images(mall_id);
CREATE INDEX IF NOT EXISTS idx_mall_images_default ON mall_images(mall_id, is_default) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS mall_social_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mall_id UUID NOT NULL REFERENCES malls(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL,
    value TEXT NOT NULL,
    custom_name VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_mall_social_links_mall_id ON mall_social_links(mall_id);

ALTER TABLE stores ADD COLUMN IF NOT EXISTS mall_id UUID NULL REFERENCES malls(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_stores_mall_id ON stores(mall_id);

-- +goose Down
DROP INDEX IF EXISTS idx_stores_mall_id;
ALTER TABLE stores DROP COLUMN IF EXISTS mall_id;

DROP TABLE IF EXISTS mall_social_links;
DROP TABLE IF EXISTS mall_images;
DROP TABLE IF EXISTS malls;
