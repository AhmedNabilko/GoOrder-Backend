package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartRepository "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	menuModels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	menuRepository "github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	storeRepository "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type OfferService interface {
	CreateOffer(ctx context.Context, req *dto.CreateOfferRequest, actorID, actorRole string) (*models.Offer, error)
	ListOffers(ctx context.Context, req dto.OfferListQueryRequest, actorID, actorRole, lang string) ([]dto.OfferResponse, int64, error)
	ListActivePublicOffers(ctx context.Context, req dto.PublicOfferListRequest, lang string) ([]dto.PublicOfferResponse, int64, error)
	GetActivePublicOfferByID(ctx context.Context, offerID uuid.UUID, lang string) (*dto.PublicOfferResponse, error)
	GetOfferByID(ctx context.Context, offerID uuid.UUID, actorID, actorRole, lang string) (*dto.OfferResponse, error)
	ChangeOfferStatus(ctx context.Context, offerID uuid.UUID, actorID, actorRole string, status string) error
	UpdateOffer(ctx context.Context, offerID uuid.UUID, req *dto.UpdateOfferRequest, actorID, actorRole string) (*models.Offer, error)
	DeleteOffer(ctx context.Context, offerID uuid.UUID, actorID, actorRole string) error
	CountOfferUsage(ctx context.Context, offerID uuid.UUID) (int64, error)
	EvaluateCoupon(ctx context.Context, customerID uuid.UUID, storeID uuid.UUID, couponCode string, lang string) (uuid.UUID, float64, float64, float64, error)
}

type MenuItemDiscountPrice struct {
	OfferID     uuid.UUID
	PriceBefore float64
	PriceAfter  float64
}

type offerService struct {
	offerRepo  repository.OfferRepository
	couponRepo repository.OfferCouponRepository
	storeRepo  storeRepository.StoreRepository
	usageRepo  repository.OfferUsageRepository
	handlers   map[models.OfferType]OfferTypeHandler
	cartRepo   cartRepository.CartRepository
	menuRepo   menuRepository.MenuRepository
}

func NewOfferService(
	offerRepo repository.OfferRepository,
	couponRepo repository.OfferCouponRepository,
	bundleItemRepo repository.BundleItemRepository,
	discountProductRepo repository.DiscountProductRepository,
	storeRepo storeRepository.StoreRepository,
	usageRepo repository.OfferUsageRepository,
	cartRepo cartRepository.CartRepository,
	menuRepo menuRepository.MenuRepository,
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
		menuRepo:   menuRepo,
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
		SortBy:       req.SortBy,
		SortDir:      req.SortDir,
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

func (s *offerService) ListActivePublicOffers(ctx context.Context, req dto.PublicOfferListRequest, lang string) ([]dto.PublicOfferResponse, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	filter := repository.PublicOfferFilter{
		StoreID:      req.StoreID,
		Type:         req.Type,
		DiscountType: req.DiscountType,
		Page:         req.Page,
		PageSize:     req.PageSize,
		SortBy:       req.SortBy,
		SortDir:      req.SortDir,
	}

	offers, total, err := s.offerRepo.FindActivePublic(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list offers", err)
	}

	menuItemMap, err := s.loadMenuItemsForOffers(ctx, offers)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to load offer items", err)
	}

	results := make([]dto.PublicOfferResponse, 0, len(offers))
	for i := range offers {
		results = append(results, mapOfferToPublicResponse(&offers[i], lang, menuItemMap))
	}

	return results, total, nil
}

func (s *offerService) GetActivePublicOfferByID(ctx context.Context, offerID uuid.UUID, lang string) (*dto.PublicOfferResponse, error) {
	offer, err := s.offerRepo.GetActiveByID(ctx, offerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Offer not found", nil)
		}
		return nil, err
	}

	menuItemMap, err := s.loadMenuItemsForOffers(ctx, []models.Offer{*offer})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load offer items", err)
	}

	resp := mapOfferToPublicResponse(offer, lang, menuItemMap)
	return &resp, nil
}

func (s *offerService) GetOfferByID(ctx context.Context, offerID uuid.UUID, actorID, actorRole, lang string) (*dto.OfferResponse, error) {
	offer, err := s.getOfferForManagement(ctx, offerID, actorID, actorRole)
	if err != nil {
		return nil, err
	}

	resp := mapOfferToResponse(offer, lang)
	return &resp, nil
}

