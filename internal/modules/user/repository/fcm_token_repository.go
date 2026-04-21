package repository

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// FCMTokenRepository handles database operations for FCM tokens
type FCMTokenRepository struct {
	db *gorm.DB
}

// NewFCMTokenRepository creates a new FCM token repository
func NewFCMTokenRepository(db *gorm.DB) *FCMTokenRepository {
	return &FCMTokenRepository{db: db}
}

// Create creates a new FCM token
func (r *FCMTokenRepository) Create(ctx context.Context, token *usermodels.UserFCMToken) error {
	if err := r.db.WithContext(ctx).Create(token).Error; err != nil {
		return apperrors.InternalServerError("Failed to create FCM token", err)
	}
	return nil
}

// FindByUserID finds all FCM tokens for a user
func (r *FCMTokenRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*usermodels.UserFCMToken, error) {
	var tokens []*usermodels.UserFCMToken
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Find(&tokens).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to find FCM tokens", err)
	}
	return tokens, nil
}

// FindByToken finds a specific FCM token
func (r *FCMTokenRepository) FindByToken(ctx context.Context, token string) (*usermodels.UserFCMToken, error) {
	var fcmToken usermodels.UserFCMToken
	err := r.db.WithContext(ctx).
		Where("token = ? AND deleted_at IS NULL", token).
		First(&fcmToken).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find FCM token", err)
	}
	return &fcmToken, nil
}

// FindByUserAndToken finds a specific FCM token for a user
func (r *FCMTokenRepository) FindByUserAndToken(ctx context.Context, userID uuid.UUID, token string) (*usermodels.UserFCMToken, error) {
	var fcmToken usermodels.UserFCMToken
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND token = ? AND deleted_at IS NULL", userID, token).
		First(&fcmToken).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find FCM token", err)
	}
	return &fcmToken, nil
}

// Update updates an FCM token
func (r *FCMTokenRepository) Update(ctx context.Context, token *usermodels.UserFCMToken) error {
	if err := r.db.WithContext(ctx).Save(token).Error; err != nil {
		return apperrors.InternalServerError("Failed to update FCM token", err)
	}
	return nil
}

// Delete soft deletes an FCM token
func (r *FCMTokenRepository) Delete(ctx context.Context, token *usermodels.UserFCMToken) error {
	if err := r.db.WithContext(ctx).Delete(token).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete FCM token", err)
	}
	return nil
}

// DeleteByToken soft deletes an FCM token by token string
func (r *FCMTokenRepository) DeleteByToken(ctx context.Context, userID uuid.UUID, token string) error {
	result := r.db.WithContext(ctx).
		Where("user_id = ? AND token = ? AND deleted_at IS NULL", userID, token).
		Delete(&usermodels.UserFCMToken{})

	if result.Error != nil {
		return apperrors.InternalServerError("Failed to delete FCM token", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("FCM token not found", nil)
	}
	return nil
}

// UpdateLastActive updates the last active timestamp for a token
func (r *FCMTokenRepository) UpdateLastActive(ctx context.Context, userID uuid.UUID, token string) error {
	result := r.db.WithContext(ctx).
		Model(&usermodels.UserFCMToken{}).
		Where("user_id = ? AND token = ? AND deleted_at IS NULL", userID, token).
		Update("last_active_at", gorm.Expr("NOW()"))

	if result.Error != nil {
		return apperrors.InternalServerError("Failed to update last active time", result.Error)
	}
	return nil
}

// GetTokensForUser returns just the token strings for a user
func (r *FCMTokenRepository) GetTokensForUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var tokens []string
	if err := r.db.WithContext(ctx).
		Model(&usermodels.UserFCMToken{}).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Pluck("token", &tokens).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to get FCM tokens", err)
	}
	return tokens, nil
}
