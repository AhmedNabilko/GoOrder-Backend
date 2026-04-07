-- +goose Up
-- +goose StatementBegin

-- Applications table: registered mobile apps that can receive update checks
CREATE TABLE IF NOT EXISTS applications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    app_key     VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_applications_app_key ON applications (app_key) WHERE deleted_at IS NULL;

-- Update configurations table: one active config per app
CREATE TABLE IF NOT EXISTS update_configurations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    app_id          UUID NOT NULL,
    latest_version  VARCHAR(50) NOT NULL,
    update_enabled  BOOLEAN NOT NULL DEFAULT FALSE,
    update_type     VARCHAR(20) NOT NULL,
    update_message  TEXT,
    last_updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by      UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

-- One active configuration per app (partial unique index, excludes soft-deleted)
CREATE UNIQUE INDEX idx_update_configurations_app_id ON update_configurations (app_id) WHERE deleted_at IS NULL;

-- Foreign key: update_configurations.app_id -> applications.id
ALTER TABLE update_configurations
    ADD CONSTRAINT fk_update_configurations_app_id
    FOREIGN KEY (app_id) REFERENCES applications (id) ON DELETE CASCADE;

-- +goose StatementEnd

-- +goose StatementBegin
-- Seed default applications for existing mobile apps
INSERT INTO applications (app_key, display_name, is_active)
SELECT 'customer-app', 'Customer App', TRUE
WHERE NOT EXISTS (SELECT 1 FROM applications WHERE app_key = 'customer-app' AND deleted_at IS NULL);

INSERT INTO applications (app_key, display_name, is_active)
SELECT 'driver-app', 'Driver App', TRUE
WHERE NOT EXISTS (SELECT 1 FROM applications WHERE app_key = 'driver-app' AND deleted_at IS NULL);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE update_configurations DROP CONSTRAINT IF EXISTS fk_update_configurations_app_id;
DROP TABLE IF EXISTS update_configurations;
DROP TABLE IF EXISTS applications;
-- +goose StatementEnd
