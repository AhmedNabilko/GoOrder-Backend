package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

type OffersHandler struct {
	svc service.OffersService
}

func NewOffersHandler(svc service.OffersService) *OffersHandler {
	return &OffersHandler{svc: svc}
}

// CreateOffer godoc
// @Summary Create offer
// @Description Create a new offer.
// @Description Offer types: `coupon` (code-based discount), `bundle` (pre-packaged set of products), `discount` (product-specific discount).
// @Description Discount types: `value` (fixed amount), `percentage` (percent off), `free_shipping` (free shipping).
// @Description For `coupon` type, `coupon_code` is required and must be unique per store.
// @Description For `bundle` type, `bundle_items` is required; each `product_id` must exist and be available in the store.
// @Description For `discount` type, `discount_items` is required; products must exist, be available, and not be in another active discount offer.
//
// Offer types:
// - `coupon`: a code-based discount identified by `coupon_code`.
// - `bundle`: a pre-packaged set of `bundle_items` (product IDs and quantities).
// - `discount`: a discount applied to specific products identified by `discount_items`.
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
// - For `discount` type, `discount_items` is required; each `product_id` must exist and be available in the store.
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
// @Router /api/v1/admin/offers [post]
func (h *OffersHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}
	actorIDStr, roleStr := parseActorAndRole(c)

	offer, err := h.svc.Create(c.Context(), &req, actorIDStr, roleStr)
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
// @Router /api/v1/admin/offers/{offer_id} [patch]
func (h *OffersHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// parse offer id
	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}

	// Extract actor ID and role
	actorIDStr, roleStr := parseActorAndRole(c)

	offer, err := h.svc.Update(c.Context(), offerID, &req, actorIDStr, roleStr)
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
// @Router /api/v1/admin/offers/{offer_id}/deactivate [patch]
func (h *OffersHandler) Deactivate(c *fiber.Ctx) error {
	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}

	actorIDStr, roleStr := parseActorAndRole(c)

	if err := h.svc.Deactivate(c.Context(), offerID, actorIDStr, roleStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to deactivate offer", err))
	}

	return responses.OK(c, "Offer deactivated successfully", nil)
}

// DeleteOffer godoc
// @Summary Delete offer
// @Description Delete an existing offer. Only admins and store owners (for their store) can delete. Only offers with status `draft` can be deleted.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 404 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers/{offer_id} [delete]
func (h *OffersHandler) Delete(c *fiber.Ctx) error {
	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}

	actorIDStr, roleStr := parseActorAndRole(c)

	if err := h.svc.Delete(c.Context(), offerID, actorIDStr, roleStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to delete offer", err))
	}

	return responses.OK(c, "Offer deleted successfully", nil)
}

// ActivateOffer godoc
// @Summary Activate offer
// @Description Activate an existing offer. Admins can activate any offer; store owners can activate offers belonging to their store. Activation only allowed when current status is `draft`.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// (no request body required; `start_at` is set by server)
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers/{offer_id}/activate [patch]
func (h *OffersHandler) Activate(c *fiber.Ctx) error {
	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}

	actorIDStr, roleStr := parseActorAndRole(c)

	if err := h.svc.Activate(c.Context(), offerID, actorIDStr, roleStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to activate offer", err))
	}

	return responses.OK(c, "Offer activated successfully", nil)
}

// ListOffers godoc
// @Summary List offers
// @Description Returns a paginated list of offers. Public users see only running bundle offers. Admins and store owners can filter and search.
// @Tags offers
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred response language (en or ar). Default: en" default(en)
// @Param search query string false "Search by offer name (admin/store_owner)"
// @Param store_id query string false "Filter by store id"
// @Param type query string false "Offer type"
// @Param status query string false "Offer status"
// @Param discount_type query string false "Discount type"
// @Param start_at_from query string false "Start at from (RFC3339)"
// @Param start_at_to query string false "Start at to (RFC3339)"
// @Param end_at_from query string false "End at from (RFC3339)"
// @Param end_at_to query string false "End at to (RFC3339)"
// @Param page_size query int false "limit"
// @Param page query int false "offset"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers [get]
func (h *OffersHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.ListOffersRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	// if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
	// 	return err
	// }

	actorIDStr, roleStr := parseActorAndRole(c)

	items, total, err := h.svc.List(c.Context(), &req, actorIDStr, roleStr, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list offers", err))
	}

	// simple meta: offset/limit/total
	meta := responses.NewMeta(0, req.Limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "offers.fetched"), items, meta)
}

