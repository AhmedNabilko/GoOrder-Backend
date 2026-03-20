-- +goose Up
-- +goose StatementBegin

-- Create ENUM type for store status
CREATE TYPE store_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');

-- Create stores table
CREATE TABLE IF NOT EXISTS stores (
    id                              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id                        UUID         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    category_id                     UUID         NOT NULL REFERENCES store_categories(id) ON DELETE RESTRICT,
    status                          store_status NOT NULL DEFAULT 'pending',
    rejection_reason                TEXT,
    is_open                         BOOLEAN      NOT NULL DEFAULT false,
    
    phone                           VARCHAR(20)  NOT NULL,
    email                           VARCHAR(255),
    
    address                         TEXT         NOT NULL,
    city                            VARCHAR(100) NOT NULL,
    state                           VARCHAR(100),
    country                         VARCHAR(100) NOT NULL,
    postal_code                     VARCHAR(20),
    
    latitude                        DECIMAL(10,8) NOT NULL,
    longitude                       DECIMAL(11,8) NOT NULL,
    
    delivery_radius_km              DECIMAL(5,2)  NOT NULL DEFAULT 5.0,
    delivery_fee                    DECIMAL(10,2) NOT NULL DEFAULT 0.0,
    minimum_order                   DECIMAL(10,2) NOT NULL DEFAULT 0.0,
    estimated_delivery_time_minutes INT           NOT NULL DEFAULT 30,
    
    operating_hours                 JSONB,
    
    logo_url                        TEXT,
    cover_url                       TEXT,
    
    rating                          DECIMAL(3,2)  DEFAULT 0.0,
    total_reviews                   INT           NOT NULL DEFAULT 0,
    total_orders                    INT           NOT NULL DEFAULT 0,
    is_featured                     BOOLEAN       NOT NULL DEFAULT false,
    
    created_at                      TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                      TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at                      TIMESTAMPTZ,
    
    CONSTRAINT stores_owner_unique UNIQUE (owner_id),
    CONSTRAINT stores_latitude_range CHECK (latitude BETWEEN -90 AND 90),
    CONSTRAINT stores_longitude_range CHECK (longitude BETWEEN -180 AND 180),
    CONSTRAINT stores_delivery_radius_positive CHECK (delivery_radius_km > 0),
    CONSTRAINT stores_delivery_fee_nonnegative CHECK (delivery_fee >= 0),
    CONSTRAINT stores_minimum_order_nonnegative CHECK (minimum_order >= 0),
    CONSTRAINT stores_rating_range CHECK (rating BETWEEN 0 AND 5)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_stores_owner_id      ON stores (owner_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_category_id   ON stores (category_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_status        ON stores (status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_is_open       ON stores (is_open) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_city          ON stores (city) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_latitude      ON stores (latitude) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_longitude     ON stores (longitude) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_is_featured   ON stores (is_featured) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stores_deleted_at    ON stores (deleted_at);

-- Composite index for geolocation queries
CREATE INDEX IF NOT EXISTS idx_stores_location ON stores (latitude, longitude) WHERE deleted_at IS NULL AND status = 'approved';

CREATE OR REPLACE TRIGGER update_stores_updated_at
    BEFORE UPDATE ON stores
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS stores;
DROP TYPE IF EXISTS store_status;
-- +goose StatementEnd
