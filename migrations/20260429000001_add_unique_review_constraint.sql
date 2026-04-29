-- +goose Up
CREATE UNIQUE INDEX unique_user_review_per_reviewable ON reviews(user_id, reviewable_id, reviewable_type) 
WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS unique_user_review_per_reviewable;