func (s *offerService) ChangeOfferStatus(ctx context.Context, offerID uuid.UUID, actorID, actorRole string, status string) error {
	offer, err := s.getOfferForManagement(ctx, offerID, actorID, actorRole)
	if err != nil {
		return err
	}

	if status != "active" && status != "inactive" {
		return apperrors.BadRequest("Status must be active or inactive", nil)
	}

	now := time.Now().UTC()
	if offer.EndAt != nil && offer.EndAt.Before(now) {
		if offer.Status != "expired" {
			if err := s.offerRepo.UpdateStatus(ctx, offerID, "expired"); err != nil {
				return err
			}
		}
		return apperrors.BadRequest("Offer has expired", nil)
	}

	return s.offerRepo.UpdateStatus(ctx, offerID, status)
}

func (s *offerService) UpdateOffer(ctx context.Context, offerID uuid.UUID, req *dto.UpdateOfferRequest, actorID, actorRole string) (*models.Offer, error) {
	if req == nil {
		return nil, apperrors.BadRequest("Update payload is required", nil)
	}

	offer, err := s.getOfferForManagement(ctx, offerID, actorID, actorRole)
	if err != nil {
		return nil, err
	}

	if req.ImageURL != nil && offer.Type != models.OfferTypeBundle && offer.Type != models.OfferTypeDiscount {
		return nil, apperrors.BadRequest("image is only supported for bundle or discount offers", nil)
	}

	updates := map[string]interface{}{}

	startAt := offer.StartAt
	if req.StartAt != nil {
		parsedStart, err := parseTime(*req.StartAt)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid start_at format; use RFC3339", err)
		}
		if parsedStart.Before(time.Now().UTC()) {
			return nil, apperrors.BadRequest("start_at must be in the future or present", nil)
		}
		startAt = parsedStart
		updates["start_at"] = parsedStart
	}

	endAt := offer.EndAt
	if req.EndAtProvided {
		if req.EndAt == nil {
			endAt = nil
		} else {
			parsedEnd, err := parseTime(*req.EndAt)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid end_at format; use RFC3339", err)
			}
			endAt = &parsedEnd
		}

		updates["end_at"] = endAt
	}

	if endAt != nil && endAt.Before(startAt) {
		return nil, apperrors.BadRequest("end_at must be after start_at", nil)
	}

	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}

	updateTranslations := req.Name != nil || req.Description != nil
	translations := make([]models.OfferTranslation, 0)
	if updateTranslations {
		translations, err = buildUpdatedOfferTranslations(offer, req)
		if err != nil {
			return nil, err
		}
	}

	if len(updates) == 0 && !updateTranslations {
		return nil, apperrors.BadRequest("No fields to update", nil)
	}

	if endAt != nil && endAt.Before(time.Now().UTC()) {
		updates["status"] = "expired"
	}

	err = s.offerRepo.GetDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.WithContext(ctx).
				Model(&models.Offer{}).
				Where("id = ?", offer.ID).
				Updates(updates).Error; err != nil {
				return err
			}
		}

		if updateTranslations {
			if err := tx.WithContext(ctx).
				Where("offer_id = ?", offer.ID).
				Delete(&models.OfferTranslation{}).Error; err != nil {
				return err
			}

			for i := range translations {
				translations[i].OfferID = offer.ID
			}
			if err := tx.WithContext(ctx).Omit("ID").Create(&translations).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to update offer", err)
	}

	updated, err := s.offerRepo.GetByIDWithDetails(ctx, offerID)
	if err != nil {
		return nil, err
	}

	return updated, nil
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
	offer, err := s.offerRepo.GetByIDWithDetails(ctx, offerID)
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

