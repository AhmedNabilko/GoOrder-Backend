package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"gorm.io/gorm"
)

type postgresItemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &postgresItemRepository{db: db}
}

func (r *postgresItemRepository) AssignItems(ctx context.Context, campaignID uuid.UUID, itemIDs []uuid.UUID) error {
	if len(itemIDs) == 0 {
		return nil
	}

	var items []models.CampaignItem
	for _, id := range itemIDs {
		items = append(items, models.CampaignItem{
			CampaignID: campaignID,
			MenuItemID: id,
		})
	}

	// Use Create with Ignore on Conflict if supported, or standard Create
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *postgresItemRepository) GetItems(ctx context.Context, campaignID uuid.UUID) ([]models.CampaignItem, error) {
	var items []models.CampaignItem
	err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Find(&items).Error
	return items, err
}

func (r *postgresItemRepository) RemoveItems(ctx context.Context, campaignID uuid.UUID, itemIDs []uuid.UUID) error {
	if len(itemIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Where("campaign_id = ? AND menu_item_id IN ?", campaignID, itemIDs).
		Delete(&models.CampaignItem{}).Error
}

func (r *postgresItemRepository) DeleteAllItems(ctx context.Context, campaignID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Delete(&models.CampaignItem{}).Error
}

func (r *postgresItemRepository) GetCampaignsByItemID(ctx context.Context, itemID uuid.UUID) ([]*models.Campaign, error) {
	var campaigns []*models.Campaign
	err := r.db.WithContext(ctx).
		Joins("JOIN campaign_items ci ON ci.campaign_id = campaigns.id").
		Where("ci.menu_item_id = ?", itemID).
		Preload("Translations").
		Preload("Codes").
		Find(&campaigns).Error
	return campaigns, err
}
