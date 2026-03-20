-- +goose Up
-- +goose StatementBegin

INSERT INTO store_categories (slug, name_en, name_ar, sort_order, is_active) VALUES
('restaurant', 'Restaurants', 'مطاعم', 1, true),
('fast-food', 'Fast Food', 'وجبات سريعة', 2, true),
('cafe', 'Cafés & Coffee', 'مقاهي', 3, true),
('grocery', 'Groceries', 'بقالة', 4, true),
('pharmacy', 'Pharmacy', 'صيدلية', 5, true),
('bakery', 'Bakery', 'مخبز', 6, true),
('desserts', 'Desserts', 'حلويات', 7, true),
('flowers', 'Flowers & Gifts', 'ورود وهدايا', 8, true)
ON CONFLICT (slug) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM store_categories WHERE slug IN (
    'restaurant',
    'fast-food',
    'cafe',
    'grocery',
    'pharmacy',
    'bakery',
    'desserts',
    'flowers'
);

-- +goose StatementEnd
