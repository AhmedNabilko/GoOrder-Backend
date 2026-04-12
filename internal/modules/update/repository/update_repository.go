package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/update/models"
	"gorm.io/gorm"
)

// UpdateRepository defines the database operations for update configurations.
type UpdateRepository interface {
	GetAppByKey(ctx context.Context, appKey string) (*models.Application, error)
	GetOrCreateAppByKey(ctx context.Context, appKey string) (*models.Application, error)
	GetConfigByAppID(ctx context.Context, appID uuid.UUID) (*models.UpdateConfiguration, error)
	GetConfigByAppKey(ctx context.Context, appKey string) (*models.UpdateConfiguration, error)
	UpsertConfig(ctx context.Context, cfg *models.UpdateConfiguration) error
	GetAllConfigs(ctx context.Context) ([]models.UpdateConfiguration, error)
}

// GORMUpdateRepository is the GORM implementation of UpdateRepository.
type GORMUpdateRepository struct {
	db *gorm.DB
}

// NewUpdateRepository creates a new GORMUpdateRepository.
func NewUpdateRepository(db *gorm.DB) UpdateRepository {
	return &GORMUpdateRepository{db: db}
}

// GetAppByKey fetches an active (non-deleted) application by its app_key.
func (r *GORMUpdateRepository) GetAppByKey(ctx context.Context, appKey string) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).
		Where("app_key = ? AND deleted_at IS NULL AND is_active = ?", appKey, true).
		First(&app).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &app, nil
}

// GetOrCreateAppByKey returns an existing non-deleted app by key, or creates it when missing.
func (r *GORMUpdateRepository) GetOrCreateAppByKey(ctx context.Context, appKey string) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).
		Where("app_key = ? AND deleted_at IS NULL", appKey).
		First(&app).Error
	if err == nil {
		return &app, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	app = models.Application{
		AppKey:      appKey,
		DisplayName: appKey,
		IsActive:    true,
	}
	if err := r.db.WithContext(ctx).Create(&app).Error; err != nil {
		return nil, err
	}

	return &app, nil
}

// GetConfigByAppID fetches the active update configuration for a given application ID.
func (r *GORMUpdateRepository) GetConfigByAppID(ctx context.Context, appID uuid.UUID) (*models.UpdateConfiguration, error) {
	var cfg models.UpdateConfiguration
	err := r.db.WithContext(ctx).
		Where("app_id = ? AND deleted_at IS NULL", appID).
		First(&cfg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &cfg, nil
}

// GetConfigByAppKey fetches the active update configuration by joining through the application table.
// Returns gorm.ErrRecordNotFound if no configuration exists for the given app key.
func (r *GORMUpdateRepository) GetConfigByAppKey(ctx context.Context, appKey string) (*models.UpdateConfiguration, error) {
	var cfg models.UpdateConfiguration
	err := r.db.WithContext(ctx).
		Joins("JOIN applications ON applications.id = update_configurations.app_id").
		Where("applications.app_key = ? AND applications.deleted_at IS NULL AND update_configurations.deleted_at IS NULL", appKey).
		First(&cfg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &cfg, nil
}

// UpsertConfig creates or updates an update configuration for an app.
// If an active config already exists for the app, it is updated; otherwise a new row is inserted.
func (r *GORMUpdateRepository) UpsertConfig(ctx context.Context, cfg *models.UpdateConfiguration) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing models.UpdateConfiguration
		err := tx.Where("app_id = ? AND deleted_at IS NULL", cfg.AppID).First(&existing).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(cfg).Error
		}
		if err != nil {
			return err
		}

		existing.LatestVersion = cfg.LatestVersion
		existing.UpdateEnabled = cfg.UpdateEnabled
		existing.UpdateType = cfg.UpdateType
		existing.UpdateMessage = cfg.UpdateMessage
		existing.LastUpdatedAt = cfg.LastUpdatedAt
		existing.UpdatedBy = cfg.UpdatedBy

		return tx.Save(&existing).Error
	})
}

// GetAllConfigs fetches all active (non-deleted) update configurations with their app_key populated.
func (r *GORMUpdateRepository) GetAllConfigs(ctx context.Context) ([]models.UpdateConfiguration, error) {
	var configs []models.UpdateConfiguration
	err := r.db.WithContext(ctx).
		Joins("JOIN applications ON applications.id = update_configurations.app_id").
		Where("update_configurations.deleted_at IS NULL AND applications.deleted_at IS NULL").
		Select("update_configurations.*, applications.app_key AS app_key").
		Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

// GetAppByID fetches an active application by its UUID.
func (r *GORMUpdateRepository) GetAppByID(ctx context.Context, id uuid.UUID) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&app).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &app, nil
}
