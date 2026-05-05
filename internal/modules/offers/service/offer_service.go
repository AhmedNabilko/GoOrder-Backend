package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"math"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartRepository "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	storeRepository "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

type OfferService interface {
	CreateOffer(ctx context.Context, req *dto.CreateOfferRequest, actorID, actorRole string) (*models.Offer, error)
	ListOffers(ctx context.Context, req dto.OfferListQueryRequest, actorID, actorRole, lang string) ([]dto.OfferResponse, int64, error)
	ChangeOfferStatus(ctx context.Context, offerID uuid.UUID, actorID, actorRole string, status string) error
	DeleteOffer(ctx context.Context, offerID uuid.UUID, actorID, actorRole string) error
	CountOfferUsage(ctx context.Context, offerID uuid.UUID) (int64, error)
	EvaluateCoupon(ctx context.Context, customerID uuid.UUID, storeID uuid.UUID, couponCode string, lang string) (uuid.UUID, float64, float64, float64, error)
}

type offerService struct {
	offerRepo  repository.OfferRepository
	couponRepo repository.OfferCouponRepository
	storeRepo  storeRepository.StoreRepository
	usageRepo  repository.OfferUsageRepository
	handlers   map[models.OfferType]OfferTypeHandler
	cartRepo   cartRepository.CartRepository
}

func NewOfferService(
	offerRepo repository.OfferRepository,
	couponRepo repository.OfferCouponRepository,
	bundleItemRepo repository.BundleItemRepository,
	discountProductRepo repository.DiscountProductRepository,
	storeRepo storeRepository.StoreRepository,
	usageRepo repository.OfferUsageRepository,
	cartRepo cartRepository.CartRepository,
) OfferService {
	handlers := map[models.OfferType]OfferTypeHandler{
		models.OfferTypeCoupon:   NewCouponOfferHandler(couponRepo),
		models.OfferTypeBundle:   NewBundleOfferHandler(bundleItemRepo),
		models.OfferTypeDiscount: NewDiscountOfferHandler(discountProductRepo),
	}

	return &offerService{
		offerRepo:  offerRepo,
		couponRepo: couponRepo,
		storeRepo:  storeRepo,
		usageRepo:  usageRepo,
		handlers:   handlers,
		cartRepo:   cartRepo,
	}
}

func (s *offerService) EvaluateCoupon(ctx context.Context, customerID uuid.UUID, storeID uuid.UUID, couponCode string, lang string) (uuid.UUID, float64, float64, float64, error) {
	code := strings.TrimSpace(couponCode)
	if code == "" {
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Coupon code is required", nil)
	}

	coupon, err := s.couponRepo.GetByCodeAndStoreID(ctx, storeID, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, 0, 0, 0, apperrors.NotFound("Coupon invalid or expired", nil)
		}
		return uuid.Nil, 0, 0, 0, err
	}

	if coupon.Offer == nil {
		return uuid.Nil, 0, 0, 0, apperrors.InternalServerError("Coupon offer relationship not loaded", nil)
	}
	offer := coupon.Offer

	if offer.Status != "active" {
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Offer is not active", nil)
	}

	now := time.Now().UTC()
	if offer.EndAt != nil && offer.EndAt.Before(now) {
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Offer has expired", nil)
	}

	if offer.MaxOfUsers != nil {
		count, err := s.usageRepo.CountByOfferID(ctx, offer.ID)
		if err != nil {
			return uuid.Nil, 0, 0, 0, err
		}
		if count >= int64(*offer.MaxOfUsers) {
			return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Offer usage limit reached", nil)
		}
	}

	cart, err := s.cartRepo.GetCartWithItemsByCustomerID(ctx, customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, 0, 0, 0, apperrors.NotFound("Cart not found", nil)
		}
		return uuid.Nil, 0, 0, 0, err
	}

	if cart.StoreID == nil {
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Cart has no store assigned", nil)
	}
	if *cart.StoreID != storeID {
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Cart store does not match provided store", nil)
	}

	subtotal := 0.0
	for _, item := range cart.Items {
		subtotal += item.TotalPrice
	}

	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, 0, 0, 0, apperrors.NotFound("Store not found", nil)
		}
		return uuid.Nil, 0, 0, 0, err
	}

	delivery := 0.0
	if store.HasDelivery {
		if store.DeliveryFee != nil {
			delivery = *store.DeliveryFee
		}
	}

	var applied float64
	switch models.DiscountType(offer.DiscountType) {
	case models.DiscountTypeValue:
		applied = math.Min(offer.Value, subtotal)
	case models.DiscountTypePercentage:
		applied = subtotal * (offer.Value / 100.0)
	case models.DiscountTypeFreeShipping:
		applied = 0
		delivery = 0
	default:
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("Unsupported discount type", nil)
	}

	newSubtotal := subtotal - applied
	if newSubtotal < 0 {
		// newSubtotal = 0
		return uuid.Nil, 0, 0, 0, apperrors.BadRequest("This offer invalid", nil)
	}

	return offer.ID, newSubtotal, delivery, applied, nil
}

