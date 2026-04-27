package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
	offerrepo "github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/gorm"
)

type OffersService interface {
	Create(ctx context.Context, req *dto.CreateOfferRequest, actorID string, role string) (*offermodels.Offer, error)
	Update(ctx context.Context, offerID uuid.UUID, req *dto.UpdateOfferRequest, actorID string, role string) (*offermodels.Offer, error)
	// List returns offers matching filters with translations resolved to preferred lang
	List(ctx context.Context, req *dto.ListOffersRequest, actorID string, role string, lang string) ([]dto.OfferResponse, int64, error)
	Get(ctx context.Context, offerID uuid.UUID, actorID string, role string, lang string) (*dto.OfferDetailResponse, error)
	Deactivate(ctx context.Context, offerID uuid.UUID, actorID string, role string) error
	// Delete removes an offer (soft-delete). Only allowed for admin or store owner of the store, and only when offer.Status == draft.
	Delete(ctx context.Context, offerID uuid.UUID, actorID string, role string) error
	Activate(ctx context.Context, offerID uuid.UUID, actorID string, role string) error
	// Bundle products management
	AddBundleProducts(ctx context.Context, offerID uuid.UUID, items []dto.BundleProductDTO, actorID string, role string) ([]dto.BundleProductResponse, error)
	RemoveBundleProduct(ctx context.Context, offerID uuid.UUID, productID uuid.UUID, actorID string, role string) error
}

type offersService struct {
	repo     offerrepo.OffersRepository
	menuRepo repository.MenuRepository
}

func NewOffersService(repo offerrepo.OffersRepository, menuRepo repository.MenuRepository) OffersService {
	return &offersService{repo: repo, menuRepo: menuRepo}
}

func (s *offersService) Create(ctx context.Context, req *dto.CreateOfferRequest, actorID string, role string) (*offermodels.Offer, error) {
	// ensure store exists
	exists, err := s.repo.StoreExists(ctx, req.StoreID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to validate store", err)
	}
	if !exists {
		return nil, apperrors.ErrStoreNotFound
	}

	// Authorization: only admin or store_owner (who owns the store) can create offers
	authOffer := &offermodels.Offer{StoreID: req.StoreID}
	if err := s.authorizeActorForStore(ctx, authOffer, actorID, role); err != nil {
		return nil, err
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

	// Normalize times to UTC and ensure reasonable start/end
	now := time.Now().UTC()
	req.StartAt = req.StartAt.UTC()
	if !req.StartAt.After(now) {
		// if provided start is in the past, default to now to avoid drafts
		req.StartAt = now
	}
	if req.EndAt != nil {
		*req.EndAt = req.EndAt.UTC()
		if !req.EndAt.After(req.StartAt) {
			return nil, apperrors.BadRequest("end_at must be after start_at", nil)
		}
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
	// Newly created offers are active by default
	offer.Status = offermodels.OfferStatusActive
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
		return nil, apperrors.InternalServerError("Failed to persist offer", err)
	}

	return offer, nil
}

func (s *offersService) Update(ctx context.Context, offerID uuid.UUID, req *dto.UpdateOfferRequest, actorID string, role string) (*offermodels.Offer, error) {
	// load existing
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load offer", err)
	}

	// authorization: admin can update any offer; store_owner only on their store
	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return nil, err
	}

	// Editable only when draft: discount_type, value, start_at, coupon.code (for coupon type)
	if offer.Status != offermodels.OfferStatusDraft {
		if req.DiscountType != nil || req.Value != nil || req.StartAt != nil {
			return nil, apperrors.BadRequest("Only draft offers can modify discount_type, value or start_at", nil)
		}
		if offer.Type == offermodels.OfferTypeCoupon && req.CouponCode != nil {
			return nil, apperrors.BadRequest("Only draft offers can modify coupon code", nil)
		}
	}

	// Always editable: end_at, max_of_usages, max_per_user, translations
	if req.EndAt != nil {
		offer.EndAt = req.EndAt
	}
	if req.MaxOfUsages != nil {
		offer.MaxOfUsages = req.MaxOfUsages
	}
	if req.MaxPerUser != nil {
		offer.MaxPerUser = req.MaxPerUser
	}

	// Draft-only editable
	if req.DiscountType != nil {
		offer.DiscountType = offermodels.DiscountType(*req.DiscountType)
	}
	if req.Value != nil {
		offer.Value = req.Value
	}
	if req.StartAt != nil {
		// normalize to UTC and validate against now in UTC
		*req.StartAt = req.StartAt.UTC()
		now := time.Now().UTC()
		if !req.StartAt.After(now) {
			return nil, apperrors.BadRequest("start_at must be in the future", nil)
		}
		offer.StartAt = *req.StartAt
	}

	// Translations handling
	var translations []offermodels.OfferTranslation
	if req.Translations != nil {
		foundEn, foundAr := false, false
		for _, t := range *req.Translations {
			if t.Lang == "en" {
				foundEn = true
			}
			if t.Lang == "ar" {
				foundAr = true
			}
			translations = append(translations, offermodels.OfferTranslation{Field: "name", Lang: t.Lang, Value: t.Name})
			translations = append(translations, offermodels.OfferTranslation{Field: "description", Lang: t.Lang, Value: t.Description})
		}
		if !foundEn || !foundAr {
			return nil, apperrors.BadRequest("Both 'en' and 'ar' translations are required", nil)
		}
	}

	// Coupon uniqueness check
	var coupon *offermodels.Coupon
	if req.CouponCode != nil {
		if offer.Type != offermodels.OfferTypeCoupon {
			return nil, apperrors.BadRequest("coupon_code can only be set for coupon offers", nil)
		}
		exists, err := s.repo.CouponExistsForStoreExcept(ctx, offer.StoreID, *req.CouponCode, offer.ID)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to validate coupon code", err)
		}
		if exists {
			return nil, apperrors.Conflict("coupon code already exists for this store", nil)
		}
		coupon = &offermodels.Coupon{Code: *req.CouponCode}
	}

	// Persist (do not update bundle here)
	if err := s.repo.UpdateOfferWithRelations(ctx, offer, translations, coupon, nil, nil); err != nil {
		return nil, apperrors.InternalServerError("Failed to persist offer update", err)
	}

	return offer, nil
}

