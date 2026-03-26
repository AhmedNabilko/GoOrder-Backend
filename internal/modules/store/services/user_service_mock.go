package services

import (
	"context"

	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// MockUserService is a mock implementation of UserService for testing
type MockUserService struct {
	users map[uuid.UUID]*usermodels.User
}

func NewMockUserService() *MockUserService {
	return &MockUserService{
		users: make(map[uuid.UUID]*usermodels.User),
	}
}

func (m *MockUserService) GetUserByID(ctx context.Context, userID uuid.UUID) (*usermodels.User, error) {
	if user, ok := m.users[userID]; ok {
		return user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUserService) UpdateUserRoleAndIncrementToken(ctx context.Context, tx *gorm.DB, userID uuid.UUID, newRole usermodels.UserRole) error {
	if user, ok := m.users[userID]; ok {
		user.Role = newRole
		user.TokenVersion++
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *MockUserService) AddUser(user *usermodels.User) {
	m.users[user.ID] = user
}
