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

	foundEn, foundAr := false, false
	for _, t := range translations {
		if strings.TrimSpace(t.Lang) == "en" {
			foundEn = true
		}
		if strings.TrimSpace(t.Lang) == "ar" {
			foundAr = true
		}
		if strings.TrimSpace(t.Name) == "" || strings.TrimSpace(t.Description) == "" {
			return apperrors.BadRequest("Translation name and description are required for all languages", nil)
		}
	}

	if !foundEn || !foundAr {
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

func (s *offersService) validateOfferTypePayload(ctx context.Context, req *dto.CreateOfferRequest) error {
	switch req.Type {
	case string(offermodels.OfferTypeCoupon):
		return s.validateCouponPayload(ctx, req.StoreID, req.CouponCode)
	case string(offermodels.OfferTypeBundle):
		return s.validateBundlePayload(ctx, req.StoreID, req.BundleItems)
	default:
		return apperrors.BadRequest("unsupported offer type", nil)
	}
}

func (s *offersService) validateCouponPayload(ctx context.Context, storeID uuid.UUID, couponCode string) error {
	if strings.TrimSpace(couponCode) == "" {
		return apperrors.BadRequest("coupon_code is required for coupon type", nil)
	}

	exists, err := s.repo.CouponExistsForStore(ctx, storeID, couponCode)
	if err != nil {
		return apperrors.InternalServerError("Failed to validate coupon code", err)
	}
	if exists {
		return apperrors.Conflict("coupon code already exists for this store", nil)
	}

	return nil
}

func (s *offersService) validateBundlePayload(ctx context.Context, storeID uuid.UUID, items []dto.BundleProductDTO) error {
	if len(items) == 0 {
		return apperrors.BadRequest("bundle_items are required for bundle type", nil)
	}

	for _, item := range items {
		if item.Quantity < 1 {
			return apperrors.BadRequest("bundle product quantity must be >= 1", nil)
		}

		_, err := s.menuRepo.GetByID(ctx, item.ProductID, storeID)
		if err != nil {
			return apperrors.BadRequest("bundle product does not exist or not available in store", err)
		}
	}

	return nil
}

func (s *offersService) buildOfferModels(req *dto.CreateOfferRequest, actorID string, startAt time.Time, endAt *time.Time) (*offermodels.Offer, []offermodels.OfferTranslation, *offermodels.Coupon, *offermodels.Bundle, []offermodels.BundleProduct) {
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

	var coupon *offermodels.Coupon
	var bundle *offermodels.Bundle
	var bundleProducts []offermodels.BundleProduct

	if req.Type == string(offermodels.OfferTypeCoupon) {
		coupon = &offermodels.Coupon{Code: req.CouponCode}
	}
	if req.Type == string(offermodels.OfferTypeBundle) {
		bundle = &offermodels.Bundle{}
		bundleProducts = make([]offermodels.BundleProduct, 0, len(req.BundleItems))
		for _, p := range req.BundleItems {
			bundleProducts = append(bundleProducts, offermodels.BundleProduct{ProductID: p.ProductID, Quantity: p.Quantity})
		}
	}

	return offer, translations, coupon, bundle, bundleProducts
}
