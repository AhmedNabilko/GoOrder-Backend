package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	cartrepo "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	promodto "github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	promomodels "github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

type PromotionService interface {
	ApplyVoucher(ctx context.Context, customerID uuid.UUID, voucherCode string) (*cartdto.ApplyVoucherResponse, error)
	RemoveVoucher(ctx context.Context, customerID uuid.UUID, campaignID uuid.UUID) error
	GetAppliedPromotions(ctx context.Context, customerID uuid.UUID) ([]cartdto.AppliedPromotionDTO, error)
	RefreshPromotions(ctx context.Context, customerID uuid.UUID) error
}

type promotionService struct {
	db           *gorm.DB
	cartRepo     cartrepo.CartRepository
	cartPromoSvc CartPromotionService
}

func NewPromotionService(
	db *gorm.DB,
	cartRepo cartrepo.CartRepository,
	cartPromoSvc CartPromotionService,
) PromotionService {
	return &promotionService{
		db:           db,
		cartRepo:     cartRepo,
		cartPromoSvc: cartPromoSvc,
	}
}

func (s *promotionService) ApplyVoucher(ctx context.Context, customerID uuid.UUID, voucherCode string) (*cartdto.ApplyVoucherResponse, error) {
	cart, err := s.cartRepo.GetCartWithItemsByCustomerID(ctx, customerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Cart not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load cart", err)
	}

	if len(cart.Items) == 0 {
		return nil, apperrors.BadRequest("Cart is empty", nil)
	}

	subtotal := s.calculateSubtotal(cart.Items)

	var storeID uuid.UUID
	if cart.StoreID != nil {
		storeID = *cart.StoreID
	}

	evaluation, err := s.cartPromoSvc.EvaluateApplicablePromotions(ctx, customerID, storeID, subtotal, []string{voucherCode})
	if err != nil {
		return nil, s.mapError(err)
	}

	if err := s.persistEvaluatedPromotions(ctx, cart, evaluation); err != nil {
		return nil, apperrors.InternalServerError("Failed to apply promotion", err)
	}

	return &cartdto.ApplyVoucherResponse{
		Success:           true,
		Message:           "Promotions applied",
		AppliedPromotions: mapPromotionResultsToDTO(evaluation.AppliedPromotions),
		TotalDiscount:     evaluation.TotalDiscount,
		FreeShipping:      evaluation.FreeShipping,
	}, nil
}

func (s *promotionService) RemoveVoucher(ctx context.Context, customerID uuid.UUID, campaignID uuid.UUID) error {
	cart, err := s.cartRepo.GetCartWithItemsAndPromotionsByCustomerID(ctx, customerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Cart not found", err)
		}
		return apperrors.InternalServerError("Failed to load cart", err)
	}

	var toRemove *cartmodels.CartAppliedPromotion
	for i := range cart.AppliedPromotions {
		if cart.AppliedPromotions[i].CampaignID == campaignID {
			toRemove = &cart.AppliedPromotions[i]
			break
		}
	}
	if toRemove == nil {
		return apperrors.NotFound("Promotion not found on cart", nil)
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(toRemove).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return apperrors.InternalServerError("Failed to remove promotion", err)
	}

	if err := s.RefreshPromotions(ctx, customerID); err != nil {
		return err
	}

	return nil
}

func (s *promotionService) GetAppliedPromotions(ctx context.Context, customerID uuid.UUID) ([]cartdto.AppliedPromotionDTO, error) {
	cart, err := s.cartRepo.GetCartWithItemsAndPromotionsByCustomerID(ctx, customerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return []cartdto.AppliedPromotionDTO{}, nil
		}
		return nil, apperrors.InternalServerError("Failed to load promotions", err)
	}

	return mapAppliedPromotionsToDTO(cart.AppliedPromotions), nil
}

func (s *promotionService) RefreshPromotions(ctx context.Context, customerID uuid.UUID) error {
	cart, err := s.cartRepo.GetCartWithItemsAndPromotionsByCustomerID(ctx, customerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return apperrors.InternalServerError("Failed to load cart", err)
	}

	if len(cart.Items) == 0 {
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("cart_id = ?", cart.ID).Delete(&cartmodels.CartAppliedPromotion{}).Error; err != nil {
				return err
			}
			cart.DiscountAmount = 0
			cart.FreeShipping = false
			return tx.Save(cart).Error
		}); err != nil {
			return apperrors.InternalServerError("Failed to reset cart promotions", err)
		}
		return nil
	}

	subtotal := s.calculateSubtotal(cart.Items)
	storeID := uuid.Nil
	if cart.StoreID != nil {
		storeID = *cart.StoreID
	}

	evaluation, err := s.cartPromoSvc.EvaluateApplicablePromotions(ctx, customerID, storeID, subtotal, nil)
	if err != nil {
		return s.mapError(err)
	}

	voucherPromotions := extractVoucherPromotions(cart.AppliedPromotions)
	if len(voucherPromotions) > 0 {
		evaluation.AppliedPromotions = append(evaluation.AppliedPromotions, voucherPromotions...)
		evaluation.TotalDiscount += calculatePromotionsDiscount(voucherPromotionsToCart(voucherPromotions))
		if hasFreeShippingPromotion(voucherPromotionsToCart(voucherPromotions)) {
			evaluation.FreeShipping = true
		}
	}

	if err := s.persistEvaluatedPromotions(ctx, cart, evaluation); err != nil {
		return apperrors.InternalServerError("Failed to refresh cart promotions", err)
	}

	return nil
}

