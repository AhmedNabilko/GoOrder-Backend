package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresCodeRepository struct {
	db *gorm.DB
}

func NewCodeRepository(db *gorm.DB) CodeRepository {
	return &postgresCodeRepository{db: db}
}

func (r *postgresCodeRepository) AddCodes(ctx context.Context, codes []models.CampaignCode) error {
	if len(codes) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&codes).Error
}

func (r *postgresCodeRepository) GetCampaignByCode(ctx context.Context, storeID uuid.UUID, code string) (*models.Campaign, error) {
	var campaign models.Campaign
	err := r.db.WithContext(ctx).
		Joins("JOIN campaign_codes cc ON cc.campaign_id = campaigns.id").
		Where("campaigns.store_id = ?", storeID).
		Where("cc.code = ?", code).
		Preload("Translations").
		Preload("Codes").
		First(&campaign).Error
	
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *postgresCodeRepository) IncrementUsageWithLock(ctx context.Context, campaignID uuid.UUID, code string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var campaign models.Campaign
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&campaign, "id = ?", campaignID).Error; err != nil {
			return err
		}

		// Ensure global limits haven't been exceeded
		if campaign.GlobalLimit > 0 && campaign.UsedCount >= campaign.GlobalLimit {
			return gorm.ErrInvalidData // Limit reached
		}

		// Verify and lock specific Code usage explicitly
		if code != "" {
			var campaignCode models.CampaignCode
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("campaign_id = ? AND code = ?", campaignID, code).
				First(&campaignCode).Error; err != nil {
				return err
			}

			if campaignCode.MaxUses > 0 && campaignCode.UsedCount >= campaignCode.MaxUses {
				return gorm.ErrInvalidData // Code limit reached
			}

			if err := tx.Model(&campaignCode).UpdateColumn("used_count", gorm.Expr("used_count + ?", 1)).Error; err != nil {
				return err
			}
		}

		// Increment Campaign Global limit
		if err := tx.Model(&campaign).UpdateColumn("used_count", gorm.Expr("used_count + ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *postgresCodeRepository) UpdateCode(ctx context.Context, code *models.CampaignCode) error {
	if code.ID == uuid.Nil {
		return gorm.ErrMissingWhereClause // Best Practice: ensure ID is present to avoid accidental full-table updates
	}
	// Best Practice: explicitly scope the update payload by ID, omitting immutable structure fields
	return r.db.WithContext(ctx).
		Model(&models.CampaignCode{}).
		Where("id = ?", code.ID).
		Omit("id", "campaign_id", "created_at", "deleted_at").
		Updates(code).Error
}

func (r *postgresCodeRepository) DeleteCode(ctx context.Context, codeId uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", codeId).Delete(&models.CampaignCode{}).Error
}
