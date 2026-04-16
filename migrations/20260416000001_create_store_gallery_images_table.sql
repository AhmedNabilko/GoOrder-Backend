-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS store_gallery_images (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id    UUID         NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    url         TEXT         NOT NULL,
    sort_order  INT          NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_store_gallery_images_store_id ON store_gallery_images(store_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_store_gallery_images_sort_order ON store_gallery_images(store_id, sort_order) WHERE deleted_at IS NULL;

CREATE OR REPLACE TRIGGER update_store_gallery_images_updated_at
    BEFORE UPDATE ON store_gallery_images
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS store_gallery_images;
-- +goose StatementEnd