func (s *offerService) CreateOffer(ctx context.Context, req *dto.CreateOfferRequest, actorID, actorRole string) (*models.Offer, error) {
	if err := s.validateRequest(req); err != nil {
		return nil, err
	}

	if err := s.validateStoreAccess(ctx, req, actorID, actorRole); err != nil {
		return nil, err
	}

	handler, err := s.getHandler(req.Type)
	if err != nil {
		return nil, err
	}

	if err := handler.Validate(ctx, req); err != nil {
		return nil, err
	}

	offer, err := s.buildOffer(req, actorID)
	if err != nil {
		return nil, err
	}

	err = s.persistOffer(ctx, offer, handler, req)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to create offer", err)
	}

	return offer, nil
}

func (s *offerService) ListOffers(ctx context.Context, req dto.OfferListQueryRequest, actorID, actorRole, lang string) ([]dto.OfferResponse, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	filter := repository.OfferFilter{
		Type:         req.Type,
		DiscountType: req.DiscountType,
		Status:       req.Status,
		Page:         req.Page,
		Limit:        req.Limit,
	}

	if usermodels.UserRole(actorRole) == usermodels.RoleStoreOwner {
		ownerUUID, err := uuid.Parse(actorID)
		if err != nil {
			return nil, 0, apperrors.BadRequest("Invalid actor ID", err)
		}

		store, err := s.storeRepo.GetByOwnerID(ctx, ownerUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return []dto.OfferResponse{}, 0, nil
			}
			return nil, 0, err
		}

		filter.StoreID = &store.ID
	} else {
		if req.StoreID != nil {
			storeUUID, err := uuid.Parse(*req.StoreID)
			if err != nil {
				return nil, 0, apperrors.BadRequest("Invalid store_id filter", err)
			}
			filter.StoreID = &storeUUID
		}
	}

	offers, total, err := s.offerRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list offers", err)
	}

	results := make([]dto.OfferResponse, 0, len(offers))
	for _, offer := range offers {
		results = append(results, mapOfferToResponse(&offer, lang))
	}

	return results, total, nil
}

func (s *offerService) ChangeOfferStatus(ctx context.Context, offerID uuid.UUID, actorID, actorRole string, status string) error {
	offer, err := s.getOfferForManagement(ctx, offerID, actorID, actorRole)
	if err != nil {
		return err
	}

	if status != "inactive" {
		return apperrors.BadRequest("Only inactive status is allowed for this endpoint", nil)
	}

	if offer.Status != "active" {
		return apperrors.BadRequest("Offer status can only be changed from active to inactive", nil)
	}

	return s.offerRepo.UpdateStatus(ctx, offerID, status)
}

func (s *offerService) DeleteOffer(ctx context.Context, offerID uuid.UUID, actorID, actorRole string) error {
	_, err := s.getOfferForManagement(ctx, offerID, actorID, actorRole)
	if err != nil {
		return err
	}

	return s.offerRepo.Delete(ctx, offerID)
}

func (s *offerService) CountOfferUsage(ctx context.Context, offerID uuid.UUID) (int64, error) {
	_, err := s.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, apperrors.NotFound("Offer not found", nil)
		}
		return 0, err
	}

	return s.usageRepo.CountByOfferID(ctx, offerID)
}

