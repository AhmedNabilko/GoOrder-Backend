package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	promomodels "github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

type offerJSONData struct {
	Title              string   `json:"title"`
	Description        string   `json:"description"`
	Color              string   `json:"color"`
	Type               string   `json:"type"`
	DiscountPercentage *float64 `json:"discountPercentage"`
	BuyQuantity        *int     `json:"buyQuantity"`
	FreeQuantity       *int     `json:"freeQuantity"`
	StoreIndex         int      `json:"storeIndex"`
	StartOffsetDays    int      `json:"startOffsetDays"`
	EndOffsetDays      int      `json:"endOffsetDays"`
	IsActive           bool     `json:"isActive"`
	IsFeatured         bool     `json:"isFeatured"`
}

func loadOffersFromJSON() ([]offerJSONData, error) {
	data, err := os.ReadFile(filepath.Join("internal", "seed", "json", "offers.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read offers.json: %w", err)
	}

	var offers []offerJSONData
	if err := json.Unmarshal(data, &offers); err != nil {
		return nil, fmt.Errorf("failed to parse offers.json: %w", err)
	}

	return offers, nil
}

func SeedPromotionCampaigns(db *gorm.DB) (int, error) {
	offers, err := loadOffersFromJSON()
	if err != nil {
		return 0, err
	}

	adminID, err := findUserIDByEmail(db, DemoAdminEmail)
	if err != nil {
		return 0, err
	}

	created := 0
	now := time.Now().UTC()

	for _, offer := range offers {
		var existing promomodels.PromotionCampaign
		if err := db.Where("name = ?", offer.Title).First(&existing).Error; err == nil {
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking promotion campaign %s: %w", offer.Title, err)
		}

		ownerType := promomodels.OwnerTypeSystemAdmin
		var ownerID *uuid.UUID
		if offer.Type != "" {
			ownerType = promomodels.OwnerTypeStoreOwner
			ownerEmail := storeOwnerEmailForIndex(offer.StoreIndex)
			ownerUUID, uuidErr := findUserIDByEmail(db, ownerEmail)
			if uuidErr != nil {
				return created, fmt.Errorf("failed resolving store owner for offer %s: %w", offer.Title, uuidErr)
			}
			storeID, storeErr := findStoreIDByOwner(db, ownerUUID)
			if storeErr != nil {
				return created, fmt.Errorf("failed resolving store for offer %s: %w", offer.Title, storeErr)
			}
			ownerID = &storeID
		}

		campaignType := promomodels.CampaignTypeOffer
		if offer.Type == "buy_x_take_y_free" {
			campaignType = promomodels.CampaignTypeBundle
		}

		startsAt := now.AddDate(0, 0, offer.StartOffsetDays).Format(time.RFC3339)
		endsAt := now.AddDate(0, 0, offer.EndOffsetDays).Format(time.RFC3339)
		description := offer.Description

		campaign := promomodels.PromotionCampaign{
			CampaignType: campaignType,
			OwnerType:    ownerType,
			OwnerID:      ownerID,
			ScopeType:    promomodels.ScopeTypeStoreScoped,
			Name:         offer.Title,
			Description:  &description,
			Status:       statusFromBool(offer.IsActive),
			StartsAt:     startsAt,
			EndsAt:       endsAt,
			Priority:     100 - created,
			IsStackable:  offer.IsFeatured,
			CreatedBy:    adminID,
			UpdatedBy:    adminID,
		}

		if err := db.Create(&campaign).Error; err != nil {
			return created, fmt.Errorf("failed creating promotion campaign %s: %w", offer.Title, err)
		}

		created++
	}

	return created, nil
}

func SeedPromotionConfigurations(db *gorm.DB) (int, error) {
	offers, err := loadOffersFromJSON()
	if err != nil {
		return 0, err
	}

	campaignByName := make(map[string]promomodels.PromotionCampaign, len(offers))
	for _, offer := range offers {
		var campaign promomodels.PromotionCampaign
		if err := db.Where("name = ?", offer.Title).First(&campaign).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return 0, fmt.Errorf("failed loading campaign %s: %w", offer.Title, err)
		}
		campaignByName[offer.Title] = campaign
	}

	created := 0
	for _, offer := range offers {
		campaign, ok := campaignByName[offer.Title]
		if !ok {
			continue
		}

		var existing promomodels.PromotionRuleSet
		if err := db.Where("campaign_id = ?", campaign.ID.String()).First(&existing).Error; err == nil {
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking rule set for offer %s: %w", offer.Title, err)
		}

		ruleSet := promomodels.PromotionRuleSet{
			CampaignID:        campaign.ID.String(),
			CompatibilityMode: compatibilityFromFeatured(offer.IsFeatured),
		}
		if err := db.Create(&ruleSet).Error; err != nil {
			return created, fmt.Errorf("failed creating rule set for offer %s: %w", offer.Title, err)
		}
		created++

		if offer.Type != "discount" || offer.DiscountPercentage == nil {
			continue
		}

		var benefitExisting promomodels.OfferBenefit
		if err := db.Where("campaign_id = ?", campaign.ID).First(&benefitExisting).Error; err == nil {
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking offer benefit for offer %s: %w", offer.Title, err)
		}

		benefit := promomodels.OfferBenefit{
			CampaignID:     campaign.ID,
			BenefitType:    promomodels.BenefitTypePercentageDiscount,
			BenefitValue:   offer.DiscountPercentage,
			MaxDiscountCap: nil,
		}
		if err := db.Create(&benefit).Error; err != nil {
			return created, fmt.Errorf("failed creating offer benefit for offer %s: %w", offer.Title, err)
		}
		created++
	}

	return created, nil
}

func statusFromBool(active bool) promomodels.CampaignStatus {
	if active {
		return promomodels.CampaignStatusActive
	}
	return promomodels.CampaignStatusPaused
}

func compatibilityFromFeatured(featured bool) promomodels.CompatibilityMode {
	if featured {
		return promomodels.CompatibilityModeStackable
	}
	return promomodels.CompatibilityModeExclusive
}
