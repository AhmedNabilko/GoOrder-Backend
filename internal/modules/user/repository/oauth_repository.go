package repository

import (
	"errors"

	"github.com/google/uuid"
	authomodels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OAuthRepository handles database operations for OAuth providers
type OAuthRepository struct {
	db *gorm.DB
}

// NewOAuthRepository creates a new OAuth repository
func NewOAuthRepository(db *gorm.DB) *OAuthRepository {
	return &OAuthRepository{db: db}
}

// FindByProvider returns the OAuthProvider record for the given provider + provider user ID.
// Returns (nil, nil) if not found.
func (r *OAuthRepository) FindByProvider(provider, providerUserID string) (*authomodels.OAuthProvider, error) {
	var op authomodels.OAuthProvider
	err := r.db.Where("provider = ? AND provider_user_id = ?", provider, providerUserID).First(&op).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &op, nil
}

// FindAllByUserID returns all OAuth provider links for a user.
func (r *OAuthRepository) FindAllByUserID(userID uuid.UUID) ([]*authomodels.OAuthProvider, error) {
	var ops []*authomodels.OAuthProvider
	err := r.db.Where("user_id = ?", userID).Find(&ops).Error
	return ops, err
}

// Upsert inserts a new OAuthProvider record or updates the tokens if the
// (provider, provider_user_id) pair already exists.
func (r *OAuthRepository) Upsert(op *authomodels.OAuthProvider) error {
	if op.ID == uuid.Nil {
		op.ID = uuid.New()
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "provider"},
			{Name: "provider_user_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"access_token",
			"refresh_token",
			"expires_at",
			"updated_at",
		}),
	}).Create(op).Error
}

// DeleteByUserAndProvider removes an OAuth provider link.
func (r *OAuthRepository) DeleteByUserAndProvider(userID uuid.UUID, provider string) error {
	return r.db.Where("user_id = ? AND provider = ?", userID, provider).Delete(&authomodels.OAuthProvider{}).Error
}
