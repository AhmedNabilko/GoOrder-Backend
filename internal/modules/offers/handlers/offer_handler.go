package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

type OfferHandler struct {
	svc service.OfferService
}

func NewOfferHandler(svc service.OfferService) *OfferHandler {
	return &OfferHandler{svc: svc}
}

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

// UpdateOfferStatus godoc
// @Summary Update offer status
// @Description Change offer status from active to inactive. Admins can update any offer; store owners can update only offers for their own store.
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
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.CreateOfferRequest true "Create bundle offer" example({"store_id":"550e8400-e29b-41d4-a716-446655440000","type":"bundle","discount_type":"value","value":29.99,"start_at":"2026-05-01T00:00:00Z","name":{"en":"Burger Combo","ar":"وجبة برجر"},"description":{"en":"Burger, fries, and drink","ar":"برجر، بطاطس، ومشروب"},"bundle":{"items":[{"menu_item_id":"550e8400-e29b-41d4-a716-446655440001","variant_id":"550e8400-e29b-41d4-a716-446655440010","value_id":"550e8400-e29b-41d4-a716-446655440020","item_name":"Burger - Regular","quantity":1},{"menu_item_id":"550e8400-e29b-41d4-a716-446655440002","variant_id":"550e8400-e29b-41d4-a716-446655440011","value_id":"550e8400-e29b-41d4-a716-446655440021","item_name":"Fries - Large","quantity":1},{"menu_item_id":"550e8400-e29b-41d4-a716-446655440003","variant_id":"550e8400-e29b-41d4-a716-446655440012","value_id":"550e8400-e29b-41d4-a716-446655440022","item_name":"Drink - Cola","quantity":1}]}})
// @Success 201 {object} responses.Response{data=dto.OfferResponse} "Bundle offer created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin or store owner role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/offers/bundles [post]
func (h *OfferHandler) CreateBundleOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.CreateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	if req.Type != "bundle" {
		return responses.I18nError(c, apperrors.BadRequest("Offer type must be bundle", nil), lang)
	}

	if req.Bundle == nil {
		return responses.I18nError(c, apperrors.BadRequest("Bundle payload is required for bundle offers", nil), lang)
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	userRole := contextutil.GetUserRole(c)
	offer, err := h.svc.CreateOffer(c.Context(), &req, userID.String(), string(userRole))
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.Created(c, "Bundle offer created successfully", service.ToOfferResponse(offer, lang))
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