func (s *offersService) List(ctx context.Context, req *dto.ListOffersRequest, actorID string, role string, lang string) ([]dto.OfferResponse, int64, error) {
	// build repository filter
	var filter offerrepo.ListOffersFilter
	filter.Lang = lang
	filter.ActorRole = role
	if actorID != "" {
		if id, err := uuid.Parse(actorID); err == nil {
			filter.ActorID = &id
		}
	}
	if req != nil {
		if req.Search != "" {
			s := req.Search
			filter.Search = &s
		}
		filter.StoreID = req.StoreID
		filter.Type = req.Type
		filter.Status = req.Status
		filter.DiscountType = req.DiscountType
		filter.StartAtFrom = req.StartAtFrom
		filter.StartAtTo = req.StartAtTo
		filter.EndAtFrom = req.EndAtFrom
		filter.EndAtTo = req.EndAtTo
		filter.Limit = req.Limit
		filter.Offset = req.Offset
	}

	// public customers should only see active running bundles
	if role == "customer" || role == "" {
		filter.OnlyActiveBundles = true
	}

	offers, total, err := s.repo.ListOffers(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list offers", err)
	}

	// map to response
	resp := make([]dto.OfferResponse, 0, len(offers))
	for _, o := range offers {
		item := dto.OfferResponse{
			ID:           o.ID,
			StoreID:      o.StoreID,
			Type:         string(o.Type),
			Status:       string(o.Status),
			DiscountType: string(o.DiscountType),
			Value:        o.Value,
			StartAt:      o.StartAt,
			EndAt:        o.EndAt,
			MaxOfUsages:  o.MaxOfUsages,
			MaxPerUser:   o.MaxPerUser,
			Name:         getOfferTranslation(o.Translations, "name", lang),
			Description:  getOfferTranslation(o.Translations, "description", lang),
		}

		// store name
		if o.Store != nil {
			item.StoreName = getStoreTranslation(o.Store.Translations, "name", lang)
		}

		resp = append(resp, item)
	}

	return resp, total, nil
}

