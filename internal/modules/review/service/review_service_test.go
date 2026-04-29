package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	reviewmodels "github.com/robaa12/goorder-backend/internal/modules/review/models"
)

type mockReviewRepository struct {
	createFn                    func(ctx context.Context, r *reviewmodels.Review) error
	getByReviewableIDFn         func(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int) ([]reviewmodels.Review, int64, error)
	existsByUserAndReviewableFn func(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error)
}

func (m *mockReviewRepository) Create(ctx context.Context, r *reviewmodels.Review) error {
	if m.createFn != nil {
		return m.createFn(ctx, r)
	}
	return nil
}

func (m *mockReviewRepository) GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int) ([]reviewmodels.Review, int64, error) {
	if m.getByReviewableIDFn != nil {
		return m.getByReviewableIDFn(ctx, reviewableID, reviewableType, page, pageSize)
	}
	return nil, 0, errors.New("not implemented")
}

func (m *mockReviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*reviewmodels.Review, error) {
	return nil, errors.New("not implemented")
}

func (m *mockReviewRepository) ExistsByUserAndReviewable(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error) {
	if m.existsByUserAndReviewableFn != nil {
		return m.existsByUserAndReviewableFn(ctx, userID, reviewableID, reviewableType)
	}
	return false, nil
}

func TestReviewServiceCreateReview_SetsStoreType(t *testing.T) {
	storeID := uuid.New()
	userID := uuid.New()

	svc := &ReviewService{
		repo: &mockReviewRepository{
			existsByUserAndReviewableFn: func(ctx context.Context, uid uuid.UUID, rid uuid.UUID, rt string) (bool, error) {
				return false, nil // No existing review
			},
		},
	}

	review, err := svc.CreateReview(context.Background(), storeID, userID, 5, "Great")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if review.ReviewableType != "store" {
		t.Fatalf("expected reviewable type store, got %q", review.ReviewableType)
	}
	if review.ReviewableID != storeID || review.UserID != userID {
		t.Fatalf("expected IDs to be set on created review")
	}
}

func TestReviewServiceListMallReviews_ReturnsPointers(t *testing.T) {
	mallID := uuid.New()
	svc := &ReviewService{
		repo: &mockReviewRepository{
			getByReviewableIDFn: func(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int) ([]reviewmodels.Review, int64, error) {
				if reviewableType != "mall" {
					t.Fatalf("expected type mall, got %q", reviewableType)
				}
				return []reviewmodels.Review{{Rating: 4, Comment: "Nice"}, {Rating: 5, Comment: "Excellent"}}, 2, nil
			},
		},
	}

	items, total, err := svc.ListMallReviews(context.Background(), mallID, 1, 10)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total 2, got %d", total)
	}
	if len(items) != 2 || items[0] == nil || items[1] == nil {
		t.Fatalf("expected pointer slice with 2 items")
	}
	if items[0].Comment != "Nice" || items[1].Comment != "Excellent" {
		t.Fatalf("unexpected comments in response")
	}
}

func TestReviewServiceCreateReview_DuplicateReviewRejected(t *testing.T) {
	storeID := uuid.New()
	userID := uuid.New()

	svc := &ReviewService{
		repo: &mockReviewRepository{
			existsByUserAndReviewableFn: func(ctx context.Context, uid uuid.UUID, rid uuid.UUID, rt string) (bool, error) {
				return true, nil // Review already exists
			},
		},
	}

	review, err := svc.CreateReview(context.Background(), storeID, userID, 5, "Great")
	if err == nil {
		t.Fatalf("expected error for duplicate review, got nil")
	}
	if review != nil {
		t.Fatalf("expected nil review when duplicate exists")
	}
	// Check that a Conflict error is returned
	if err.Error() != "You have already reviewed this store" {
		t.Fatalf("expected conflict error, got: %v", err)
	}
}
