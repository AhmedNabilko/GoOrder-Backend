package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

type offerTypeHandler interface {
	ValidateCreate(ctx context.Context, req *dto.CreateOfferRequest) error
	BuildRelations(req *dto.CreateOfferRequest) (*offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct, []offermodels.ProductDiscount)
}

type couponOfferHandler struct{ svc *offersService }

type bundleOfferHandler struct{ svc *offersService }

type discountOfferHandler struct{ svc *offersService }

func (h *couponOfferHandler) ValidateCreate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if len(req.BundleItems) > 0 {
		return apperrors.BadRequest("bundle_items are not allowed for coupon type", nil)
	}
	if len(req.DiscountItems) > 0 {
		return apperrors.BadRequest("discount_items are not allowed for coupon type", nil)
	}
	if strings.TrimSpace(req.CouponCode) == "" {
		return apperrors.BadRequest("coupon_code is required for coupon type", nil)
	}

	exists, err := h.svc.repo.CouponExistsForStore(ctx, req.StoreID, req.CouponCode)
	if err != nil {
		return apperrors.InternalServerError("Failed to validate coupon code", err)
	}
	if exists {
		return apperrors.Conflict("coupon code already exists for this store", nil)
	}

	return nil
}

func (h *couponOfferHandler) BuildRelations(req *dto.CreateOfferRequest) (*offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct, []offermodels.ProductDiscount) {
	return &offermodels.Coupon{Code: req.CouponCode}, nil, nil, nil
}

func (h *bundleOfferHandler) ValidateCreate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if strings.TrimSpace(req.CouponCode) != "" {
		return apperrors.BadRequest("coupon_code is not allowed for bundle type", nil)
	}
	if len(req.DiscountItems) > 0 {
		return apperrors.BadRequest("discount_items are not allowed for bundle type", nil)
	}
	if len(req.BundleItems) == 0 {
		return apperrors.BadRequest("bundle_items are required for bundle type", nil)
	}

	return h.svc.validateProductItems(ctx, req.StoreID, req.BundleItems)
}