func buildUpdatedOfferTranslations(offer *models.Offer, req *dto.UpdateOfferRequest) ([]models.OfferTranslation, error) {
	translations := make(map[string]map[string]string)
	for _, tr := range offer.Translations {
		if _, ok := translations[tr.Field]; !ok {
			translations[tr.Field] = make(map[string]string)
		}
		translations[tr.Field][tr.Lang] = tr.Value
	}

	if req.Name != nil {
		nameEn := strings.TrimSpace(req.Name.En)
		nameAr := strings.TrimSpace(req.Name.Ar)
		if nameEn == "" || nameAr == "" {
			return nil, apperrors.BadRequest("Offer name must be provided in both supported languages", nil)
		}
		if _, ok := translations["name"]; !ok {
			translations["name"] = make(map[string]string)
		}
		translations["name"]["en"] = nameEn
		translations["name"]["ar"] = nameAr
	}

	if req.Description != nil {
		descEn := strings.TrimSpace(req.Description.En)
		descAr := strings.TrimSpace(req.Description.Ar)
		if descEn == "" || descAr == "" {
			return nil, apperrors.BadRequest("Offer description must be provided in both supported languages", nil)
		}
		if _, ok := translations["description"]; !ok {
			translations["description"] = make(map[string]string)
		}
		translations["description"]["en"] = descEn
		translations["description"]["ar"] = descAr
	}

	result := make([]models.OfferTranslation, 0, 4)
	for _, field := range []string{"name", "description"} {
		langs, ok := translations[field]
		if !ok {
			return nil, apperrors.InternalServerError("Offer translations are missing", nil)
		}
		for _, lang := range []string{"en", "ar"} {
			value := strings.TrimSpace(langs[lang])
			if value == "" {
				return nil, apperrors.InternalServerError("Offer translations are incomplete", nil)
			}
			result = append(result, models.OfferTranslation{
				Field: field,
				Lang:  lang,
				Value: value,
			})
		}
	}

	return result, nil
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

func mapOfferToPublicResponse(offer *models.Offer, lang string, menuItemMap map[uuid.UUID]*menuModels.MenuItem) dto.PublicOfferResponse {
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

	bundleItems := make([]dto.PublicBundleItemResponse, 0, len(offer.BundleItems))
	for _, item := range offer.BundleItems {
		menuItem := menuItemMap[item.MenuItemID]
		itemName := resolveMenuItemName(menuItem, lang)
		if itemName == "" {
			itemName = item.ItemName
		}

		bundleItems = append(bundleItems, dto.PublicBundleItemResponse{
			MenuItemID:  item.MenuItemID,
			VariantID:   item.VariantID,
			ValueID:     item.ValueID,
			ItemName:    itemName,
			ItemImage:   resolveMenuItemImage(menuItem),
			VariantName: resolveOptionGroupName(menuItem, item.VariantID, lang),
			ValueName:   resolveOptionValueName(menuItem, item.ValueID, lang),
			Quantity:    item.Quantity,
		})
	}

	discountItems := make([]dto.PublicDiscountItemResponse, 0, len(offer.DiscountProducts))
	for _, item := range offer.DiscountProducts {
		menuItem := menuItemMap[item.MenuItemID]
		itemName := resolveMenuItemName(menuItem, lang)
		if itemName == "" {
			itemName = item.ItemName
		}

		priceBefore := resolveMenuItemPrice(menuItem, item.ValueID)
		priceAfter := calculateDiscountedPrice(priceBefore, offer)

		discountItems = append(discountItems, dto.PublicDiscountItemResponse{
			MenuItemID:  item.MenuItemID,
			VariantID:   item.VariantID,
			ValueID:     item.ValueID,
			ItemName:    itemName,
			ItemImage:   resolveMenuItemImage(menuItem),
			VariantName: resolveOptionGroupName(menuItem, item.VariantID, lang),
			ValueName:   resolveOptionValueName(menuItem, item.ValueID, lang),
			Quantity:    item.Quantity,
			PriceBefore: priceBefore,
			PriceAfter:  priceAfter,
		})
	}

	code := ""
	if offer.Type == models.OfferTypeCoupon {
		code = offer.CupondeCode.Code
	}

	return dto.PublicOfferResponse{
		ID:            offer.ID,
		StoreID:       offer.StoreID,
		Type:          string(offer.Type),
		DiscountType:  string(offer.DiscountType),
		Value:         offer.Value,
		StartAt:       offer.StartAt,
		EndAt:         offer.EndAt,
		StoreName:     resolveStoreName(offer.Store, lang),
		ImageURL:      offer.ImageURL,
		Name:          name,
		Description:   description,
		BundleItems:   bundleItems,
		DiscountItems: discountItems,
		Code:          code,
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

func (s *offerService) loadMenuItemsForOffers(ctx context.Context, offers []models.Offer) (map[uuid.UUID]*menuModels.MenuItem, error) {
	ids := make(map[uuid.UUID]struct{})
	for i := range offers {
		for _, item := range offers[i].BundleItems {
			ids[item.MenuItemID] = struct{}{}
		}
		for _, item := range offers[i].DiscountProducts {
			ids[item.MenuItemID] = struct{}{}
		}
	}

	if len(ids) == 0 {
		return map[uuid.UUID]*menuModels.MenuItem{}, nil
	}

	menuIDs := make([]uuid.UUID, 0, len(ids))
	for id := range ids {
		menuIDs = append(menuIDs, id)
	}

	items, err := s.menuRepo.GetByIDsWithDetails(ctx, menuIDs)
	if err != nil {
		return nil, err
	}

	itemMap := make(map[uuid.UUID]*menuModels.MenuItem, len(items))
	for i := range items {
		itemMap[items[i].ID] = &items[i]
	}

	return itemMap, nil
}

func resolveMenuItemName(item *menuModels.MenuItem, lang string) string {
	if item == nil {
		return ""
	}

	name := ""
	for _, tr := range item.Translations {
		if tr.Field != "name" {
			continue
		}
		if tr.Lang == lang {
			return tr.Value
		}
		if tr.Lang == "en" {
			name = tr.Value
		}
	}

	return name
}

func resolveMenuItemImage(item *menuModels.MenuItem) *string {
	if item == nil {
		return nil
	}

	var fallback *string
	for i := range item.Images {
		img := item.Images[i]
		if fallback == nil {
			fallback = &img.URL
		}
		if img.IsPrimary {
			return &img.URL
		}
	}

	return fallback
}

func resolveOptionGroupName(item *menuModels.MenuItem, groupID uuid.UUID, lang string) string {
	if item == nil {
		return ""
	}
	for _, group := range item.OptionGroups {
		if group.ID != groupID {
			continue
		}
		name := ""
		for _, tr := range group.Translations {
			if tr.Field != "name" {
				continue
			}
			if tr.Lang == lang {
				return tr.Value
			}
			if tr.Lang == "en" {
				name = tr.Value
			}
		}
		return name
	}
	return ""
}

func resolveOptionValueName(item *menuModels.MenuItem, valueID uuid.UUID, lang string) string {
	if item == nil {
		return ""
	}
	for _, group := range item.OptionGroups {
		for _, val := range group.Values {
			if val.ID != valueID {
				continue
			}
			name := ""
			for _, tr := range val.Translations {
				if tr.Field != "name" {
					continue
				}
				if tr.Lang == lang {
					return tr.Value
				}
				if tr.Lang == "en" {
					name = tr.Value
				}
			}
			return name
		}
	}
	return ""
}

func resolveMenuItemPrice(item *menuModels.MenuItem, valueID uuid.UUID) float64 {
	if item == nil {
		return 0
	}
	price := item.BasePrice
	for _, group := range item.OptionGroups {
		for _, val := range group.Values {
			if val.ID == valueID {
				price += val.PriceAdjustment
				return price
			}
		}
	}
	return price
}

func calculateDiscountedPrice(priceBefore float64, offer *models.Offer) float64 {
	if offer == nil {
		return priceBefore
	}
	priceAfter := priceBefore
	if priceBefore < 0 {
		priceBefore = 0
	}

	switch offer.DiscountType {
	case models.DiscountTypeValue:
		priceAfter = priceBefore - offer.Value
	case models.DiscountTypePercentage:
		priceAfter = priceBefore * (1 - (offer.Value / 100.0))
	case models.DiscountTypeFreeShipping:
		priceAfter = priceBefore
	default:
		priceAfter = priceBefore
	}

	if priceAfter < 0 {
		return 0
	}
	return priceAfter
}

func BuildBestDiscountPriceMap(offers []models.Offer, basePriceByMenuItem map[uuid.UUID]float64) map[uuid.UUID]MenuItemDiscountPrice {
	best := make(map[uuid.UUID]MenuItemDiscountPrice, len(basePriceByMenuItem))

	for menuItemID, basePrice := range basePriceByMenuItem {
		best[menuItemID] = MenuItemDiscountPrice{
			PriceBefore: basePrice,
			PriceAfter:  basePrice,
		}
	}

	for i := range offers {
		offer := &offers[i]
		for _, dp := range offer.DiscountProducts {
			basePrice, ok := basePriceByMenuItem[dp.MenuItemID]
			if !ok {
				continue
			}

			priceAfter := calculateDiscountedPrice(basePrice, offer)
			existing := best[dp.MenuItemID]
			if existing.OfferID == uuid.Nil || priceAfter < existing.PriceAfter {
				best[dp.MenuItemID] = MenuItemDiscountPrice{
					OfferID:     offer.ID,
					PriceBefore: basePrice,
					PriceAfter:  priceAfter,
				}
			}
		}
	}

	return best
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
