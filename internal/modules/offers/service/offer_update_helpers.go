package service

import (
	"context"
	"strings"
	"time"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

func (s *offersService) validateOfferUpdatePayload(offer *offermodels.Offer, req *dto.UpdateOfferRequest) error {
	if req.BundleItems != nil {
		return apperrors.BadRequest("bundle_items cannot be updated through this endpoint", nil)
	}

	if req.CouponCode != nil {
		if offer.Type != offermodels.OfferTypeCoupon {
			return apperrors.BadRequest("coupon_code can only be set for coupon offers", nil)
		}
		if strings.TrimSpace(*req.CouponCode) == "" {
			return apperrors.BadRequest("coupon_code cannot be empty", nil)
		}
	}

	if offer.Status != offermodels.OfferStatusDraft {
		if req.DiscountType != nil || req.Value != nil || req.StartAt != nil || req.CouponCode != nil {
			return apperrors.BadRequest("Only draft offers can modify discount_type, value, start_at or coupon_code", nil)
		}
	}

	if req.Translations != nil {
		return s.validateOfferTranslations(*req.Translations)
	}

	return nil
}

func (s *offersService) resolveOfferUpdateTimes(offer *offermodels.Offer, req *dto.UpdateOfferRequest) (time.Time, *time.Time, error) {
	startAt := offer.StartAt.UTC()
	if req.StartAt != nil {
		normalizedStart := req.StartAt.UTC()
		now := time.Now().UTC()
		if normalizedStart.Before(now) {
			return time.Time{}, nil, apperrors.BadRequest("start_at must be greater than or equal to current UTC time", nil)
		}
		startAt = normalizedStart
	}

	if req.EndAt != nil {
		normalizedEnd := req.EndAt.UTC()
		if !normalizedEnd.After(startAt) {
			return time.Time{}, nil, apperrors.BadRequest("end_at must be after start_at", nil)
		}
		return startAt, &normalizedEnd, nil
	}

	if offer.EndAt != nil {
		existingEnd := offer.EndAt.UTC()
		if req.StartAt != nil && !existingEnd.After(startAt) {
			return time.Time{}, nil, apperrors.BadRequest("end_at must be after start_at", nil)
		}
		return startAt, &existingEnd, nil
	}

	return startAt, nil, nil
}

func (s *offersService) buildOfferUpdateTranslations(req *dto.UpdateOfferRequest) ([]offermodels.OfferTranslation, error) {
	if req.Translations == nil {
		return nil, nil
	}

	if err := s.validateOfferTranslations(*req.Translations); err != nil {
		return nil, err
	}

	translations := make([]offermodels.OfferTranslation, 0, len(*req.Translations)*2)
	for _, t := range *req.Translations {
		lang := strings.TrimSpace(t.Lang)
		translations = append(translations, offermodels.OfferTranslation{Field: "name", Lang: lang, Value: t.Name})
		translations = append(translations, offermodels.OfferTranslation{Field: "description", Lang: lang, Value: t.Description})
	}

	return translations, nil
}

func (s *offersService) buildOfferUpdateCoupon(ctx context.Context, offer *offermodels.Offer, req *dto.UpdateOfferRequest) (*offermodels.Coupon, error) {
	if req.CouponCode == nil {
		return nil, nil
	}

	if offer.Type != offermodels.OfferTypeCoupon {
		return nil, apperrors.BadRequest("coupon_code can only be set for coupon offers", nil)
	}

	exists, err := s.repo.CouponExistsForStoreExcept(ctx, offer.StoreID, strings.TrimSpace(*req.CouponCode), offer.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to validate coupon code", err)
	}
	if exists {
		return nil, apperrors.Conflict("coupon code already exists for this store", nil)
	}

	return &offermodels.Coupon{Code: strings.TrimSpace(*req.CouponCode)}, nil
}