func (s *offerService) getOfferForManagement(ctx context.Context, offerID uuid.UUID, actorID, actorRole string) (*models.Offer, error) {
	offer, err := s.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Offer not found", nil)
		}
		return nil, err
	}

	if usermodels.UserRole(actorRole) != usermodels.RoleStoreOwner {
		return offer, nil
	}

	ownerUUID, err := uuid.Parse(actorID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid actor ID", err)
	}

	if offer.Store == nil {
		return nil, apperrors.InternalServerError("Offer store relationship not loaded", nil)
	}

	if offer.Store.OwnerID != ownerUUID {
		return nil, apperrors.Forbidden("Store owner can only manage offers for their own store", nil)
	}

	return offer, nil
}

func mapOfferToResponse(offer *models.Offer, lang string) dto.OfferResponse {
	name := dto.LocalizedText{}
	description := dto.LocalizedText{}
	for _, translation := range offer.Translations {
		switch translation.Field {
		case "name":
			if translation.Lang == "en" {
				name.En = translation.Value
			} else if translation.Lang == "ar" {
				name.Ar = translation.Value
			}
		case "description":
			if translation.Lang == "en" {
				description.En = translation.Value
			} else if translation.Lang == "ar" {
				description.Ar = translation.Value
			}
		}
	}

	// Map bundle items if present
	bundleItems := make([]dto.BundleItemResponse, 0, len(offer.BundleItems))
	for _, item := range offer.BundleItems {
		bundleItems = append(bundleItems, dto.BundleItemResponse{
			MenuItemID: item.MenuItemID,
			VariantID:  item.VariantID,
			ValueID:    item.ValueID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
		})
	}

	// Map discount items if present
	discountItems := make([]dto.DiscountItemResponse, 0, len(offer.DiscountProducts))
	for _, item := range offer.DiscountProducts {
		discountItems = append(discountItems, dto.DiscountItemResponse{
			MenuItemID: item.MenuItemID,
			VariantID:  item.VariantID,
			ValueID:    item.ValueID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
		})
	}

	return dto.OfferResponse{
		ID:            offer.ID,
		StoreID:       offer.StoreID,
		Type:          string(offer.Type),
		DiscountType:  string(offer.DiscountType),
		Value:         offer.Value,
		StartAt:       offer.StartAt,
		EndAt:         offer.EndAt,
		Status:        offer.Status,
		MaxOfUsers:    offer.MaxOfUsers,
		CreatedBy:     offer.CreatedBy,
		StoreName:     resolveStoreName(offer.Store, lang),
		ImageURL:      offer.ImageURL,
		CreatedAt:     offer.CreatedAt,
		UpdatedAt:     offer.UpdatedAt,
		Name:          name,
		Description:   description,
		BundleItems:   bundleItems,
		DiscountItems: discountItems,
		Code:          offer.CupondeCode.Code,
	}
}

func ToOfferResponse(offer *models.Offer, lang string) dto.OfferResponse {
	return mapOfferToResponse(offer, lang)
}

func resolveStoreName(store *storeModels.Store, lang string) string {
	if store == nil {
		return ""
	}
	name := ""
	for _, translation := range store.Translations {
		if translation.Field != "name" {
			continue
		}
		if translation.Lang == lang {
			return translation.Value
		}
		if translation.Lang == "en" {
			name = translation.Value
		}
	}
	return name
}

func (s *offerService) validateRequest(req *dto.CreateOfferRequest) error {
	if err := s.validateTranslations(req); err != nil {
		return err
	}

	return s.validateCommonFields(req)
}

func (s *offerService) getHandler(offerType string) (OfferTypeHandler, error) {
	handler, ok := s.handlers[models.OfferType(offerType)]
	if !ok {
		return nil, apperrors.BadRequest("Offer type is not supported", nil)
	}

	return handler, nil
}

