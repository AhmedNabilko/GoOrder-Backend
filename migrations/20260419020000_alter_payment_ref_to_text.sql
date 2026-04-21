-- +goose Up
ALTER TABLE orders ALTER COLUMN payment_ref TYPE text;

-- +goose Down
ALTER TABLE orders ALTER COLUMN payment_ref TYPE varchar(255);