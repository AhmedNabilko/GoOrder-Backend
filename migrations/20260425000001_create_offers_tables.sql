-- Migration: create offers and related tables
-- Creates: offers, offers_coupons, offers_bundles, offers_bundle_products, offer_usages

-- +goose Up

-- Main offers table (name/description moved to offer_translations)
CREATE TABLE IF NOT EXISTS offers (
    id UUID PRIMARY KEY,
    store_id UUID NOT NULL,
    type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    discount_type VARCHAR(30) NOT NULL,
    value NUMERIC(10,2),
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ,
    max_of_usages INTEGER,
    max_per_user INTEGER,
    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

ALTER TABLE offers
    ADD CONSTRAINT fk_offers_store FOREIGN KEY (store_id) REFERENCES stores(id) ON DELETE CASCADE;

ALTER TABLE offers
    ADD CONSTRAINT fk_offers_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_offers_store_id ON offers(store_id);
CREATE INDEX IF NOT EXISTS idx_offers_status ON offers(status);
CREATE INDEX IF NOT EXISTS idx_offers_start_at ON offers(start_at);

-- Coupons table
CREATE TABLE IF NOT EXISTS offers_coupons (
    id UUID PRIMARY KEY,
    offer_id UUID NOT NULL UNIQUE,
    code VARCHAR(100) NOT NULL
);

ALTER TABLE offers_coupons
    ADD CONSTRAINT fk_coupons_offer FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE CASCADE;

-- Unique case-insensitive index for coupon code (use lower)
CREATE UNIQUE INDEX IF NOT EXISTS idx_offers_coupons_code_lower ON offers_coupons (lower(code));

-- Bundles table
CREATE TABLE IF NOT EXISTS offers_bundles (
    id UUID PRIMARY KEY,
    offer_id UUID NOT NULL UNIQUE
);

ALTER TABLE offers_bundles
    ADD CONSTRAINT fk_bundles_offer FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE CASCADE;

-- Bundle products (many-to-many with quantity)
CREATE TABLE IF NOT EXISTS offers_bundle_products (
    bundle_id UUID NOT NULL,
    product_id UUID NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (bundle_id, product_id)
);

ALTER TABLE offers_bundle_products
    ADD CONSTRAINT fk_bundle_products_bundle FOREIGN KEY (bundle_id) REFERENCES offers_bundles(id) ON DELETE CASCADE;

ALTER TABLE offers_bundle_products
    ADD CONSTRAINT fk_bundle_products_product FOREIGN KEY (product_id) REFERENCES menu_items(id) ON DELETE RESTRICT;

ALTER TABLE offers_bundle_products
    ADD CONSTRAINT chk_bundle_product_quantity CHECK (quantity >= 1);

CREATE INDEX IF NOT EXISTS idx_offers_bundle_products_bundle ON offers_bundle_products(bundle_id);

-- Offer usages table
CREATE TABLE IF NOT EXISTS offer_usages (
    id UUID PRIMARY KEY,
    offer_id UUID NOT NULL,
    user_id UUID NOT NULL,
    order_id UUID,
    used_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE offer_usages
    ADD CONSTRAINT fk_offer_usages_offer FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE CASCADE;

ALTER TABLE offer_usages
    ADD CONSTRAINT fk_offer_usages_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE offer_usages
    ADD CONSTRAINT fk_offer_usages_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_offer_usages_offer ON offer_usages(offer_id);
CREATE INDEX IF NOT EXISTS idx_offer_usages_user ON offer_usages(user_id);

-- +goose Down

DROP INDEX IF EXISTS idx_offer_usages_user;
DROP INDEX IF EXISTS idx_offer_usages_offer;
DROP TABLE IF EXISTS offer_usages;

DROP INDEX IF EXISTS idx_offers_bundle_products_bundle;
ALTER TABLE IF EXISTS offers_bundle_products DROP CONSTRAINT IF EXISTS fk_bundle_products_product;
ALTER TABLE IF EXISTS offers_bundle_products DROP CONSTRAINT IF EXISTS fk_bundle_products_bundle;
DROP TABLE IF EXISTS offers_bundle_products;

ALTER TABLE IF EXISTS offers_bundles DROP CONSTRAINT IF EXISTS fk_bundles_offer;
DROP TABLE IF EXISTS offers_bundles;

DROP INDEX IF EXISTS idx_offers_coupons_code_lower;
ALTER TABLE IF EXISTS offers_coupons DROP CONSTRAINT IF EXISTS fk_coupons_offer;
DROP TABLE IF EXISTS offers_coupons;

DROP INDEX IF EXISTS idx_offers_start_at;
DROP INDEX IF EXISTS idx_offers_status;
DROP INDEX IF EXISTS idx_offers_store_id;
ALTER TABLE IF EXISTS offers DROP CONSTRAINT IF EXISTS fk_offers_created_by;
ALTER TABLE IF EXISTS offers DROP CONSTRAINT IF EXISTS fk_offers_store;
DROP TABLE IF EXISTS offers;
