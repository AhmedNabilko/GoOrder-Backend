package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	"gorm.io/gorm"
)

type discountOfferHandler struct {
	discountProductRepo repository.DiscountProductRepository
}

func NewDiscountOfferHandler(discountProductRepo repository.DiscountProductRepository) OfferTypeHandler {
	return &discountOfferHandler{discountProductRepo: discountProductRepo}
}

func (h *discountOfferHandler) Type() models.OfferType {
	return models.OfferTypeDiscount
}

func (h *discountOfferHandler) Validate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if req.DiscountItems == nil {
		return apperrors.BadRequest("discount_items is required for discount offers", nil)
	}

	if len(req.DiscountItems.Items) == 0 {
		return apperrors.BadRequest("discount_items must contain at least one item", nil)
	}

	for _, item := range req.DiscountItems.Items {
		if item.MenuItemID == uuid.Nil {
			return apperrors.BadRequest("discount_items menu_item_id is required", nil)
		}
		if item.VariantID == uuid.Nil {
			return apperrors.BadRequest("discount_items variant_id is required", nil)
		}
		if item.ValueID == uuid.Nil {
			return apperrors.BadRequest("discount_items value_id is required", nil)
		}
		if item.ItemName == "" {
			return apperrors.BadRequest("discount_items item_name is required", nil)
		}
		if item.Quantity <= 0 {
			return apperrors.BadRequest("discount_items quantity must be greater than 0", nil)
		}
	}

	return nil
}

func (h *discountOfferHandler) Persist(ctx context.Context, tx *gorm.DB, req *dto.CreateOfferRequest, offer *models.Offer) error {
	if req.DiscountItems == nil || len(req.DiscountItems.Items) == 0 {
		return nil
	}

	for _, item := range req.DiscountItems.Items {
		discountProduct := &models.DiscountProduct{
			OfferID:    offer.ID,
			MenuItemID: item.MenuItemID,
			VariantID:  item.VariantID,
			ValueID:    item.ValueID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
		}

		if err := h.discountProductRepo.CreateWithTx(ctx, tx, discountProduct); err != nil {
			return apperrors.InternalServerError("Failed to create discount product", err)
		}

		offer.DiscountProducts = append(offer.DiscountProducts, *discountProduct)
	}

	return nil
}
