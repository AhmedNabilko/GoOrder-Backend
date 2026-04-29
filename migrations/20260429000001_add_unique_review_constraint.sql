-- +goose Up
ALTER TABLE reviews
ADD CONSTRAINT unique_user_review_per_reviewable
UNIQUE (user_id, reviewable_id, reviewable_type)
WHERE deleted_at IS NULL;

-- +goose Down
ALTER TABLE reviews
DROP CONSTRAINT IF EXISTS unique_user_review_per_reviewable;
