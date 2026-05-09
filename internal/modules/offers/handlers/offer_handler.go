package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

type OfferHandler struct {
	svc     service.OfferService
	storage storage.StorageBackend
}

func NewOfferHandler(svc service.OfferService, storageBackend storage.StorageBackend) *OfferHandler {
	return &OfferHandler{svc: svc, storage: storageBackend}
}

const maxOfferImageSize = 5 * 1024 * 1024

// CreateCouponOffer godoc
// @Summary Create coupon offer
// @Description Create a coupon offer. Allowed roles: admin and store_owner.
// @ID create-offer-coupon
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.CreateOfferRequest true "Create coupon offer"
// @Success 201 {object} responses.Response "Offer created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin or store owner role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/coupons [post]
func (h *OfferHandler) CreateCouponOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.CreateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	if req.Type != "coupon" {
		return responses.I18nError(c, apperrors.BadRequest("Offer type must be coupon", nil), lang)
	}

	if req.Coupon == nil {
		return responses.I18nError(c, apperrors.BadRequest("Coupon payload is required for coupon offers", nil), lang)
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	_, err = h.svc.CreateOffer(c.Context(), &req, userID.String(), string(userRole))
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.Created(c, "Offer created successfully", nil)
}

// EvaluateCoupon godoc
// @Summary Evaluate coupon offer
// @Description Evaluate a coupon for the authenticated customer using their cart and store delivery fee. This is read-only and does not record usage.
// @ID evaluate-coupon-offer
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.EvaluateCouponRequest true "Evaluate coupon request"
// @Success 200 {object} responses.Response{data=dto.EvaluateCouponResponse} "Coupon evaluated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Coupon, cart, or store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/coupons/evaluate [post]
func (h *OfferHandler) EvaluateCoupon(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.EvaluateCouponRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid store ID", err), lang)
	}

	_, newSubtotal, deliveryFee, appliedAmount, err := h.svc.EvaluateCoupon(c.Context(), userID, storeID, req.CouponCode, lang)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Coupon evaluated successfully", dto.EvaluateCouponResponse{
		NewSubtotal:   newSubtotal,
		DeliveryFee:   deliveryFee,
		AppliedAmount: appliedAmount,
		FinalTotal:    newSubtotal + deliveryFee,
	})
}

// ListOffers godoc
// @Summary List offers
// @Description List offers available to the authenticated user. Admins may filter by store_id; store owners only see offers for their own store.
// @ID list-offers
// @Tags offers
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id query string false "Filter by store ID (admin only)" example("550e8400-e29b-41d4-a716-446655440000")
// @Param type query string false "Filter by offer type" Enums(coupon,bundle,discount)
// @Param discount_type query string false "Filter by discount type" Enums(value,percentage,free_shipping)
// @Param status query string false "Filter by offer status" Enums(active,inactive,expired)
// @Param page query int false "Page number (default: 1)" default(1)
// @Param limit query int false "Items per page (default: 20, max: 100)" default(20)
// @Success 200 {object} responses.Response{data=[]dto.OfferResponse,meta=responses.Meta} "Offers fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin or store owner role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers [get]
func (h *OfferHandler) ListOffers(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	req := dto.OfferListQueryRequest{
		StoreID:      optionalString(c.Query("store_id")),
		Type:         optionalString(c.Query("type")),
		DiscountType: optionalString(c.Query("discount_type")),
		Status:       optionalString(c.Query("status")),
		Page:         page,
		Limit:        limit,
		SortBy:       c.Query("sort_by"),
		SortDir:      c.Query("sort_dir"),
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	offers, total, err := h.svc.ListOffers(c.Context(), req, userID.String(), string(userRole), lang)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, "Offers fetched successfully", offers, meta)
}

// GetOfferByID godoc
// @Summary Get offer by ID
// @Description Fetch a single offer by UUID (admin and store owner only).
// @ID get-offer-by-id
// @Tags offers
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param offer_id path string true "Offer UUID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {object} responses.Response{data=dto.OfferResponse} "Offer fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Offer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/{offer_id} [get]
func (h *OfferHandler) GetOfferByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	offerID, err := uuid.Parse(c.Params("offer_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid offer ID", err), lang)
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}
	userRole := contextutil.GetUserRole(c)

	offer, err := h.svc.GetOfferByID(c.Context(), offerID, userID.String(), string(userRole), lang)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Offer fetched successfully", offer)
}

