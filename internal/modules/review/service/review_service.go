package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	reviewedModels "github.com/robaa12/goorder-backend/internal/modules/review/models"
	reviewRepo "github.com/robaa12/goorder-backend/internal/modules/review/repository"
	storeRepo "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
)

type ReviewService struct {
	repo      reviewRepo.ReviewRepository
	storeRepo storeRepo.StoreRepository
	userRepo  *userRepo.UserRepository
}

func NewReviewService(repo reviewRepo.ReviewRepository, storeRepo storeRepo.StoreRepository, userRepo *userRepo.UserRepository) *ReviewService {
	return &ReviewService{repo: repo, storeRepo: storeRepo, userRepo: userRepo}
}

func (s *ReviewService) CreateReview(ctx context.Context, storeID uuid.UUID, userID uuid.UUID, rating int, comment string) (*reviewedModels.Review, error) {
	// Check if user already has a review for this store
	exists, err := s.repo.ExistsByUserAndReviewable(ctx, userID, storeID, "store")
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to check existing review", err)
	}
	if exists {
		return nil, apperrors.Conflict("You have already reviewed this store", nil)
	}

	rv := &reviewedModels.Review{
		UserID:         userID,
		Rating:         rating,
		Comment:        comment,
		ReviewableID:   storeID,
		ReviewableType: "store",
	}
	if err := s.repo.Create(ctx, rv); err != nil {
		return nil, apperrors.InternalServerError("Failed to create review", err)
	}
	return rv, nil
}

func (s *ReviewService) ListReviews(ctx context.Context, storeID uuid.UUID, page, limit int) ([]*reviewedModels.Review, int64, error) {
	items, total, err := s.repo.GetByReviewableID(ctx, storeID, "store", page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*reviewedModels.Review, len(items))
	for i := range items {
		out[i] = &items[i]
	}
	return out, total, nil
}

func (s *ReviewService) CreateMallReview(ctx context.Context, mallID uuid.UUID, userID uuid.UUID, rating int, comment string) (*reviewedModels.Review, error) {
	// Check if user already has a review for this mall
	exists, err := s.repo.ExistsByUserAndReviewable(ctx, userID, mallID, "mall")
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to check existing review", err)
	}
	if exists {
		return nil, apperrors.Conflict("You have already reviewed this mall", nil)
	}

	rv := &reviewedModels.Review{
		UserID:         userID,
		Rating:         rating,
		Comment:        comment,
		ReviewableID:   mallID,
		ReviewableType: "mall",
	}
	if err := s.repo.Create(ctx, rv); err != nil {
		return nil, apperrors.InternalServerError("Failed to create review", err)
	}
	return rv, nil
}

func (s *ReviewService) ListMallReviews(ctx context.Context, mallID uuid.UUID, page, limit int) ([]*reviewedModels.Review, int64, error) {
	items, total, err := s.repo.GetByReviewableID(ctx, mallID, "mall", page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*reviewedModels.Review, len(items))
	for i := range items {
		out[i] = &items[i]
	}
	return out, total, nil
}
