package repository

import (
	"errors"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user in the database
func (r *UserRepository) Create(user *usermodels.User) error {
	return r.db.Create(user).Error
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id uuid.UUID) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByPhone finds a user by phone number
func (r *UserRepository) FindByPhone(phone string) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByProvider finds a user by OAuth provider and provider ID
func (r *UserRepository) FindByProvider(provider usermodels.AuthProvider, providerID string) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("provider = ? AND provider_id = ?", provider, providerID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update updates an existing user
func (r *UserRepository) Update(user *usermodels.User) error {
	return r.db.Save(user).Error
}

// UpdateFields updates specific fields of a user
func (r *UserRepository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Updates(fields).Error
}

// Delete soft deletes a user
func (r *UserRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&usermodels.User{}, id).Error
}

// HardDelete permanently deletes a user from the database
func (r *UserRepository) HardDelete(id uuid.UUID) error {
	return r.db.Unscoped().Delete(&usermodels.User{}, id).Error
}

// List retrieves users with pagination and optional filters
func (r *UserRepository) List(offset, limit int, filters map[string]interface{}) ([]*usermodels.User, int64, error) {
	var users []*usermodels.User
	var total int64

	query := r.db.Model(&usermodels.User{})

	// Apply filters
	if filters != nil {
		if role, ok := filters["role"]; ok {
			query = query.Where("role = ?", role)
		}
		if status, ok := filters["status"]; ok {
			query = query.Where("status = ?", status)
		}
		if provider, ok := filters["provider"]; ok {
			query = query.Where("provider = ?", provider)
		}
		if emailVerified, ok := filters["email_verified"]; ok {
			query = query.Where("email_verified = ?", emailVerified)
		}
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// ExistsByEmail checks if a user with the given email exists
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	err := r.db.Model(&usermodels.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// ExistsByPhone checks if a user with the given phone exists
func (r *UserRepository) ExistsByPhone(phone string) (bool, error) {
	var count int64
	err := r.db.Model(&usermodels.User{}).Where("phone = ?", phone).Count(&count).Error
	return count > 0, err
}

// UpdateLastLogin updates the last login timestamp
func (r *UserRepository) UpdateLastLogin(id uuid.UUID) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("last_login_at", gorm.Expr("NOW()")).Error
}

// UpdateRefreshToken updates the refresh token for a user
func (r *UserRepository) UpdateRefreshToken(id uuid.UUID, token string) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("refresh_token", token).Error
}

// VerifyEmail marks the user's email as verified
func (r *UserRepository) VerifyEmail(id uuid.UUID) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("email_verified", true).Error
}

// VerifyPhone marks the user's phone as verified
func (r *UserRepository) VerifyPhone(id uuid.UUID) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("phone_verified", true).Error
}

// UpdateStatus updates the user's status
func (r *UserRepository) UpdateStatus(id uuid.UUID, status usermodels.UserStatus) error {
	return r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("status", status).Error
}

// CountByRole counts users by role
func (r *UserRepository) CountByRole(role usermodels.UserRole) (int64, error) {
	var count int64
	err := r.db.Model(&usermodels.User{}).Where("role = ?", role).Count(&count).Error
	return count, err
}

// CountByStatus counts users by status
func (r *UserRepository) CountByStatus(status usermodels.UserStatus) (int64, error) {
	var count int64
	err := r.db.Model(&usermodels.User{}).Where("status = ?", status).Count(&count).Error
	return count, err
}