// UpdateOfferStatus godoc
// @Summary Update offer status
// @Description Change offer status between active and inactive. Admins can update any offer; store owners can update only offers for their own store.
// @ID update-offer-status
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param offer_id path string true "Offer UUID" example("550e8400-e29b-41d4-a716-446655440000")
// @Param request body dto.UpdateOfferStatusRequest true "Update offer status request"
// @Success 200 {object} responses.Response "Offer status updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Offer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/{offer_id}/status [patch]
func (h *OfferHandler) UpdateOfferStatus(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	offerIDParam := c.Params("offer_id")
	offerID, err := uuid.Parse(offerIDParam)
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid offer ID", err), lang)
	}

	var req dto.UpdateOfferStatusRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}
	userRole := contextutil.GetUserRole(c)

	if err := h.svc.ChangeOfferStatus(c.Context(), offerID, userID.String(), string(userRole), req.Status); err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Offer status updated successfully", nil)
}

// UpdateOffer godoc
// @Summary Update offer
// @Description Update offer translations, dates, or image. Allowed roles: admin and store_owner.
// @ID update-offer
// @Tags offers
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param offer_id path string true "Offer UUID" example("550e8400-e29b-41d4-a716-446655440000")
// @Param start_at formData string false "Start time (RFC3339)" example(2026-05-01T00:00:00Z)
// @Param end_at formData string false "End time (RFC3339)" example(2026-05-31T23:59:59Z)
// @Param name_en formData string false "Name (English)" example(Spring Discount)
// @Param name_ar formData string false "Name (Arabic)" example(خصم الربيع)
// @Param description_en formData string false "Description (English)" example(Discount on selected items)
// @Param description_ar formData string false "Description (Arabic)" example(خصم على عناصر محددة)
// @Param image formData file false "Offer image (JPEG/PNG/WebP, max 5 MB)"
// @Success 200 {object} responses.Response{data=dto.OfferResponse} "Offer updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Offer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/{offer_id} [patch]
func (h *OfferHandler) UpdateOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	offerID, err := uuid.Parse(c.Params("offer_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid offer ID", err), lang)
	}

	req, parseErr := parseUpdateOfferForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	var uploadedImageKey string
	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, imageKey, uploadErr := h.uploadOfferImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
		uploadedImageKey = imageKey
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	updated, err := h.svc.UpdateOffer(c.Context(), offerID, req, userID.String(), string(userRole))
	if err != nil {
		if uploadedImageKey != "" {
			_ = h.storage.DeleteFile(c.Context(), uploadedImageKey)
		}
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Offer updated successfully", service.ToOfferResponse(updated, lang))
}

// DeleteOffer godoc
// @Summary Delete offer
// @Description Delete an offer. Admins can delete any offer; store owners can delete only offers for their own store.
// @ID delete-offer
// @Tags offers
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param offer_id path string true "Offer UUID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {object} responses.Response "Offer deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Offer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/{offer_id} [delete]
func (h *OfferHandler) DeleteOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	offerIDParam := c.Params("offer_id")
	offerID, err := uuid.Parse(offerIDParam)
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid offer ID", err), lang)
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}
	userRole := contextutil.GetUserRole(c)

	if err := h.svc.DeleteOffer(c.Context(), offerID, userID.String(), string(userRole)); err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Offer deleted successfully", nil)
}

