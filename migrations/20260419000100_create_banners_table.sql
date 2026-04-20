-- +goose Up

CREATE TABLE banners (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id       UUID NOT NULL REFERENCES cities(id),
    image_url     TEXT,
    action        TEXT,
    heading       VARCHAR(255),
    description   TEXT,
    overlay_color VARCHAR(32),
    display_order INTEGER,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX idx_banners_city_id ON banners (city_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_city_active_order ON banners (city_id, is_active, display_order, created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_is_active ON banners (is_active) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_deleted_at ON banners (deleted_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_banners_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_banners_updated_at
BEFORE UPDATE ON banners
FOR EACH ROW EXECUTE FUNCTION update_banners_updated_at();

-- +goose Down

DROP TRIGGER IF EXISTS trg_banners_updated_at ON banners;
DROP FUNCTION IF EXISTS update_banners_updated_at();
DROP TABLE IF EXISTS banners;