func (s *offerService) buildOffer(req *dto.CreateOfferRequest, actorID string) (*models.Offer, error) {
	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid store ID", err)
	}

	actorUUID, err := uuid.Parse(actorID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid actor ID", err)
	}

	startAt, err := parseTime(req.StartAt)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid start_at format; use RFC3339", err)
	}

	if startAt.Before(time.Now().UTC()) {
		return nil, apperrors.BadRequest("start_at must be in the future or present", nil)
	}

	endAt, err := parseOptionalEndAt(req.EndAt, startAt)
	if err != nil {
		return nil, err
	}

	// Default discount_type to "value" for bundles
	discountType := req.DiscountType
	if req.Type == "bundle" && discountType == "" {
		discountType = "value"
	}

	offer := &models.Offer{
		StoreID:      storeID,
		Type:         models.OfferType(req.Type),
		DiscountType: models.DiscountType(discountType),
		Value:        req.Value,
		StartAt:      startAt,
		EndAt:        endAt,
		Status:       "active",
		MaxOfUsers:   req.MaxOfUsers,
		CreatedBy:    actorUUID,
		ImageURL:     req.ImageURL,
	}

	offer.Translations = []models.OfferTranslation{
		{Field: "name", Lang: "en", Value: strings.TrimSpace(req.Name.En)},
		{Field: "name", Lang: "ar", Value: strings.TrimSpace(req.Name.Ar)},
		{Field: "description", Lang: "en", Value: strings.TrimSpace(req.Description.En)},
		{Field: "description", Lang: "ar", Value: strings.TrimSpace(req.Description.Ar)},
	}

	return offer, nil
}

func (s *offerService) persistOffer(ctx context.Context, offer *models.Offer, handler OfferTypeHandler, req *dto.CreateOfferRequest) error {
	return s.offerRepo.GetDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.offerRepo.CreateWithTx(ctx, tx, offer); err != nil {
			return err
		}

		return handler.Persist(ctx, tx, req, offer)
	})
}

func parseOptionalEndAt(endAt *string, startAt time.Time) (*time.Time, error) {
	if endAt == nil {
		return nil, nil
	}

	parsed, err := parseTime(*endAt)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid end_at format; use RFC3339", err)
	}

	if parsed.Before(startAt) {
		return nil, apperrors.BadRequest("end_at must be after start_at", nil)
	}

	return &parsed, nil
}

func (s *offerService) validateTranslations(req *dto.CreateOfferRequest) error {
	if strings.TrimSpace(req.Name.En) == "" || strings.TrimSpace(req.Name.Ar) == "" {
		return apperrors.BadRequest("Offer name must be provided in both supported languages", nil)
	}
	if strings.TrimSpace(req.Description.En) == "" || strings.TrimSpace(req.Description.Ar) == "" {
		return apperrors.BadRequest("Offer description must be provided in both supported languages", nil)
	}
	return nil
}

func (s *offerService) validateCommonFields(req *dto.CreateOfferRequest) error {
	supportedOfferTypes := map[string]struct{}{
		"coupon":   {},
		"bundle":   {},
		"discount": {},
	}
	if _, ok := supportedOfferTypes[req.Type]; !ok {
		return apperrors.BadRequest("Invalid offer type", nil)
	}

	if req.Type != "bundle" {
		supportedDiscountTypes := map[string]struct{}{
			"value":         {},
			"percentage":    {},
			"free_shipping": {},
		}
		if _, ok := supportedDiscountTypes[req.DiscountType]; !ok {
			return apperrors.BadRequest("Discount type is required for non-bundle offers", nil)
		}
	}

	if req.ImageURL != nil && req.Type != "bundle" && req.Type != "discount" {
		return apperrors.BadRequest("image_url is only supported for bundle or discount offers", nil)
	}

	if req.Value <= 0 {
		return apperrors.BadRequest("Offer value must be greater than zero", nil)
	}

	if req.StartAt == "" {
		return apperrors.BadRequest("Start date is required", nil)
	}

	if req.MaxOfUsers != nil && *req.MaxOfUsers < 1 {
		return apperrors.BadRequest("max_of_users must be at least 1", nil)
	}

	if req.DiscountType == "percentage" && req.Value > 100 {
		return apperrors.BadRequest("Percentage discount cannot exceed 100%", nil)
	}

	return nil
}

func parseTime(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func (s *offerService) validateStoreAccess(ctx context.Context, req *dto.CreateOfferRequest, actorID, actorRole string) error {
	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return apperrors.BadRequest("Invalid store ID", err)
	}

	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Store not found", nil)
		}
		return err
	}

	if usermodels.UserRole(actorRole) != usermodels.RoleStoreOwner {
		return nil
	}

	ownerID, err := uuid.Parse(actorID)
	if err != nil {
		return apperrors.BadRequest("Invalid actor ID", err)
	}

	if store.OwnerID != ownerID {
		return apperrors.Forbidden("Store owner can only create offers for their own store", nil)
	}

	return nil
}
