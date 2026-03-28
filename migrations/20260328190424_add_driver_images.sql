-- +goose Up

ALTER TABLE driver_profiles
ADD COLUMN id_image_front TEXT,
ADD COLUMN id_image_back TEXT,
ADD COLUMN driving_licence_image TEXT;

-- +goose Down

ALTER TABLE driver_profiles
DROP COLUMN IF EXISTS driving_licence_image,
DROP COLUMN IF EXISTS id_image_back,
DROP COLUMN IF EXISTS id_image_front;