func (s *promotionService) persistEvaluatedPromotions(ctx context.Context, cart *cartmodels.Cart, evaluation *CartPromotionEvaluation) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("cart_id = ?", cart.ID).Delete(&cartmodels.CartAppliedPromotion{}).Error; err != nil {
			return err
		}

		cart.DiscountAmount = evaluation.TotalDiscount
		cart.FreeShipping = evaluation.FreeShipping
		if err := tx.Save(cart).Error; err != nil {
			return err
		}

		for _, promo := range evaluation.AppliedPromotions {
			campaignID, err := uuid.Parse(promo.CampaignID)
			if err != nil {
				return err
			}

			cartPromo := &cartmodels.CartAppliedPromotion{
				CartID:         cart.ID,
				CampaignID:     campaignID,
				CampaignType:   promo.CampaignType,
				CampaignName:   promo.CampaignName,
				DiscountAmount: promo.AppliedDiscount,
				IsStackable:    promo.IsStackable,
			}

			if err := tx.Create(cartPromo).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func mapPromotionResultsToDTO(promotions []promodto.AppliedPromotion) []cartdto.AppliedPromotionDTO {
	out := make([]cartdto.AppliedPromotionDTO, 0, len(promotions))
	for _, promo := range promotions {
		out = append(out, cartdto.AppliedPromotionDTO{
			CampaignID:     promo.CampaignID,
			CampaignType:   promo.CampaignType,
			CampaignName:   promo.CampaignName,
			DiscountAmount: promo.AppliedDiscount,
			IsStackable:    promo.IsStackable,
		})
	}

	return out
}

func extractVoucherPromotions(promotions []cartmodels.CartAppliedPromotion) []promodto.AppliedPromotion {
	out := make([]promodto.AppliedPromotion, 0)
	for _, promo := range promotions {
		if promo.CampaignType != string(promomodels.CampaignTypeVoucher) {
			continue
		}

		out = append(out, promodto.AppliedPromotion{
			CampaignID:      promo.CampaignID.String(),
			CampaignType:    promo.CampaignType,
			CampaignName:    promo.CampaignName,
			AppliedDiscount: promo.DiscountAmount,
			IsStackable:     promo.IsStackable,
			DiscountType:    discountTypeFromCartPromotion(promo),
		})
	}

	return out
}

func voucherPromotionsToCart(promotions []promodto.AppliedPromotion) []cartmodels.CartAppliedPromotion {
	out := make([]cartmodels.CartAppliedPromotion, 0, len(promotions))
	for _, promo := range promotions {
		campaignID, err := uuid.Parse(promo.CampaignID)
		if err != nil {
			continue
		}

		out = append(out, cartmodels.CartAppliedPromotion{
			CampaignID:     campaignID,
			CampaignType:   promo.CampaignType,
			CampaignName:   promo.CampaignName,
			DiscountAmount: promo.AppliedDiscount,
			IsStackable:    promo.IsStackable,
		})
	}

	return out
}

func discountTypeFromCartPromotion(promo cartmodels.CartAppliedPromotion) string {
	if promo.DiscountAmount == 0 && !promo.IsStackable {
		return string(promomodels.BenefitTypeFreeShipping)
	}

	return string(promomodels.BenefitTypeFixedDiscount)
}

func (s *promotionService) calculateSubtotal(items []cartmodels.CartItem) float64 {
	total := 0.0
	for _, item := range items {
		total += item.TotalPrice
	}
	return total
}

func (s *promotionService) mapError(err error) *apperrors.AppError {
	switch err {
	case errMinimumOrderNotMet:
		return apperrors.BadRequest("Minimum order amount not met", nil)
	case errVoucherNotRedeemable:
		return apperrors.BadRequest("Voucher is not valid or already used", nil)
	case errVoucherExpired:
		return apperrors.BadRequest("Voucher has expired", nil)
	case errInvalidVoucherCode:
		return apperrors.BadRequest("Invalid voucher code", nil)
	case errCampaignBenefitNotConfigured:
		return apperrors.InternalServerError("Campaign benefit not configured", nil)
	default:
		return apperrors.InternalServerError("Failed to apply voucher", err)
	}
}
