package services

import (
	"context"

	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"gorm.io/gorm"
)

// userServiceAdapter wraps the user repository to implement UserService interface
type userServiceAdapter struct {
	userRepo *repository.UserRepository
}

// NewUserServiceAdapter creates an adapter that implements UserService using user repository
func NewUserServiceAdapter(userRepo *repository.UserRepository) UserService {
	return &userServiceAdapter{
		userRepo: userRepo,
	}
}

func (a *userServiceAdapter) GetUserByID(ctx context.Context, userID uuid.UUID) (*usermodels.User, error) {
	return a.userRepo.FindByID(userID)
}

func (a *userServiceAdapter) UpdateUserRoleAndIncrementToken(ctx context.Context, tx *gorm.DB, userID uuid.UUID, newRole usermodels.UserRole) error {
	return tx.Model(&usermodels.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"role":          newRole,
			"token_version": gorm.Expr("token_version + 1"),
		}).Error
}
