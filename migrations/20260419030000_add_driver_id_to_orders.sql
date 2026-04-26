-- +goose Up
ALTER TABLE orders ADD COLUMN driver_id uuid REFERENCES users(id);
CREATE INDEX idx_orders_driver_id ON orders(driver_id);

-- +goose Down
DROP INDEX IF EXISTS idx_orders_driver_id;
ALTER TABLE orders DROP COLUMN IF EXISTS driver_id;