func (s *offersService) Get(ctx context.Context, offerID uuid.UUID, actorID string, role string, lang string) (*dto.OfferDetailResponse, error) {
	// load offer with relations scoped to requested language
	offer, err := s.repo.GetDetailByID(ctx, offerID, lang)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("offer not found", nil)
		}
		return nil, apperrors.InternalServerError("Failed to load offer", err)
	}

	// Authorization and visibility rules
	now := time.Now().UTC()

	switch role {
	case "admin":
		// full access
	case "store_owner":
		// ensure store is owned by actor
		ownerID, err := uuid.Parse(actorID)
		if err != nil {
			return nil, apperrors.Forbidden("insufficient permissions", nil)
		}
		ok, err := s.repo.StoreOwnedBy(ctx, offer.StoreID, ownerID)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to validate store ownership", err)
		}
		if !ok {
			return nil, apperrors.Forbidden("you are not the owner of this store", nil)
		}
	default:
		// treat as customer: only active bundle offers within start/end
		if offer.Type != offermodels.OfferTypeBundle || offer.Status != offermodels.OfferStatusActive {
			return nil, apperrors.NotFound("offer not found", nil)
		}
		if offer.StartAt.After(now) {
			return nil, apperrors.NotFound("offer not found", nil)
		}
		if offer.EndAt != nil && offer.EndAt.Before(now) {
			return nil, apperrors.NotFound("offer not found", nil)
		}
	}

	// map to DTO
	resp := &dto.OfferDetailResponse{
		ID:           offer.ID,
		StoreID:      offer.StoreID,
		Type:         string(offer.Type),
		Status:       string(offer.Status),
		DiscountType: string(offer.DiscountType),
		Value:        offer.Value,
		StartAt:      offer.StartAt,
		EndAt:        offer.EndAt,
		Name:         getOfferTranslation(offer.Translations, "name", lang),
		Description:  getOfferTranslation(offer.Translations, "description", lang),
	}
	// Only expose MaxOfUsages and MaxPerUser to admin and store_owner
	if role == "admin" || role == "store_owner" {
		resp.MaxOfUsages = offer.MaxOfUsages
		resp.MaxPerUser = offer.MaxPerUser
	}
	if offer.Store != nil {
		resp.StoreName = getStoreTranslation(offer.Store.Translations, "name", lang)
	}

	if offer.Bundle != nil {
		for _, bp := range offer.Bundle.BundleProducts {
			bpResp := dto.BundleProductResponse{ProductID: bp.ProductID, Quantity: bp.Quantity}
			if bp.Product != nil {
				bpResp.ProductName = getMenuItemTranslation(bp.Product.Translations, "name", lang)
			}
			resp.BundleProducts = append(resp.BundleProducts, bpResp)
		}
	}

	return resp, nil
}

func getOfferTranslation(translations []offermodels.OfferTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func getStoreTranslation(translations []storemodels.StoreTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func getMenuItemTranslation(translations []menumodels.MenuItemTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

// authorizeActorForStore centralizes authorization for actions tied to a store-owned resource.
func (s *offersService) authorizeActorForStore(ctx context.Context, offer *offermodels.Offer, actorID string, role string) error {
	if role == "admin" {
		return nil
	}
	if role == "store_owner" {
		ownerID, err := uuid.Parse(actorID)
		if err != nil {
			return apperrors.Forbidden("insufficient permissions", nil)
		}
		ok, err := s.repo.StoreOwnedBy(ctx, offer.StoreID, ownerID)
		if err != nil {
			return apperrors.InternalServerError("Failed to validate store ownership", err)
		}
		if !ok {
			return apperrors.Forbidden("you are not the owner of this store", nil)
		}
		return nil
	}
	return apperrors.Forbidden("insufficient permissions", nil)
}

func (s *offersService) Deactivate(ctx context.Context, offerID uuid.UUID, actorID string, role string) error {
	// load existing offer
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		return apperrors.InternalServerError("Failed to load offer", err)
	}

	// authorization: admin can act on any offer; store_owner only on their store
	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return err
	}

	if err := s.repo.DeactivateOffer(ctx, offerID); err != nil {
		return apperrors.InternalServerError("Failed to deactivate offer", err)
	}
	return nil
}

func (s *offersService) Delete(ctx context.Context, offerID uuid.UUID, actorID string, role string) error {
	// load existing
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		return apperrors.InternalServerError("Failed to load offer or offer not found", err)
	}

	// Not found handling: repo.GetByID returns error; assume caller expects NotFound when appropriate
	if offer == nil || offer.ID == uuid.Nil {
		return apperrors.NotFound("offer not found", nil)
	}

	// authorization
	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return err
	}

	// only draft offers can be deleted
	if offer.Status != offermodels.OfferStatusDraft {
		return apperrors.BadRequest("only draft offers can be deleted", nil)
	}

	// perform soft-delete via repository
	if err := s.repo.DeleteOffer(ctx, offerID); err != nil {
		return apperrors.InternalServerError("Failed to delete offer", err)
	}

	return nil
}