// CreateBundleOffer godoc
// @Summary Create bundle offer
// @Description Create a bundle offer with predefined items and fixed price. Allowed roles: admin and store_owner.
// @ID create-offer-bundle
// @Tags offers
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id formData string true "Store UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param type formData string false "Offer type (defaults to bundle)" Enums(bundle) default(bundle)
// @Param discount_type formData string false "Discount type (fixed price for bundle)" Enums(value) default(value)
// @Param value formData number true "Bundle price" example(29.99)
// @Param start_at formData string true "Start time (RFC3339)" example(2026-05-01T00:00:00Z)
// @Param end_at formData string false "End time (RFC3339)" example(2026-05-31T23:59:59Z)
// @Param max_of_users formData int false "Max usage" example(100)
// @Param name_en formData string true "Name (English)" example(Burger Combo)
// @Param name_ar formData string true "Name (Arabic)" example(وجبة برجر)
// @Param description_en formData string true "Description (English)" example(Burger, fries, and drink)
// @Param description_ar formData string true "Description (Arabic)" example(برجر، بطاطس، ومشروب)
// @Param bundle_items formData string true "JSON array of bundle items" example([{"menu_item_id":"550e8400-e29b-41d4-a716-446655440001","variant_id":"550e8400-e29b-41d4-a716-446655440010","value_id":"550e8400-e29b-41d4-a716-446655440020","item_name":"Burger - Regular","quantity":1}])
// @Param image formData file false "Bundle offer image (JPEG/PNG/WebP, max 5 MB)"
// @Success 201 {object} responses.Response{data=dto.OfferResponse} "Bundle offer created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin or store owner role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/bundles [post]
func (h *OfferHandler) CreateBundleOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	req, parseErr := parseBundleOfferForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}
	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	if req.Type != "bundle" {
		return responses.I18nError(c, apperrors.BadRequest("Offer type must be bundle", nil), lang)
	}

	if req.Bundle == nil {
		return responses.I18nError(c, apperrors.BadRequest("Bundle payload is required for bundle offers", nil), lang)
	}

	var uploadedImageKey string
	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, imageKey, uploadErr := h.uploadOfferImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
		uploadedImageKey = imageKey
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	offer, err := h.svc.CreateOffer(c.Context(), req, userID.String(), string(userRole))
	if err != nil {
		if uploadedImageKey != "" {
			_ = h.storage.DeleteFile(c.Context(), uploadedImageKey)
		}
		return respondHandlerError(c, err, lang)
	}

	return responses.Created(c, "Bundle offer created successfully", service.ToOfferResponse(offer, lang))
}

// CreateDiscountOffer godoc
// @Summary Create discount offer
// @Description Create a discount offer with predefined items and discount type. Allowed roles: admin and store_owner.
// @ID create-offer-discount
// @Tags offers
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id formData string true "Store UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param type formData string false "Offer type (defaults to discount)" Enums(discount) default(discount)
// @Param discount_type formData string true "Discount type" Enums(value,percentage,free_shipping) default(value)
// @Param value formData number true "Discount value" example(10)
// @Param start_at formData string true "Start time (RFC3339)" example(2026-05-01T00:00:00Z)
// @Param end_at formData string false "End time (RFC3339)" example(2026-05-31T23:59:59Z)
// @Param max_of_users formData int false "Max usage" example(100)
// @Param name_en formData string true "Name (English)" example(Spring Discount)
// @Param name_ar formData string true "Name (Arabic)" example(خصم الربيع)
// @Param description_en formData string true "Description (English)" example(Discount on selected items)
// @Param description_ar formData string true "Description (Arabic)" example(خصم على عناصر محددة)
// @Param discount_items formData string true "JSON array of items" example([{"menu_item_id":"550e8400-e29b-41d4-a716-446655440001","variant_id":"550e8400-e29b-41d4-a716-446655440010","value_id":"550e8400-e29b-41d4-a716-446655440020","item_name":"Burger - Regular","quantity":1}])
// @Param image formData file false "Discount offer image (JPEG/PNG/WebP, max 5 MB)"
// @Success 201 {object} responses.Response{data=dto.OfferResponse} "Discount offer created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin or store owner role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/discounts [post]
func (h *OfferHandler) CreateDiscountOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	req, parseErr := parseDiscountOfferForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}
	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	if req.Type != "discount" {
		return responses.I18nError(c, apperrors.BadRequest("Offer type must be discount", nil), lang)
	}

	if req.DiscountItems == nil {
		return responses.I18nError(c, apperrors.BadRequest("discount_items is required for discount offers", nil), lang)
	}

	var uploadedImageKey string
	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, imageKey, uploadErr := h.uploadOfferImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
		uploadedImageKey = imageKey
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	offer, err := h.svc.CreateOffer(c.Context(), req, userID.String(), string(userRole))
	if err != nil {
		if uploadedImageKey != "" {
			_ = h.storage.DeleteFile(c.Context(), uploadedImageKey)
		}
		return respondHandlerError(c, err, lang)
	}

	return responses.Created(c, "Discount offer created successfully", service.ToOfferResponse(offer, lang))
}

