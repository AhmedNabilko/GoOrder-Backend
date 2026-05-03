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

type bundleOfferHandler struct {
	bundleItemRepo repository.BundleItemRepository
}

func NewBundleOfferHandler(bundleItemRepo repository.BundleItemRepository) OfferTypeHandler {
	return &bundleOfferHandler{bundleItemRepo: bundleItemRepo}
}

func (h *bundleOfferHandler) Type() models.OfferType {
	return models.OfferTypeBundle
}

func (h *bundleOfferHandler) Validate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if req.Bundle == nil {
		return apperrors.BadRequest("Bundle payload is required for bundle offers", nil)
	}

	if len(req.Bundle.Items) == 0 {
		return apperrors.BadRequest("Bundle must contain at least one item", nil)
	}

	// Validate each item in the bundle
	for _, item := range req.Bundle.Items {
		if item.MenuItemID == uuid.Nil {
			return apperrors.BadRequest("Bundle item menu_item_id is required", nil)
		}
		if item.VariantID == uuid.Nil {
			return apperrors.BadRequest("Bundle item variant_id is required", nil)
		}
		if item.ValueID == uuid.Nil {
			return apperrors.BadRequest("Bundle item value_id is required", nil)
		}
		if item.ItemName == "" {
			return apperrors.BadRequest("Bundle item name is required", nil)
		}
		if item.Quantity <= 0 {
			return apperrors.BadRequest("Bundle item quantity must be greater than 0", nil)
		}
	}

	// Ensure bundle discount type is "value" for bundles (fixed price), or empty (defaults to value)
	if req.DiscountType != "" && req.DiscountType != "value" {
		return apperrors.BadRequest("Bundle offers must use 'value' discount type (fixed price)", nil)
	}

	return nil
}

func (h *bundleOfferHandler) Persist(ctx context.Context, tx *gorm.DB, req *dto.CreateOfferRequest, offer *models.Offer) error {
	if req.Bundle == nil || len(req.Bundle.Items) == 0 {
		return nil
	}

	// Create bundle items
	for _, item := range req.Bundle.Items {
		bundleItem := &models.BundleItem{
			OfferID:    offer.ID,
			MenuItemID: item.MenuItemID,
			VariantID:  item.VariantID,
			ValueID:    item.ValueID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
		}

		if err := h.bundleItemRepo.CreateWithTx(ctx, tx, bundleItem); err != nil {
			return apperrors.InternalServerError("Failed to create bundle item", err)
		}

		offer.BundleItems = append(offer.BundleItems, *bundleItem)
	}

	return nil
}
