-- +goose Up
CREATE TABLE user_cards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_number varchar(19) NOT NULL,
    card_holder_name varchar(255) NOT NULL,
    expiry_month int NOT NULL,
    expiry_year int NOT NULL,
    cvv varchar(4) NOT NULL,
    brand varchar(50) NOT NULL,
    is_default boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE INDEX idx_user_cards_user_id ON user_cards(user_id);

-- +goose Down
DROP TABLE IF EXISTS user_cards;