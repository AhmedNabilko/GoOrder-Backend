-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS activities (
    id         UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    category   VARCHAR(20)   NOT NULL,
    price      DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    date       TIMESTAMPTZ   NOT NULL,
    address    TEXT          NOT NULL,
    city_id    UUID          NOT NULL REFERENCES cities(id) ON DELETE RESTRICT,
    map_url    TEXT,
    is_active  BOOLEAN       NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT activities_category_check CHECK (category IN ('SPORTS', 'MUSIC', 'ART', 'EDUCATION', 'ENTERTAINMENT'))
);

CREATE INDEX IF NOT EXISTS idx_activities_category ON activities (category);
CREATE INDEX IF NOT EXISTS idx_activities_city_id ON activities (city_id);
CREATE INDEX IF NOT EXISTS idx_activities_date ON activities (date);
CREATE INDEX IF NOT EXISTS idx_activities_is_active ON activities (is_active);

CREATE OR REPLACE TRIGGER update_activities_updated_at
    BEFORE UPDATE ON activities
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TABLE IF NOT EXISTS activity_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    activity_id UUID         NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT activity_translations_unique UNIQUE (activity_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_activity_translations_activity_id ON activity_translations (activity_id);

CREATE OR REPLACE TRIGGER update_activity_translations_updated_at
    BEFORE UPDATE ON activity_translations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TABLE IF NOT EXISTS activity_images (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    activity_id UUID        NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    image_url   TEXT        NOT NULL,
    is_default  BOOLEAN     NOT NULL DEFAULT false,
    sort_order  INTEGER     NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_activity_images_activity_id ON activity_images (activity_id);

CREATE OR REPLACE TRIGGER update_activity_images_updated_at
    BEFORE UPDATE ON activity_images
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS activity_images;
DROP TABLE IF EXISTS activity_translations;
DROP TABLE IF EXISTS activities;
-- +goose StatementEnd
