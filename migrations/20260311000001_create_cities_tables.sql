-- +goose Up

CREATE TABLE cities (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image_url        TEXT,
    country_code     VARCHAR(10)    NOT NULL,
    country_name     VARCHAR(100)   NOT NULL,
    currency_code    VARCHAR(10)    NOT NULL,
    latitude         DECIMAL(10,7)  NOT NULL,
    longitude        DECIMAL(10,7)  NOT NULL,
    boundary_polygon JSONB,
    status           BOOLEAN        NOT NULL DEFAULT TRUE,
    is_delivery_enabled BOOLEAN     NOT NULL DEFAULT TRUE,
    base_delivery_fee   DECIMAL(10,2) NOT NULL DEFAULT 0,
    service_fee_rate    DECIMAL(5,4)  NOT NULL DEFAULT 0,
    support_phone    VARCHAR(20),
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX idx_cities_status ON cities (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_cities_is_delivery_enabled ON cities (is_delivery_enabled) WHERE deleted_at IS NULL;
CREATE INDEX idx_cities_deleted_at ON cities (deleted_at);

CREATE TABLE city_translations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id    UUID         NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_city_translations UNIQUE (city_id, field, lang)
);

CREATE INDEX idx_city_translations_city_id    ON city_translations (city_id);
CREATE INDEX idx_city_translations_field_lang ON city_translations (field, lang);
CREATE INDEX idx_city_translations_value      ON city_translations (value);
CREATE INDEX idx_city_translations_deleted_at ON city_translations (deleted_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_cities_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_cities_updated_at
BEFORE UPDATE ON cities
FOR EACH ROW EXECUTE FUNCTION update_cities_updated_at();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_city_translations_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_city_translations_updated_at
BEFORE UPDATE ON city_translations
FOR EACH ROW EXECUTE FUNCTION update_city_translations_updated_at();

-- +goose Down

DROP TRIGGER IF EXISTS trg_city_translations_updated_at ON city_translations;
DROP TRIGGER IF EXISTS trg_cities_updated_at ON cities;
DROP FUNCTION IF EXISTS update_city_translations_updated_at();
DROP FUNCTION IF EXISTS update_cities_updated_at();
DROP TABLE IF EXISTS city_translations;
DROP TABLE IF EXISTS cities;
