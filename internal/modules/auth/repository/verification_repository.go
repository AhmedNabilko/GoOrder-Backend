package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	authmodels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	"gorm.io/gorm"
)

type VerificationRepository struct {
	db *gorm.DB
}

func NewVerificationRepository(db *gorm.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

func (r *VerificationRepository) Create(otp *authmodels.UserOTP) error {
	if err := r.db.Create(otp).Error; err != nil {
		return apperrors.InternalServerError("Failed to create user OTP", err)
	}
	return nil
}

func (r *VerificationRepository) CreateWithTx(tx *gorm.DB, otp *authmodels.UserOTP) error {
	if err := tx.Create(otp).Error; err != nil {
		return apperrors.InternalServerError("Failed to create user OTP", err)
	}
	return nil
}

func (r *VerificationRepository) FindActiveByUserIDAndCode(userID uuid.UUID, purpose, code string) (*authmodels.UserOTP, error) {
	var otp authmodels.UserOTP
	err := r.db.Where("user_id = ? AND purpose = ? AND code = ? AND used = false AND expires_at > ?", userID, purpose, code, time.Now().UTC()).First(&otp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to find user OTP", err)
	}
	return &otp, nil
}

func (r *VerificationRepository) MarkUsed(id uuid.UUID) error {
	if err := r.db.Model(&authmodels.UserOTP{}).
		Where("id = ?", id).
		Updates(map[string]any{"used": true, "updated_at": time.Now().UTC()}).Error; err != nil {
		return apperrors.InternalServerError("Failed to mark user OTP used", err)
	}
	return nil
}

func (r *VerificationRepository) ExpireAllByUserID(userID uuid.UUID) error {
	if err := r.db.Model(&authmodels.UserOTP{}).
		Where("user_id = ? AND used = false", userID).
		Updates(map[string]any{"used": true, "updated_at": time.Now().UTC()}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // No active OTPs to expire, not an error
		}
		return apperrors.InternalServerError("Failed to expire old user OTPs", err)
	}
	return nil
}

func (r *VerificationRepository) ExpireAllByUserIDWithTx(tx *gorm.DB, userID uuid.UUID) error {
	if err := tx.Model(&authmodels.UserOTP{}).
		Where("user_id = ? AND used = false", userID).
		Updates(map[string]any{"used": true, "updated_at": time.Now().UTC()}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return apperrors.InternalServerError("Failed to expire old user OTPs", err)
	}
	return nil
}
