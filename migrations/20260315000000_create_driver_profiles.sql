-- +goose Up

CREATE TABLE driver_profiles (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    assigned_city_id      UUID         REFERENCES cities(id) ON DELETE SET NULL,
    max_concurrent_orders INT          NOT NULL DEFAULT 0,
    availability_status   VARCHAR(20)  NOT NULL DEFAULT 'offline',
    platform_commission   DECIMAL(5,2),
    vehicle_type          VARCHAR(50),
    license_plate         VARCHAR(50),
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ,
    CONSTRAINT uq_driver_profiles_user_id UNIQUE (user_id)
);

CREATE INDEX idx_driver_profiles_user_id ON driver_profiles (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_driver_profiles_assigned_city_id ON driver_profiles (assigned_city_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_driver_profiles_availability_status ON driver_profiles (availability_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_driver_profiles_deleted_at ON driver_profiles (deleted_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_driver_profiles_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_driver_profiles_updated_at
BEFORE UPDATE ON driver_profiles
FOR EACH ROW EXECUTE FUNCTION update_driver_profiles_updated_at();

-- +goose Down

DROP TRIGGER IF EXISTS trg_driver_profiles_updated_at ON driver_profiles;
DROP FUNCTION IF EXISTS update_driver_profiles_updated_at();
DROP TABLE IF EXISTS driver_profiles;
