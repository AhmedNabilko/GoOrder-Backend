package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	reviewModels "github.com/robaa12/goorder-backend/internal/modules/review/models"
)

type ReviewRepository interface {
	Create(ctx context.Context, r *reviewModels.Review) error
	GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int) ([]reviewModels.Review, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*reviewModels.Review, error)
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

func (r *gormReviewRepository) GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int) ([]reviewModels.Review, int64, error) {
	var reviews []reviewModels.Review
	var total int64

	q := r.db.WithContext(ctx).Model(&reviewModels.Review{}).
		Where("reviewable_id = ? AND reviewable_type = ?", reviewableID, reviewableType)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := q.Preload("User").Order("created_at desc").Offset(offset).Limit(pageSize).Find(&reviews).Error; err != nil {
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