func parseBundleOfferForm(c *fiber.Ctx) (*dto.CreateOfferRequest, *apperrors.AppError) {
	storeID := strings.TrimSpace(c.FormValue("store_id"))
	if storeID == "" {
		return nil, apperrors.BadRequest("store_id is required", nil)
	}

	valueStr := strings.TrimSpace(c.FormValue("value"))
	if valueStr == "" {
		return nil, apperrors.BadRequest("value is required", nil)
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid value", err)
	}

	startAt := strings.TrimSpace(c.FormValue("start_at"))
	if startAt == "" {
		return nil, apperrors.BadRequest("start_at is required", nil)
	}

	nameEn := strings.TrimSpace(c.FormValue("name_en"))
	nameAr := strings.TrimSpace(c.FormValue("name_ar"))
	descriptionEn := strings.TrimSpace(c.FormValue("description_en"))
	descriptionAr := strings.TrimSpace(c.FormValue("description_ar"))

	itemsRaw := strings.TrimSpace(c.FormValue("bundle_items"))
	if itemsRaw == "" {
		return nil, apperrors.BadRequest("bundle_items is required", nil)
	}
	var items []dto.CreateBundleItemRequest
	if err := json.Unmarshal([]byte(itemsRaw), &items); err != nil {
		return nil, apperrors.BadRequest("Invalid bundle_items JSON", err)
	}

	req := &dto.CreateOfferRequest{
		StoreID:      storeID,
		Type:         strings.TrimSpace(c.FormValue("type")),
		DiscountType: strings.TrimSpace(c.FormValue("discount_type")),
		Value:        value,
		StartAt:      startAt,
		Name: dto.LocalizedText{
			En: nameEn,
			Ar: nameAr,
		},
		Description: dto.LocalizedText{
			En: descriptionEn,
			Ar: descriptionAr,
		},
		Bundle: &dto.CreateOfferBundleRequest{Items: items},
	}

	if req.Type == "" {
		req.Type = "bundle"
	}

	if endAt := strings.TrimSpace(c.FormValue("end_at")); endAt != "" {
		req.EndAt = &endAt
	}

	if maxUsers := strings.TrimSpace(c.FormValue("max_of_users")); maxUsers != "" {
		value, err := strconv.Atoi(maxUsers)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid max_of_users", err)
		}
		req.MaxOfUsers = &value
	}

	return req, nil
}

func parseDiscountOfferForm(c *fiber.Ctx) (*dto.CreateOfferRequest, *apperrors.AppError) {
	storeID := strings.TrimSpace(c.FormValue("store_id"))
	if storeID == "" {
		return nil, apperrors.BadRequest("store_id is required", nil)
	}

	valueStr := strings.TrimSpace(c.FormValue("value"))
	if valueStr == "" {
		return nil, apperrors.BadRequest("value is required", nil)
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid value", err)
	}

	startAt := strings.TrimSpace(c.FormValue("start_at"))
	if startAt == "" {
		return nil, apperrors.BadRequest("start_at is required", nil)
	}

	discountType := strings.TrimSpace(c.FormValue("discount_type"))
	if discountType == "" {
		return nil, apperrors.BadRequest("discount_type is required", nil)
	}

	nameEn := strings.TrimSpace(c.FormValue("name_en"))
	nameAr := strings.TrimSpace(c.FormValue("name_ar"))
	descriptionEn := strings.TrimSpace(c.FormValue("description_en"))
	descriptionAr := strings.TrimSpace(c.FormValue("description_ar"))

	itemsRaw := strings.TrimSpace(c.FormValue("discount_items"))
	if itemsRaw == "" {
		return nil, apperrors.BadRequest("discount_items is required", nil)
	}
	var items []dto.CreateDiscountItemRequest
	if err := json.Unmarshal([]byte(itemsRaw), &items); err != nil {
		return nil, apperrors.BadRequest("Invalid discount_items JSON", err)
	}

	req := &dto.CreateOfferRequest{
		StoreID:      storeID,
		Type:         strings.TrimSpace(c.FormValue("type")),
		DiscountType: discountType,
		Value:        value,
		StartAt:      startAt,
		Name: dto.LocalizedText{
			En: nameEn,
			Ar: nameAr,
		},
		Description: dto.LocalizedText{
			En: descriptionEn,
			Ar: descriptionAr,
		},
		DiscountItems: &dto.CreateOfferDiscountRequest{Items: items},
	}

	if req.Type == "" {
		req.Type = "discount"
	}

	if endAt := strings.TrimSpace(c.FormValue("end_at")); endAt != "" {
		req.EndAt = &endAt
	}

	if maxUsers := strings.TrimSpace(c.FormValue("max_of_users")); maxUsers != "" {
		value, err := strconv.Atoi(maxUsers)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid max_of_users", err)
		}
		req.MaxOfUsers = &value
	}

	return req, nil
}

