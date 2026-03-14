package repository

import (
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// SessionRepository handles database operations for user sessions
type SessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create creates a new user session
func (r *SessionRepository) Create(session *usermodels.UserSession) error {
	if err := r.db.Create(session).Error; err != nil {
		return apperrors.InternalServerError("Failed to create session", err)
	}
	return nil
}

// FindByID finds a session by its ID
func (r *SessionRepository) FindByID(sessionID uuid.UUID) (*usermodels.UserSession, error) {
	var session usermodels.UserSession
	err := r.db.Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find session", err)
	}
	return &session, nil
}

// FindByRefreshTokenHash finds a session by its refresh token hash
func (r *SessionRepository) FindByRefreshTokenHash(hash string) (*usermodels.UserSession, error) {
	var session usermodels.UserSession
	err := r.db.Where("refresh_token_hash = ?", hash).First(&session).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find session by token hash", err)
	}
	return &session, nil
}

// FindActiveByUserID returns all non-expired sessions for a user
func (r *SessionRepository) FindActiveByUserID(userID uuid.UUID) ([]usermodels.UserSession, error) {
	var sessions []usermodels.UserSession
	err := r.db.Where("user_id = ? AND expires_at > ?", userID, time.Now()).
		Order("last_used_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to find active sessions", err)
	}
	return sessions, nil
}

// UpdateLastUsed updates the last_used_at timestamp and rotates the refresh token hash
func (r *SessionRepository) UpdateLastUsed(sessionID uuid.UUID, newTokenHash string, expiresAt time.Time) error {
	err := r.db.Model(&usermodels.UserSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"refresh_token_hash": newTokenHash,
			"last_used_at":       time.Now(),
			"expires_at":         expiresAt,
		}).Error
	if err != nil {
		return apperrors.InternalServerError("Failed to update session", err)
	}
	return nil
}

// Delete deletes a session by its ID
func (r *SessionRepository) Delete(sessionID uuid.UUID) error {
	if err := r.db.Where("id = ?", sessionID).Delete(&usermodels.UserSession{}).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete session", err)
	}
	return nil
}

// DeleteAllByUserID deletes all sessions for a user
func (r *SessionRepository) DeleteAllByUserID(userID uuid.UUID) error {
	if err := r.db.Where("user_id = ?", userID).Delete(&usermodels.UserSession{}).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete user sessions", err)
	}
	return nil
}

// DeleteAllByUserIDExcept deletes all sessions for a user except the specified one
func (r *SessionRepository) DeleteAllByUserIDExcept(userID uuid.UUID, exceptSessionID uuid.UUID) error {
	if err := r.db.Where("user_id = ? AND id != ?", userID, exceptSessionID).Delete(&usermodels.UserSession{}).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete other sessions", err)
	}
	return nil
}

// DeleteExpired deletes all expired sessions and returns the count
func (r *SessionRepository) DeleteExpired() (int64, error) {
	result := r.db.Where("expires_at <= ?", time.Now()).Delete(&usermodels.UserSession{})
	if result.Error != nil {
		return 0, apperrors.InternalServerError("Failed to delete expired sessions", result.Error)
	}
	return result.RowsAffected, nil
}