func (h *bundleOfferHandler) BuildRelations(req *dto.CreateOfferRequest) (*offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct, []offermodels.ProductDiscount) {
	bundle := &offermodels.Bundle{}
	bundleProducts := make([]offermodels.BundleProduct, 0, len(req.BundleItems))
	for _, item := range req.BundleItems {
		bundleProducts = append(bundleProducts, offermodels.BundleProduct{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	return nil, bundle, bundleProducts, nil
}

func (h *discountOfferHandler) ValidateCreate(ctx context.Context, req *dto.CreateOfferRequest) error {
	if strings.TrimSpace(req.CouponCode) != "" {
		return apperrors.BadRequest("coupon_code is not allowed for discount type", nil)
	}
	if len(req.BundleItems) > 0 {
		return apperrors.BadRequest("bundle_items are not allowed for discount type", nil)
	}
	if len(req.DiscountItems) == 0 {
		return apperrors.BadRequest("discount_items are required for discount type", nil)
	}

	if err := h.svc.validateProductItems(ctx, req.StoreID, req.DiscountItems); err != nil {
		return err
	}

	productIDs := make([]uuid.UUID, 0, len(req.DiscountItems))
	for _, item := range req.DiscountItems {
		productIDs = append(productIDs, item.ProductID)
	}

	exists, err := h.svc.repo.ActiveDiscountExistsForProducts(ctx, req.StoreID, productIDs)
	if err != nil {
		return apperrors.InternalServerError("Failed to validate discount product exclusivity", err)
	}
	if exists {
		return apperrors.BadRequest("one or more discount products already belong to an active discount offer", nil)
	}

	return nil
}

func (h *discountOfferHandler) BuildRelations(req *dto.CreateOfferRequest) (*offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct, []offermodels.ProductDiscount) {
	productDiscounts := make([]offermodels.ProductDiscount, 0, len(req.DiscountItems))
	for _, item := range req.DiscountItems {
		productDiscounts = append(productDiscounts, offermodels.ProductDiscount{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	return nil, nil, nil, productDiscounts
}

func (s *offersService) getOfferTypeHandler(offerType string) (offerTypeHandler, error) {
	switch offermodels.OfferType(strings.ToLower(strings.TrimSpace(offerType))) {
	case offermodels.OfferTypeCoupon:
		return &couponOfferHandler{svc: s}, nil
	case offermodels.OfferTypeBundle:
		return &bundleOfferHandler{svc: s}, nil
	case offermodels.OfferTypeDiscount:
		return &discountOfferHandler{svc: s}, nil
	default:
		return nil, apperrors.BadRequest("unsupported offer type", nil)
	}
}

func (s *offersService) validateOfferTypePayload(ctx context.Context, req *dto.CreateOfferRequest) error {
	handler, err := s.getOfferTypeHandler(req.Type)
	if err != nil {
		return err
	}
	return handler.ValidateCreate(ctx, req)
}

func (s *offersService) buildOfferRelations(req *dto.CreateOfferRequest) (*offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct, []offermodels.ProductDiscount, error) {
	handler, err := s.getOfferTypeHandler(req.Type)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	coupon, bundle, bundleProducts, productDiscounts := handler.BuildRelations(req)
	return coupon, bundle, bundleProducts, productDiscounts, nil
}

func (s *offersService) ensureStoreExistsAndAuthorize(ctx context.Context, storeID uuid.UUID, actorID, role string) error {
	exists, err := s.repo.StoreExists(ctx, storeID)
	if err != nil {
		return apperrors.InternalServerError("Failed to validate store", err)
	}
	if !exists {
		return apperrors.ErrStoreNotFound
	}

	authOffer := &offermodels.Offer{StoreID: storeID}
	return s.authorizeActorForStore(ctx, authOffer, actorID, role)
}

func (s *offersService) validateOfferTranslations(translations []dto.TranslationDTO) error {
	if len(translations) == 0 {
		return apperrors.BadRequest("Both 'en' and 'ar' translations are required", nil)
	}

	langs := map[string]int{}
	for _, t := range translations {
		lang := strings.TrimSpace(t.Lang)
		if lang == "" {
			return apperrors.BadRequest("Translation language is required", nil)
		}
		if strings.TrimSpace(t.Name) == "" || strings.TrimSpace(t.Description) == "" {
			return apperrors.BadRequest("Translation name and description are required for all languages", nil)
		}
		langs[lang]++
		if langs[lang] > 1 {
			return apperrors.BadRequest("duplicate translations for language are not allowed", nil)
		}
	}

	if langs["en"] != 1 || langs["ar"] != 1 {
		return apperrors.BadRequest("Both 'en' and 'ar' translations are required", nil)
	}

	return nil
}

func (s *offersService) normalizeAndValidateOfferTimes(startAt time.Time, endAt *time.Time) (time.Time, *time.Time, error) {
	startAt = startAt.UTC()
	now := time.Now().UTC()
	if startAt.Before(now) {
		return time.Time{}, nil, apperrors.BadRequest("start_at must be greater than or equal to current UTC time", nil)
	}

	var normalizedEndAt *time.Time
	if endAt != nil {
		converted := endAt.UTC()
		if !converted.After(startAt) {
			return time.Time{}, nil, apperrors.BadRequest("end_at must be after start_at", nil)
		}
		normalizedEndAt = &converted
	}

	return startAt, normalizedEndAt, nil
}

func (s *offersService) validateProductItems(ctx context.Context, storeID uuid.UUID, items []dto.BundleProductDTO) error {
	seen := make(map[uuid.UUID]struct{}, len(items))
	for _, item := range items {
		if item.Quantity < 1 {
			return apperrors.BadRequest("product quantity must be >= 1", nil)
		}
		if _, exists := seen[item.ProductID]; exists {
			return apperrors.BadRequest("duplicate product entries are not allowed", nil)
		}
		seen[item.ProductID] = struct{}{}

		menuItem, err := s.menuRepo.GetByID(ctx, item.ProductID, storeID)
		if err != nil {
			return apperrors.BadRequest("product does not exist or is not available in store", err)
		}
		if menuItem == nil || !menuItem.IsAvailable || !menuItem.IsActive {
			return apperrors.BadRequest("product does not exist or is not available in store", nil)
		}
	}
	return nil
}

func (s *offersService) buildOfferModels(req *dto.CreateOfferRequest, actorID string, startAt time.Time, endAt *time.Time) (*offermodels.Offer, []offermodels.OfferTranslation) {
	offer := &offermodels.Offer{
		StoreID:      req.StoreID,
		Type:         offermodels.OfferType(req.Type),
		Status:       offermodels.OfferStatusActive,
		DiscountType: offermodels.DiscountType(req.DiscountType),
		Value:        req.Value,
		StartAt:      startAt,
		EndAt:        endAt,
		MaxOfUsages:  req.MaxOfUsages,
		MaxPerUser:   req.MaxPerUser,
	}

	if id, err := uuid.Parse(actorID); err == nil {
		offer.CreatedBy = id
	}

	translations := make([]offermodels.OfferTranslation, 0, len(req.Translations)*2)
	for _, t := range req.Translations {
		translations = append(translations, offermodels.OfferTranslation{Field: "name", Lang: t.Lang, Value: t.Name})
		translations = append(translations, offermodels.OfferTranslation{Field: "description", Lang: t.Lang, Value: t.Description})
	}

	return offer, translations
}
