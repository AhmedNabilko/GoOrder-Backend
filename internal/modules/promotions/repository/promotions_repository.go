package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

type PromotionsRepository struct {
	db           *gorm.DB
	cacheEnabled bool
	cacheTTL     time.Duration
}

func NewPromotionsRepository(db *gorm.DB) *PromotionsRepository {
	return &PromotionsRepository{db: db, cacheEnabled: false, cacheTTL: 60 * time.Second}
}

func (r *PromotionsRepository) CreateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

func (r *PromotionsRepository) UpdateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

func (r *PromotionsRepository) GetCampaignByID(ctx context.Context, id uuid.UUID) (*models.PromotionCampaign, error) {
	var campaign models.PromotionCampaign
	if err := r.db.WithContext(ctx).First(&campaign, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *PromotionsRepository) ListActiveCampaigns(ctx context.Context) ([]models.PromotionCampaign, error) {
	var campaigns []models.PromotionCampaign
	err := r.db.WithContext(ctx).
		Where("status = ?", models.CampaignStatusActive).
		Order("priority desc, created_at asc").
		Find(&campaigns).Error
	if err != nil {
		return nil, err
	}
	return campaigns, nil
}

func (r *PromotionsRepository) ListCampaigns(ctx context.Context, filters map[string]interface{}) ([]models.PromotionCampaign, error) {
	query := r.db.WithContext(ctx).Model(&models.PromotionCampaign{})

	if status, ok := filters["status"]; ok {
		query = query.Where("status = ?", status)
	}
	if ownerType, ok := filters["owner_type"]; ok {
		query = query.Where("owner_type = ?", ownerType)
	}
	if scopeType, ok := filters["scope_type"]; ok {
		query = query.Where("scope_type = ?", scopeType)
	}
	if campaignType, ok := filters["campaign_type"]; ok {
		query = query.Where("campaign_type = ?", campaignType)
	}
	if search, ok := filters["search"]; ok {
		query = query.Where("name ILIKE ?", "%"+search.(string)+"%")
	}

	// Apply sorting
	if sortBy, ok := filters["sort_by"].(string); ok && sortBy != "" {
		allowed := map[string]bool{"priority": true, "created_at": true, "name": true, "status": true}
		dir := "desc"
		if sortDir, ok := filters["sort_dir"].(string); ok && (sortDir == "asc" || sortDir == "ASC") {
			dir = "asc"
		}
		if allowed[sortBy] {
			query = query.Order(sortBy + " " + dir)
		} else {
			query = query.Order("priority desc, created_at desc")
		}
	} else {
		query = query.Order("priority desc, created_at desc")
	}

	var campaigns []models.PromotionCampaign
	if err := query.Find(&campaigns).Error; err != nil {
		return nil, err
	}

	return campaigns, nil
}

func (r *PromotionsRepository) CreateRuleSet(ctx context.Context, ruleSet *models.PromotionRuleSet) error {
	return r.db.WithContext(ctx).Create(ruleSet).Error
}

func (r *PromotionsRepository) GetRuleSetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.PromotionRuleSet, error) {
	var ruleSet models.PromotionRuleSet
	if err := r.db.WithContext(ctx).First(&ruleSet, "campaign_id = ?", campaignID).Error; err != nil {
		return nil, err
	}
	return &ruleSet, nil
}

func (r *PromotionsRepository) CreateRedemptionRecord(ctx context.Context, record *models.RedemptionRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *PromotionsRepository) GetRedemptionsByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]models.RedemptionRecord, error) {
	var records []models.RedemptionRecord
	err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}
