-- +goose Up
-- Create favorites table to store user's favorite stores and malls
CREATE TABLE favorites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id UUID NOT NULL,
    entity_id UUID NOT NULL,
    entity_type VARCHAR(10) NOT NULL,
    entity_name VARCHAR(255) NOT NULL,
    entity_image TEXT,
    CONSTRAINT fk_favorites_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS favorites;