func parseUpdateOfferForm(c *fiber.Ctx) (*dto.UpdateOfferRequest, *apperrors.AppError) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, apperrors.BadRequest("Invalid form data", err)
	}

	getValue := func(key string) (string, bool) {
		values, ok := form.Value[key]
		if !ok || len(values) == 0 {
			return "", false
		}
		return strings.TrimSpace(values[0]), true
	}

	req := &dto.UpdateOfferRequest{}

	if startAt, ok := getValue("start_at"); ok {
		if startAt == "" {
			return nil, apperrors.BadRequest("start_at cannot be empty", nil)
		}
		req.StartAt = &startAt
	}

	if endAt, ok := getValue("end_at"); ok {
		req.EndAtProvided = true
		if endAt != "" {
			req.EndAt = &endAt
		}
	}

	nameEn, hasNameEn := getValue("name_en")
	nameAr, hasNameAr := getValue("name_ar")
	if hasNameEn || hasNameAr {
		if nameEn == "" || nameAr == "" {
			return nil, apperrors.BadRequest("name_en and name_ar are required together", nil)
		}
		req.Name = &dto.LocalizedText{En: nameEn, Ar: nameAr}
	}

	descEn, hasDescEn := getValue("description_en")
	descAr, hasDescAr := getValue("description_ar")
	if hasDescEn || hasDescAr {
		if descEn == "" || descAr == "" {
			return nil, apperrors.BadRequest("description_en and description_ar are required together", nil)
		}
		req.Description = &dto.LocalizedText{En: descEn, Ar: descAr}
	}

	return req, nil
}

func (h *OfferHandler) uploadOfferImage(ctx context.Context, fileHeader *multipart.FileHeader) (string, string, *apperrors.AppError) {
	if fileHeader.Size > maxOfferImageSize {
		return "", "", apperrors.NewAppError("offer.image_too_large", "Image file too large (max 5 MB)", http.StatusBadRequest, nil)
	}

	contentType := strings.TrimSpace(fileHeader.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return "", "", apperrors.NewAppError("offer.unsupported_image_format", "Unsupported image format. Use JPEG, PNG, or WebP", http.StatusBadRequest, nil)
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch {
	case contentType == "image/jpeg" && (ext == "" || ext == ".jpeg"):
		ext = ".jpg"
	case contentType == "image/png" && ext == "":
		ext = ".png"
	case contentType == "image/webp" && ext == "":
		ext = ".webp"
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", "", apperrors.NewAppError("offer.open_image_failed", "Failed to open image file", http.StatusInternalServerError, err)
	}
	defer file.Close()

	key := fmt.Sprintf("offers/bundles/%s%s", uuid.New().String(), ext)
	url, err := h.storage.UploadFile(ctx, key, file, contentType)
	if err != nil {
		return "", "", apperrors.NewAppError("offer.upload_failed", "Failed to upload bundle image", http.StatusInternalServerError, err)
	}

	return url, key, nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func respondHandlerError(c *fiber.Ctx, err error, lang string) error {
	if appErr, ok := err.(*apperrors.AppError); ok {
		return responses.I18nError(c, appErr, lang)
	}

	return responses.Error(c, apperrors.InternalServerError("Unexpected server error", err))
}