func (s *offersService) Activate(ctx context.Context, offerID uuid.UUID, actorID string, role string) error {
	// load existing offer
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		return apperrors.InternalServerError("Failed to load offer", err)
	}

	// authorization
	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return err
	}

	// only draft offers can be activated
	if offer.Status != offermodels.OfferStatusDraft {
		return apperrors.BadRequest("only draft offers can be activated", nil)
	}

	// compute activation time in UTC and validate against end_at
	now := time.Now().UTC()
	if offer.EndAt != nil {
		if !now.Before(offer.EndAt.UTC()) {
			return apperrors.BadRequest("cannot activate: offer already ended", nil)
		}
	}

	if err := s.repo.ActivateOffer(ctx, offerID, now); err != nil {
		return apperrors.InternalServerError("Failed to activate offer", err)
	}
	return nil
}

func (s *offersService) AddBundleProducts(ctx context.Context, offerID uuid.UUID, items []dto.BundleProductDTO, actorID string, role string) ([]dto.BundleProductResponse, error) {
	// load existing offer
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("offer not found", nil)
		}
		return nil, apperrors.InternalServerError("Failed to load offer", err)
	}

	// ensure offer is a bundle
	if offer.Type != offermodels.OfferTypeBundle {
		return nil, apperrors.BadRequest("offer is not a bundle", nil)
	}

	// authorization
	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return nil, err
	}

	// only draft offers editable
	if offer.Status != offermodels.OfferStatusDraft {
		return nil, apperrors.BadRequest("only draft offers can be modified", nil)
	}

	// validate products and map to models
	var products []offermodels.BundleProduct
	for _, it := range items {
		mi, err := s.menuRepo.GetByID(ctx, it.ProductID, offer.StoreID)
		if err != nil {
			return nil, apperrors.BadRequest("bundle product does not exist or not available in store", err)
		}
		if mi == nil || !mi.IsAvailable || !mi.IsActive {
			return nil, apperrors.BadRequest("bundle product is not available", nil)
		}
		if it.Quantity < 1 {
			return nil, apperrors.BadRequest("bundle product quantity must be >= 1", nil)
		}
		products = append(products, offermodels.BundleProduct{ProductID: it.ProductID, Quantity: it.Quantity})
	}

	if err := s.repo.AddBundleProducts(ctx, offerID, products); err != nil {
		return nil, apperrors.InternalServerError("Failed to add bundle products", err)
	}

	// return updated bundle products (load detail with en translations)
	detail, err := s.repo.GetDetailByID(ctx, offerID, "en")
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load updated bundle", err)
	}

	var resp []dto.BundleProductResponse
	if detail.Bundle != nil {
		for _, bp := range detail.Bundle.BundleProducts {
			br := dto.BundleProductResponse{ProductID: bp.ProductID, Quantity: bp.Quantity}
			if bp.Product != nil {
				br.ProductName = getMenuItemTranslation(bp.Product.Translations, "name", "en")
			}
			resp = append(resp, br)
		}
	}
	return resp, nil
}

func (s *offersService) RemoveBundleProduct(ctx context.Context, offerID uuid.UUID, productID uuid.UUID, actorID string, role string) error {
	// load existing offer
	offer, err := s.repo.GetByID(ctx, offerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("offer not found", nil)
		}
		return apperrors.InternalServerError("Failed to load offer", err)
	}

	if offer.Type != offermodels.OfferTypeBundle {
		return apperrors.BadRequest("offer is not a bundle", nil)
	}

	if err := s.authorizeActorForStore(ctx, offer, actorID, role); err != nil {
		return err
	}

	if offer.Status != offermodels.OfferStatusDraft {
		return apperrors.BadRequest("only draft offers can be modified", nil)
	}

	if err := s.repo.RemoveBundleProduct(ctx, offerID, productID); err != nil {
		return apperrors.InternalServerError("Failed to remove bundle product", err)
	}
	return nil
}
