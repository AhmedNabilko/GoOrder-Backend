package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
	offerrepo "github.com/robaa12/goorder-backend/internal/modules/offers/repository"
)

type OffersService interface {
	Create(ctx context.Context, req *dto.CreateOfferRequest, actorID string) (*offermodels.Offer, error)
}

type offersService struct {
	repo     offerrepo.OffersRepository
	menuRepo repository.MenuRepository
}

func NewOffersService(repo offerrepo.OffersRepository, menuRepo repository.MenuRepository) OffersService {
	return &offersService{repo: repo, menuRepo: menuRepo}
}

func (s *offersService) Create(ctx context.Context, req *dto.CreateOfferRequest, actorID string) (*offermodels.Offer, error) {
	// ensure store exists
	exists, err := s.repo.StoreExists(ctx, req.StoreID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to validate store", err)
	}
	if !exists {
		return nil, apperrors.ErrStoreNotFound
	}
	// Basic business validations
	// translations must include en and ar
	foundEn, foundAr := false, false
	for _, t := range req.Translations {
		if t.Lang == "en" {
			foundEn = true
		}
		if t.Lang == "ar" {
			foundAr = true
		}
	}
	if !foundEn || !foundAr {
		return nil, apperrors.BadRequest("Both 'en' and 'ar' translations are required", nil)
	}

	// StartAt must be in the future
	if !req.StartAt.After(time.Now()) {
		return nil, apperrors.BadRequest("start_at must be in the future", nil)
	}
	if req.EndAt != nil && !req.EndAt.After(req.StartAt) {
		return nil, apperrors.BadRequest("end_at must be after start_at", nil)
	}

	// Type-specific checks
	if req.Type == "coupon" {
		if req.CouponCode == "" {
			return nil, apperrors.BadRequest("coupon_code is required for coupon type", nil)
		}
		// uniqueness per store
		exists, err := s.repo.CouponExistsForStore(ctx, req.StoreID, req.CouponCode)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to validate coupon code", err)
		}
		if exists {
			return nil, apperrors.Conflict("coupon code already exists for this store", nil)
		}
	}

	if req.Type == "bundle" {
		if len(req.BundleItems) == 0 {
			return nil, apperrors.BadRequest("bundle_items are required for bundle type", nil)
		}
		// validate each product exists and is available for the same store
		for _, item := range req.BundleItems {
			// MenuRepository expects storeID param
			_, err := s.menuRepo.GetByID(ctx, item.ProductID, req.StoreID)
			if err != nil {
				return nil, apperrors.BadRequest("bundle product does not exist or not available in store", err)
			}
			if item.Quantity < 1 {
				return nil, apperrors.BadRequest("bundle product quantity must be >= 1", nil)
			}
		}
	}

	// Prepare models
	offer := &offermodels.Offer{}
	offer.StoreID = req.StoreID
	offer.Type = offermodels.OfferType(req.Type)
	offer.Status = offermodels.OfferStatusDraft
	offer.DiscountType = offermodels.DiscountType(req.DiscountType)
	offer.Value = req.Value
	offer.StartAt = req.StartAt
	offer.EndAt = req.EndAt
	offer.MaxOfUsages = req.MaxOfUsages
	offer.MaxPerUser = req.MaxPerUser
	// CreatedBy parse
	if id, err := uuid.Parse(actorID); err == nil {
		offer.CreatedBy = id
	}

	var translations []offermodels.OfferTranslation
	for _, t := range req.Translations {
		// name and description stored as separate field rows; create two translation rows
		translations = append(translations, offermodels.OfferTranslation{Field: "name", Lang: t.Lang, Value: t.Name})
		translations = append(translations, offermodels.OfferTranslation{Field: "description", Lang: t.Lang, Value: t.Description})
	}

	var coupon *offermodels.Coupon
	var bundle *offermodels.Bundle
	var bundleProducts []offermodels.BundleProduct

	if req.Type == "coupon" {
		coupon = &offermodels.Coupon{Code: req.CouponCode}
	}
	if req.Type == "bundle" {
		bundle = &offermodels.Bundle{}
		for _, p := range req.BundleItems {
			bundleProducts = append(bundleProducts, offermodels.BundleProduct{ProductID: p.ProductID, Quantity: p.Quantity})
		}
	}

	// Persist in transaction
	if err := s.repo.CreateOfferWithRelations(ctx, offer, translations, coupon, bundle, bundleProducts); err != nil {
		fmt.Println("Error: ", err)
		return nil, apperrors.InternalServerError("Failed to persist offer", err)
	}

	return offer, nil
}
