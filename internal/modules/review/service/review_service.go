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

	if updateErr := s.updateStoreRating(ctx, storeID); updateErr != nil {
		return rv, updateErr
	}

	return rv, nil
}

func (s *ReviewService) UpdateReview(ctx context.Context, reviewID uuid.UUID, userID uuid.UUID, rating int, comment string) (*reviewedModels.Review, error) {
	rv, err := s.repo.GetByID(ctx, reviewID)
	if err != nil {
		return nil, apperrors.NotFound("Review not found", err)
	}

	if rv.UserID != userID {
		return nil, apperrors.Forbidden("You can only edit your own reviews", nil)
	}

	if rv.ReviewableType != "store" {
		return nil, apperrors.BadRequest("This review is not for a store", nil)
	}

	rv.Rating = rating
	rv.Comment = comment

	if err := s.repo.Update(ctx, rv); err != nil {
		return nil, apperrors.InternalServerError("Failed to update review", err)
	}

	if updateErr := s.updateStoreRating(ctx, rv.ReviewableID); updateErr != nil {
		return rv, updateErr
	}

	return rv, nil
}

func (s *ReviewService) DeleteReview(ctx context.Context, reviewID uuid.UUID, userID uuid.UUID) error {
	rv, err := s.repo.GetByID(ctx, reviewID)
	if err != nil {
		return apperrors.NotFound("Review not found", err)
	}

	if rv.UserID != userID {
		return apperrors.Forbidden("You can only delete your own reviews", nil)
	}

	reviewableID := rv.ReviewableID
	reviewableType := rv.ReviewableType

	if err := s.repo.Delete(ctx, reviewID); err != nil {
		return apperrors.InternalServerError("Failed to delete review", err)
	}

	if reviewableType == "store" {
		if updateErr := s.updateStoreRating(ctx, reviewableID); updateErr != nil {
			return updateErr
		}
	}

	return nil
}

func (s *ReviewService) updateStoreRating(ctx context.Context, storeID uuid.UUID) error {
	avgRating, totalReviews, err := s.repo.RecalculateRating(ctx, storeID, "store")
	if err != nil {
		return apperrors.InternalServerError("Failed to recalculate store rating", err)
	}

	if err := s.storeRepo.UpdateRating(ctx, storeID, avgRating, totalReviews); err != nil {
		return apperrors.InternalServerError("Failed to update store rating", err)
	}

	return nil
}

func (s *ReviewService) ListReviews(ctx context.Context, storeID uuid.UUID, page, limit int, sortBy, sortDir string) ([]*reviewedModels.Review, int64, error) {
	items, total, err := s.repo.GetByReviewableID(ctx, storeID, "store", page, limit, sortBy, sortDir)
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

func (s *ReviewService) ListMallReviews(ctx context.Context, mallID uuid.UUID, page, limit int, sortBy, sortDir string) ([]*reviewedModels.Review, int64, error) {
	items, total, err := s.repo.GetByReviewableID(ctx, mallID, "mall", page, limit, sortBy, sortDir)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*reviewedModels.Review, len(items))
	for i := range items {
		out[i] = &items[i]
	}
	return out, total, nil
}
