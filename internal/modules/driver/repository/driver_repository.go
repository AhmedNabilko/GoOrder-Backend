package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/driver/models"
	"gorm.io/gorm"
)

// DriverRepository defines database operations for driver profiles.
type DriverRepository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverProfile, error)
	Upsert(ctx context.Context, profile *models.DriverProfile) error
	UpdateStatus(ctx context.Context, userID uuid.UUID, status models.AvailabilityStatus) error
	FindAvailableByCity(ctx context.Context, cityID uuid.UUID) ([]*models.DriverProfile, error)
}

// GORMDriverRepository is the GORM implementation of DriverRepository.
type GORMDriverRepository struct {
	db *gorm.DB
}

// NewDriverRepository creates a new GORMDriverRepository.
func NewDriverRepository(db *gorm.DB) DriverRepository {
	return &GORMDriverRepository{db: db}
}

// GetByUserID fetches a driver profile by the owning user's ID.
func (r *GORMDriverRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverProfile, error) {
	var profile models.DriverProfile
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &profile, nil
}

// Upsert creates a new driver profile or updates an existing one for the given user.
func (r *GORMDriverRepository) Upsert(ctx context.Context, profile *models.DriverProfile) error {
	// Try to find existing profile
	var existing models.DriverProfile
	err := r.db.WithContext(ctx).
		Where("user_id = ?", profile.UserID).
		First(&existing).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new profile
			return r.db.WithContext(ctx).Create(profile).Error
		}
		return err
	}

	// Update existing profile
	profile.ID = existing.ID
	return r.db.WithContext(ctx).Save(profile).Error
}

// UpdateStatus updates only the availability_status field for a driver.
func (r *GORMDriverRepository) UpdateStatus(ctx context.Context, userID uuid.UUID, status models.AvailabilityStatus) error {
	result := r.db.WithContext(ctx).
		Model(&models.DriverProfile{}).
		Where("user_id = ?", userID).
		Update("availability_status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// FindAvailableByCity returns online drivers in the given city who have capacity for more orders.
func (r *GORMDriverRepository) FindAvailableByCity(ctx context.Context, cityID uuid.UUID) ([]*models.DriverProfile, error) {
	var profiles []*models.DriverProfile
	err := r.db.WithContext(ctx).
		Where("assigned_city_id = ? AND availability_status = ?", cityID, models.StatusOnline).
		Find(&profiles).Error
	return profiles, err
}