// ListBundles godoc
// @Summary List public bundle offers
// @Description Returns a paginated list of running bundle offers. No authentication required. Customers can filter by `store_id` and pagination params.
// @Tags offers
// @Produce json
// @Param Accept-Language header string false "Preferred response language (en or ar). Default: en" default(en)
// @Param store_id query string false "Filter by store id"
// @Param page_size query int false "limit"
// @Param page query int false "offset"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers/active [get]
func (h *OffersHandler) ListBundles(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.ListOffersRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	// Force type to bundle for public endpoint
	t := offermodels.OfferTypeBundle
	req.Type = &t

	// No required auth: parseActorAndRole may return empty strings if unauthenticated
	actorIDStr, roleStr := parseActorAndRole(c)

	items, total, err := h.svc.List(c.Context(), &req, actorIDStr, roleStr, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list offers", err))
	}

	meta := responses.NewMeta(0, req.Limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "offers.fetched"), items, meta)
}

// GetOffer godoc
// @Summary Get offer by ID (public)
// @Description Returns offer details. Access rules: customers (including unauthenticated customers) only see active bundle offers; store owners only their store offers; admin can access any offer.
// @Tags offers
// @Produce json
// @Param Accept-Language header string false "Preferred response language (en or ar). Default: en" default(en)
// @Param offer_id path string true "Offer UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 404 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers/{offer_id} [get]
func (h *OffersHandler) Get(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return responses.Error(c, apperrors.InternalServerError("Invalid offer id", err))
	}

	actorIDStr, roleStr := parseActorAndRole(c)

	resp, err := h.svc.Get(c.Context(), offerID, actorIDStr, roleStr, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get offer", err))
	}

	return responses.OK(c, i18n.T(lang, "offers.fetched"), resp)
}

// GetOffer godoc
// @Summary Get offer by ID
// @Description Returns offer details. Access rules: store owners only their store offers; admin can access any offer.
// @Tags offers
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred response language (en or ar). Default: en" default(en)
// @Param offer_id path string true "Offer UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 404 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers/{offer_id} [get]
func (h *OffersHandler) GetById(c *fiber.Ctx) error {
	return h.Get(c)
}

// AddBundleProducts godoc
// @Summary Add products to bundle
// @Description Adds or updates products in a bundle. Only admin or store_owner (owner of store) allowed. Request body: { items: [{ product_id, quantity }] }
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Param request body dto.AddBundleProductsRequest true "Bundle items"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers/{offer_id}/bundle/products [post]
func (h *OffersHandler) AddBundleProducts(c *fiber.Ctx) error {
	var req struct {
		Items []dto.BundleProductDTO `json:"items" validate:"required,dive"`
	}
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}
	actorIDStr, roleStr := parseActorAndRole(c)

	updated, err := h.svc.AddBundleProducts(c.Context(), offerID, req.Items, actorIDStr, roleStr)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add bundle products", err))
	}

	return responses.OK(c, "Bundle products updated", updated)
}

// RemoveBundleProduct godoc
// @Summary Remove product from bundle
// @Description Removes a product from a bundle. Only admin or store_owner (owner of store) allowed.
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param offer_id path string true "Offer UUID"
// @Param pid path string true "Product UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/admin/offers/{offer_id}/bundle/products/{pid} [delete]
func (h *OffersHandler) RemoveBundleProduct(c *fiber.Ctx) error {
	offerID, err := parseUUIDParam(c, "offer_id")
	if err != nil {
		return err
	}
	pid, err := parseUUIDParam(c, "pid")
	if err != nil {
		return err
	}
	actorIDStr, roleStr := parseActorAndRole(c)

	if err := h.svc.RemoveBundleProduct(c.Context(), offerID, pid, actorIDStr, roleStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove bundle product", err))
	}

	return responses.OK(c, "Bundle product removed", nil)
}
