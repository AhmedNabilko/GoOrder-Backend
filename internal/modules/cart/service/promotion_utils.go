package service

import (
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
)

func mapAppliedPromotionsToDTO(promotions []cartmodels.CartAppliedPromotion) []cartdto.AppliedPromotionDTO {
	result := make([]cartdto.AppliedPromotionDTO, 0, len(promotions))
	for _, p := range promotions {
		result = append(result, cartdto.AppliedPromotionDTO{
			CampaignID:     p.CampaignID.String(),
			CampaignType:   p.CampaignType,
			CampaignName:   p.CampaignName,
			DiscountAmount: p.DiscountAmount,
			IsStackable:    p.IsStackable,
		})
	}

	return result
}

func calculatePromotionsDiscount(promotions []cartmodels.CartAppliedPromotion) float64 {
	total := 0.0
	for _, p := range promotions {
		total += p.DiscountAmount
	}

	return total
}

func hasFreeShippingPromotion(promotions []cartmodels.CartAppliedPromotion) bool {
	for _, p := range promotions {
		if !p.IsStackable && p.DiscountAmount == 0 {
			return true
		}
	}

	return false
}
