-- +goose Up
-- +goose StatementBegin

ALTER TABLE activities
    ADD COLUMN IF NOT EXISTS zone_id UUID;

ALTER TABLE activities
    ADD CONSTRAINT activities_zone_id_fk
        FOREIGN KEY (zone_id) REFERENCES zones(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_activities_zone_id ON activities (zone_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_activities_zone_id;

ALTER TABLE activities
    DROP CONSTRAINT IF EXISTS activities_zone_id_fk;

ALTER TABLE activities
    DROP COLUMN IF EXISTS zone_id;

-- +goose StatementEnd
