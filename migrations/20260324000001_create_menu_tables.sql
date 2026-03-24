-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS menu_items (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id         UUID         NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    category_id      UUID         REFERENCES categories(id) ON DELETE SET NULL,
    base_price       DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    compare_at_price DECIMAL(10,2),
    is_available     BOOLEAN      NOT NULL DEFAULT true,
    is_active        BOOLEAN      NOT NULL DEFAULT true,
    sort_order       INTEGER      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_items_store_id    ON menu_items (store_id);
CREATE INDEX IF NOT EXISTS idx_menu_items_category_id ON menu_items (category_id);
CREATE INDEX IF NOT EXISTS idx_menu_items_is_available ON menu_items (is_available);
CREATE INDEX IF NOT EXISTS idx_menu_items_is_active   ON menu_items (is_active);

CREATE OR REPLACE TRIGGER update_menu_items_updated_at
    BEFORE UPDATE ON menu_items
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- EAV translations
CREATE TABLE IF NOT EXISTS menu_item_translations (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id UUID         NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    field        VARCHAR(100) NOT NULL,
    lang         VARCHAR(10)  NOT NULL,
    value        TEXT         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ,
    CONSTRAINT menu_item_translations_unique UNIQUE (menu_item_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_menu_item_translations_item_id ON menu_item_translations (menu_item_id);

-- Images (multiple per item, one primary)
CREATE TABLE IF NOT EXISTS menu_item_images (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id UUID        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    url          TEXT        NOT NULL,
    is_primary   BOOLEAN     NOT NULL DEFAULT false,
    sort_order   INTEGER     NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_images_item_id ON menu_item_images (menu_item_id);

-- Option groups (variants = required, options = optional)
CREATE TABLE IF NOT EXISTS menu_item_option_groups (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id   UUID        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    is_required    BOOLEAN     NOT NULL DEFAULT false,
    min_selections INTEGER     NOT NULL DEFAULT 0,
    max_selections INTEGER,
    sort_order     INTEGER     NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_option_groups_item_id ON menu_item_option_groups (menu_item_id);

CREATE OR REPLACE TRIGGER update_menu_item_option_groups_updated_at
    BEFORE UPDATE ON menu_item_option_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Option group translations (EAV)
CREATE TABLE IF NOT EXISTS menu_item_option_group_translations (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_group_id UUID         NOT NULL REFERENCES menu_item_option_groups(id) ON DELETE CASCADE,
    field           VARCHAR(100) NOT NULL,
    lang            VARCHAR(10)  NOT NULL,
    value           TEXT         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT option_group_translations_unique UNIQUE (option_group_id, field, lang)
);

-- Option values
CREATE TABLE IF NOT EXISTS menu_item_option_values (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_group_id  UUID         NOT NULL REFERENCES menu_item_option_groups(id) ON DELETE CASCADE,
    price_adjustment DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    is_available     BOOLEAN      NOT NULL DEFAULT true,
    sort_order       INTEGER      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_option_values_group_id ON menu_item_option_values (option_group_id);

CREATE OR REPLACE TRIGGER update_menu_item_option_values_updated_at
    BEFORE UPDATE ON menu_item_option_values
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Option value translations (EAV)
CREATE TABLE IF NOT EXISTS menu_item_option_value_translations (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_value_id UUID         NOT NULL REFERENCES menu_item_option_values(id) ON DELETE CASCADE,
    field           VARCHAR(100) NOT NULL,
    lang            VARCHAR(10)  NOT NULL,
    value           TEXT         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT option_value_translations_unique UNIQUE (option_value_id, field, lang)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS menu_item_option_value_translations;
DROP TABLE IF EXISTS menu_item_option_values;
DROP TABLE IF EXISTS menu_item_option_group_translations;
DROP TABLE IF EXISTS menu_item_option_groups;
DROP TABLE IF EXISTS menu_item_images;
DROP TABLE IF EXISTS menu_item_translations;
DROP TABLE IF EXISTS menu_items;
-- +goose StatementEnd
