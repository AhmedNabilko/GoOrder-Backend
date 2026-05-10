package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

type PublicOfferHandler struct {
	svc service.OfferService
}

func NewPublicOfferHandler(svc service.OfferService) *PublicOfferHandler {
	return &PublicOfferHandler{svc: svc}
}

// ListActiveOffers godoc
// @Summary List active offers
// @Description Returns a paginated list of active offers with optional sorting. Supports filtering by store_id, type, and discount_type.
// @ID list-active-offers
// @Tags offers
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id query string false "Filter by store ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Param type query string false "Filter by offer type" Enums(coupon,bundle,discount)
// @Param discount_type query string false "Filter by discount type" Enums(value,percentage,free_shipping)
// @Param page query int false "Page number (default: 1)" default(1)
// @Param page_size query int false "Items per page (default: 20, max: 100)" default(20)
// @Param sort_by query string false "Sort field: created_at, expires_at" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} responses.Response{data=[]dto.PublicOfferResponse,meta=responses.Meta} "Offers fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/public/offers [get]
func (h *PublicOfferHandler) ListActiveOffers(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var storeID *uuid.UUID
	if storeIDStr := c.Query("store_id"); storeIDStr != "" {
		storeUUID, err := uuid.Parse(storeIDStr)
		if err != nil {
			return responses.I18nError(c, apperrors.BadRequest("Invalid store_id filter", err), lang)
		}
		storeID = &storeUUID
	}

	var offerType *string
	if typ := c.Query("type"); typ != "" {
		offerType = &typ
	}

	var discountType *string
	if dt := c.Query("discount_type"); dt != "" {
		discountType = &dt
	}

	req := dto.PublicOfferListRequest{
		StoreID:      storeID,
		Type:         offerType,
		DiscountType: discountType,
		Page:         page,
		PageSize:     pageSize,
		SortBy:       c.Query("sort_by"),
		SortDir:      c.Query("sort_dir"),
	}

	offers, total, err := h.svc.ListActivePublicOffers(c.Context(), req, lang)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	meta := responses.NewMeta(page, pageSize, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, "Offers fetched successfully", offers, meta)
}

// GetActiveOfferByID godoc
// @Summary Get active offer by ID
// @Description Fetch a single active offer by its UUID.
// @ID get-active-offer-by-id
// @Tags offers
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Offer UUID"
// @Success 200 {object} responses.Response{data=dto.PublicOfferResponse} "Offer fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request"
// @Failure 404 {object} responses.ErrorResponse "Offer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/public/offers/{id} [get]
func (h *PublicOfferHandler) GetActiveOfferByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid offer ID", err), lang)
	}

	offer, err := h.svc.GetActivePublicOfferByID(c.Context(), id, lang)
	if err != nil {
		return respondHandlerError(c, err, lang)
	}

	return responses.OK(c, "Offer fetched successfully", offer)
}
