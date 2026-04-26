package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

type OffersHandler struct {
	svc service.OffersService
}

func NewOffersHandler(svc service.OffersService) *OffersHandler {
	return &OffersHandler{svc: svc}
}

// CreateOffer godoc
// @Summary Create offer
// @Description Create a new offer. Offer types: `coupon` (code-based discount), `bundle` (pre-packaged set of products). Discount types: `value` (fixed amount), `percentage` (percent off), `free_shipping` (free shipping). For `coupon` type, `coupon_code` is required and must be unique per store. For `bundle` type, `bundle_items` is required; each `product_id` must exist and be available in the store.
//
// Offer types:
// - `coupon`: a code-based discount identified by `coupon_code`.
// - `bundle`: a pre-packaged set of `bundle_items` (product IDs and quantities).
//
// Discount types:
// - `value`: fixed monetary discount (use `value` for amount).
// - `percentage`: percentage discount (use `value` for percent, e.g., 10 for 10%).
// - `free_shipping`: free shipping benefit (value ignored).
//
// Validation rules:
// - `store_id` is required and must reference an existing store.
// - `translations` must include both `en` and `ar` entries (name + description).
// - `start_at` must be in the future and `end_at` (if provided) must be after `start_at`.
// - For `coupon` type, `coupon_code` is required and must be unique per store.
// - For `bundle` type, `bundle_items` is required; each `product_id` must exist and be available in the store.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateOfferRequest true "Offer payload"
// @Success 201 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers [post]
func (h *OffersHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Extract actor ID from context. Auth middleware may set it as string or uuid.UUID.
	var actorIDStr string
	switch v := c.Locals("userID").(type) {
	case string:
		actorIDStr = v
	case interface{ String() string }:
		actorIDStr = v.String()
	default:
		actorIDStr = ""
	}

	offer, err := h.svc.Create(c.Context(), &req, actorIDStr)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create offer", err))
	}

	return responses.Created(c, "Offer created successfully", fiber.Map{"id": offer.ID.String()})
}

// UpdateOffer godoc
// @Summary Update offer
// @Description Update an existing offer. Admins can update any offer; store owners can update offers belonging to their store. Editable fields depend on offer status:
// @Description - Editable at any status: `name` (via `translations`), `end_at`, `max_of_usages`, `max_per_user`.
// @Description - Editable only when `status == draft`: `discount_type`, `value`, `start_at`, `coupon_code` (for coupon offers).
// @Description - Never editable: `store_id`, `type`.
// @Description Provide only fields you want to change; partial updates are supported.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Param request body dto.UpdateOfferRequest true "Update payload"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers/{offer_id} [patch]
func (h *OffersHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// parse offer id
	offerIDStr := c.Params("offer_id")
	offerID, err := uuid.Parse(offerIDStr)
	if err != nil {
		return apperrors.BadRequest("invalid offer id", err)
	}

	// Extract actor ID
	var actorIDStr string
	switch v := c.Locals("userID").(type) {
	case string:
		actorIDStr = v
	case interface{ String() string }:
		actorIDStr = v.String()
	default:
		actorIDStr = ""
	}

	offer, err := h.svc.Update(c.Context(), offerID, &req, actorIDStr)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update offer", err))
	}

	return responses.OK(c, "Offer updated successfully", fiber.Map{"id": offer.ID.String()})
}

// DeactivateOffer godoc
// @Summary Deactivate offer
// @Description Deactivate an existing offer. Admins can deactivate any offer; store owners can deactivate offers belonging to their store. This sets the offer status back to `draft`.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers/{offer_id}/deactivate [patch]
func (h *OffersHandler) Deactivate(c *fiber.Ctx) error {
	offerIDStr := c.Params("offer_id")
	offerID, err := uuid.Parse(offerIDStr)
	if err != nil {
		return apperrors.BadRequest("invalid offer id", err)
	}

	var actorIDStr string
	switch v := c.Locals("userID").(type) {
	case string:
		actorIDStr = v
	case interface{ String() string }:
		actorIDStr = v.String()
	default:
		actorIDStr = ""
	}

	var roleStr string
	switch v := c.Locals("role").(type) {
	case string:
		roleStr = v
	case interface{ String() string }:
		roleStr = v.String()
	default:
		roleStr = ""
	}

	if err := h.svc.Deactivate(c.Context(), offerID, actorIDStr, roleStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to deactivate offer", err))
	}

	return responses.OK(c, "Offer deactivated successfully", nil)
}

// ActivateOffer godoc
// @Summary Activate offer
// @Description Activate an existing offer. Admins can activate any offer; store owners can activate offers belonging to their store. Activation only allowed when current status is `draft`. When activated, `start_at` will be set to provided `start_at` or current time.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Param request body dto.ActivateOfferRequest false "Activate payload"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers/{offer_id}/activate [patch]
func (h *OffersHandler) Activate(c *fiber.Ctx) error {
	offerIDStr := c.Params("offer_id")
	offerID, err := uuid.Parse(offerIDStr)
	if err != nil {
		return apperrors.BadRequest("invalid offer id", err)
	}

	var req dto.ActivateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	var actorIDStr string
	switch v := c.Locals("userID").(type) {
	case string:
		actorIDStr = v
	case interface{ String() string }:
		actorIDStr = v.String()
	default:
		actorIDStr = ""
	}

	var roleStr string
	switch v := c.Locals("role").(type) {
	case string:
		roleStr = v
	case interface{ String() string }:
		roleStr = v.String()
	default:
		roleStr = ""
	}

	if err := h.svc.Activate(c.Context(), offerID, actorIDStr, roleStr, req.StartAt); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to activate offer", err))
	}

	return responses.OK(c, "Offer activated successfully", nil)
}
