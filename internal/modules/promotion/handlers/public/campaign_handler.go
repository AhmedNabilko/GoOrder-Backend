package public

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service/public"
)

type PublicCampaignHandler struct {
	svc public.PublicCampaignService
}

func NewPublicCampaignHandler(svc public.PublicCampaignService) *PublicCampaignHandler {
	return &PublicCampaignHandler{svc: svc}
}

// ListStoreCampaigns godoc
// @Summary      List active store campaigns
// @Description  Returns store info and a list of active promotional campaigns for a specific store.
// @ID           list-public-store-campaigns
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        store_id path string true "Store UUID"
// @Param        lang query string false "Response language (en or ar)"
// @Success      200 {object} responses.Response{data=dto.StoreCampaignsResponse} "Campaigns fetched successfully"
// @Failure      400 {object} responses.Response "Bad request"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/public/stores/{store_id}/campaigns [get]
func (h *PublicCampaignHandler) ListStoreCampaigns(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid store_id", nil))
	}

	resp, err := h.svc.ListStoreCampaigns(c.Context(), storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaigns", err))
	}

	return responses.OK(c, "Campaigns fetched successfully", resp)
}

// GetCampaignByID godoc
// @Summary      Get campaign details
// @Description  Retrieves details of a specific active campaign by its ID.
// @ID           get-public-campaign-by-id
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        id path string true "Campaign UUID"
// @Param        lang query string false "Response language (en or ar)"
// @Success      200 {object} responses.Response{data=dto.PublicCampaignResponse} "Campaign details fetched successfully"
// @Failure      404 {object} responses.Response "Not found or inactive"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/public/campaigns/{id} [get]
func (h *PublicCampaignHandler) GetCampaignByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	resp, err := h.svc.GetCampaignByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign details fetched successfully", resp)
}

// ValidateCode godoc
// @Summary      Validate promo code
// @Description  Checks if a promo code is valid and returns its discount details.
// @ID           validate-public-promo-code
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        store_id query string true "Store UUID"
// @Param        request body dto.ValidateCodeRequest true "Code to validate"
// @Success      200 {object} responses.Response{data=dto.OfferDetails} "Code is valid"
// @Failure      400 {object} responses.Response "Invalid or expired code"
// @Failure      404 {object} responses.Response "Code not found"
// @Router       /api/v1/public/campaigns/validate-code [post]
func (h *PublicCampaignHandler) ValidateCode(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Query("store_id")
	if storeIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("store_id query parameter is required", nil))
	}
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid store_id", nil))
	}

	var req dto.ValidateCodeRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	resp, err := h.svc.ValidatePromoCode(c.Context(), storeID, req.Code, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to validate code", err))
	}

	return responses.OK(c, "Code is valid", resp)
}

// GetItemCampaigns godoc
// @Summary      Get campaigns for an item
// @Description  Returns all active campaigns associated with a specific menu item.
// @ID           get-public-item-campaigns
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        item_id path string true "Item UUID"
// @Param        lang query string false "Response language (en or ar)"
// @Success      200 {object} responses.Response{data=[]dto.PublicCampaignResponse} "Campaigns fetched successfully"
// @Router       /api/v1/public/items/{item_id}/campaigns [get]
func (h *PublicCampaignHandler) GetItemCampaigns(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	itemIDStr := c.Params("item_id")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid item_id", nil))
	}

	resp, err := h.svc.GetItemCampaigns(c.Context(), itemID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to fetch item campaigns", err))
	}

	return responses.OK(c, "Campaigns fetched successfully", resp)
}

// VerifyItemOffer godoc
// @Summary      Verify offer for specific item
// @Description  Checks if a campaign/code applies to a specific item and returns the discount rules.
// @ID           verify-public-item-offer
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        item_id path string true "Item UUID"
// @Param        campaign_id query string false "Filter by campaign UUID"
// @Param        code query string false "Filter by promo code string"
// @Success      200 {object} responses.Response{data=dto.OfferDetails} "Offer verified"
// @Failure      400 {object} responses.Response "Bad request"
// @Failure      404 {object} responses.Response "Offer not found or not applicable"
// @Router       /api/v1/public/items/{item_id}/offer [get]
func (h *PublicCampaignHandler) VerifyItemOffer(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	itemIDStr := c.Params("item_id")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid item_id", nil))
	}

	var campaignID *uuid.UUID
	if idStr := c.Query("campaign_id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err == nil {
			campaignID = &id
		}
	}

	var code *string
	if cStr := c.Query("code"); cStr != "" {
		code = &cStr
	}

	if campaignID == nil && code == nil {
		return responses.Error(c, apperrors.BadRequest("Either campaign_id or code must be provided", nil))
	}

	resp, err := h.svc.VerifyItemOffer(c.Context(), itemID, campaignID, code, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to verify offer", err))
	}

	return responses.OK(c, "Offer verified", resp)
}

// GetCampaignByIDDetails godoc
// @Summary      Get campaign details with hydration
// @Description  Retrieves fully hydrated details of a campaign, including eligible menu items and active codes.
// @ID           get-public-campaign-details
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        id path string true "Campaign UUID"
// @Param        lang query string false "Response language (en or ar)"
// @Success      200 {object} responses.Response{data=dto.CampaignDetailsResponse} "Details fetched successfully"
// @Failure      404 {object} responses.Response "Not found"
// @Router       /api/v1/public/campaigns/{id}/details [get]
func (h *PublicCampaignHandler) GetCampaignByIDDetails(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	resp, err := h.svc.GetCampaignByIDDetails(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign details", err))
	}

	return responses.OK(c, "Details fetched successfully", resp)
}

// GetCityLatestCampaigns godoc
// @Summary      Get latest campaigns in a city
// @Description  Returns city info and a feed of the freshest promotional deals across all stores in that city.
// @ID           get-public-city-latest-campaigns
// @Tags         promotions-public
// @Accept       json
// @Produce      json
// @Param        city_id path string true "City UUID"
// @Param        lang query string false "Response language (en or ar)"
// @Param        page query int false "Page number"
// @Param        limit query int false "Items per page"
// @Success      200 {object} responses.Response{data=dto.CityCampaignsResponse} "Campaigns fetched successfully"
// @Failure      404 {object} responses.Response "City not found"
// @Router       /api/v1/public/cities/{city_id}/campaigns/latest [get]
func (h *PublicCampaignHandler) GetCityLatestCampaigns(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	cityIDStr := c.Params("city_id")
	cityID, err := uuid.Parse(cityIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid city_id", nil))
	}

	var filters dto.ListCampaignFilters
	if err := c.QueryParser(&filters); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	resp, err := h.svc.GetCityLatestCampaigns(c.Context(), cityID, lang, filters.Page, filters.Limit)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to fetch city campaigns", err))
	}

	return responses.OK(c, "Campaigns fetched successfully", resp)
}

