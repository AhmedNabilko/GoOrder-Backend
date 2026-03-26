package services

import (
	"context"

	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// UserService defines the interface for cross-module user operations
type UserService interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*usermodels.User, error)
	UpdateUserRoleAndIncrementToken(ctx context.Context, tx *gorm.DB, userID uuid.UUID, newRole usermodels.UserRole) error
}
