-- +goose Up
-- +goose StatementBegin

ALTER TABLE malls
    ADD COLUMN IF NOT EXISTS city_id UUID NOT NULL REFERENCES cities(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_malls_city_id ON malls(city_id) WHERE deleted_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_malls_city_id;
ALTER TABLE malls DROP COLUMN IF EXISTS city_id;

-- +goose StatementEnd
