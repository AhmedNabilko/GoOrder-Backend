package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	reviewModels "github.com/robaa12/goorder-backend/internal/modules/review/models"
)

type ReviewRepository interface {
	Create(ctx context.Context, r *reviewModels.Review) error
	Update(ctx context.Context, r *reviewModels.Review) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int, sortBy, sortDir string) ([]reviewModels.Review, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*reviewModels.Review, error)
	ExistsByUserAndReviewable(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error)
	RecalculateRating(ctx context.Context, reviewableID uuid.UUID, reviewableType string) (float64, int, error)
}

type gormReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &gormReviewRepository{db: db}
}

func (r *gormReviewRepository) Create(ctx context.Context, rv *reviewModels.Review) error {
	return r.db.WithContext(ctx).Create(rv).Error
}

func (r *gormReviewRepository) GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int, sortBy, sortDir string) ([]reviewModels.Review, int64, error) {
	var reviews []reviewModels.Review
	var total int64

	q := r.db.WithContext(ctx).Model(&reviewModels.Review{}).
		Where("reviewable_id = ? AND reviewable_type = ?", reviewableID, reviewableType)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortField := "created_at"
	orderDir := "desc"
	if sortBy != "" {
		allowed := map[string]bool{"created_at": true, "rating": true}
		if allowed[sortBy] {
			sortField = sortBy
			if sortDir == "asc" || sortDir == "ASC" {
				orderDir = "asc"
			}
		}
	}
	offset := (page - 1) * pageSize
	if err := q.Preload("User").Order(sortField+" "+orderDir).Offset(offset).Limit(pageSize).Find(&reviews).Error; err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}

func (r *gormReviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*reviewModels.Review, error) {
	var rv reviewModels.Review
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rv).Error; err != nil {
		return nil, err
	}
	return &rv, nil
}

func (r *gormReviewRepository) ExistsByUserAndReviewable(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&reviewModels.Review{}).
		Where("user_id = ? AND reviewable_id = ? AND reviewable_type = ? AND deleted_at IS NULL", userID, reviewableID, reviewableType).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormReviewRepository) Update(ctx context.Context, rv *reviewModels.Review) error {
	return r.db.WithContext(ctx).Save(rv).Error
}

func (r *gormReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&reviewModels.Review{}, "id = ?", id).Error
}

func (r *gormReviewRepository) RecalculateRating(ctx context.Context, reviewableID uuid.UUID, reviewableType string) (float64, int, error) {
	var result struct {
		AvgRating float64
		Count     int
	}

	err := r.db.WithContext(ctx).
		Table("reviews").
		Select("COALESCE(AVG(rating), 0) AS avg_rating, COUNT(*) AS count").
		Where("reviewable_id = ? AND reviewable_type = ? AND deleted_at IS NULL", reviewableID, reviewableType).
		Scan(&result).Error
	if err != nil {
		return 0, 0, err
	}

	return result.AvgRating, result.Count, nil
}
