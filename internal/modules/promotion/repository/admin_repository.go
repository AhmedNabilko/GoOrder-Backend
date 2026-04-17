package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"gorm.io/gorm"
)

type postgresAdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &postgresAdminRepository{db: db}
}

func (r *postgresAdminRepository) AssignAdmin(ctx context.Context, campaignID uuid.UUID, adminID uuid.UUID) error {
	admin := models.CampaignAdmin{
		CampaignID:  campaignID,
		AdminUserID: adminID,
	}
	return r.db.WithContext(ctx).Create(&admin).Error
}

func (r *postgresAdminRepository) GetAdmin(ctx context.Context, campaignID uuid.UUID) (*models.CampaignAdmin, error) {
	var admin models.CampaignAdmin
	if err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *postgresAdminRepository) RemoveAdmin(ctx context.Context, campaignID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Delete(&models.CampaignAdmin{}).Error
}
