-- +goose Up

CREATE TABLE IF NOT EXISTS store_optional_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_store_optional_categories UNIQUE (store_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_store_optional_categories_store_id ON store_optional_categories(store_id);
CREATE INDEX IF NOT EXISTS idx_store_optional_categories_category_id ON store_optional_categories(category_id);

CREATE TABLE IF NOT EXISTS mall_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mall_id UUID NOT NULL REFERENCES malls(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_mall_categories UNIQUE (mall_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_mall_categories_mall_id ON mall_categories(mall_id);
CREATE INDEX IF NOT EXISTS idx_mall_categories_category_id ON mall_categories(category_id);

-- +goose Down

DROP TABLE IF EXISTS mall_categories;
DROP TABLE IF EXISTS store_optional_categories;
