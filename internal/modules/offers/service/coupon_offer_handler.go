package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	"gorm.io/gorm"
)

type couponOfferHandler struct {
	couponRepo repository.OfferCouponRepository
}

func NewCouponOfferHandler(couponRepo repository.OfferCouponRepository) OfferTypeHandler {
	return &couponOfferHandler{couponRepo: couponRepo}
}

func (h *couponOfferHandler) Type() models.OfferType {
	return models.OfferTypeCoupon
}

func (h *couponOfferHandler) Validate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if req.Coupon == nil {
		return apperrors.BadRequest("Coupon payload is required for coupon offers", nil)
	}

	code := strings.TrimSpace(req.Coupon.Code)
	if code == "" {
		return apperrors.BadRequest("Coupon code is required for coupon offers", nil)
	}

	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return apperrors.BadRequest("Invalid store ID", err)
	}

	exists, err := h.couponRepo.ExistsByCodeAndStoreID(ctx, storeID, code)
	if err != nil {
		return apperrors.InternalServerError("Failed to validate coupon code uniqueness", err)
	}
	if exists {
		return apperrors.Conflict("Coupon code already exists for this store", nil)
	}

	return nil
}

func (h *couponOfferHandler) Persist(ctx context.Context, tx *gorm.DB, req *dto.CreateOfferRequest, offer *models.Offer) error {
	coupon := &models.OfferCoupon{
		OfferID: offer.ID,
		Code:    strings.TrimSpace(req.Coupon.Code),
	}

	if err := h.couponRepo.CreateWithTx(ctx, tx, coupon); err != nil {
		return apperrors.InternalServerError("Failed to create offer coupon", err)
	}

	return nil
}
