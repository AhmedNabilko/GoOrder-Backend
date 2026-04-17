package admin

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service/admin"
)

type CampaignHandler struct {
	svc admin.AdminCampaignService
}

func NewCampaignHandler(svc admin.AdminCampaignService) *CampaignHandler {
	return &CampaignHandler{svc: svc}
}

func (h *CampaignHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	var req dto.CreateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	storeIDStr := c.Query("store_id")
	if storeIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("store_id query parameter is required", nil))
	}
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid store_id", nil))
	}

	resp, err := h.svc.Create(c.Context(), adminID, storeID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create campaign", err))
	}

	return c.Status(fiber.StatusCreated).JSON(responses.Response{
		Success: true,
		Message: "Campaign created successfully",
		Data:    resp,
	})
}

func (h *CampaignHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	var filters dto.ListCampaignFilters
	if err := c.QueryParser(&filters); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	if filters.Lang == "" {
		filters.Lang = lang
	}

	resp, err := h.svc.ListAdminCreated(c.Context(), adminID, filters)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaigns", err))
	}

	return responses.OK(c, "Campaigns fetched successfully", resp)
}

func (h *CampaignHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	resp, err := h.svc.GetByID(c.Context(), id, nil, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign fetched successfully", resp)
}

func (h *CampaignHandler) GetByCode(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	code := c.Params("code")
	if code == "" {
		return responses.Error(c, apperrors.BadRequest("Campaign code is required", nil))
	}

	var storeID *uuid.UUID
	if storeIDStr := c.Query("store_id"); storeIDStr != "" {
		id, err := uuid.Parse(storeIDStr)
		if err == nil {
			storeID = &id
		}
	}

	resp, err := h.svc.GetByCode(c.Context(), code, storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign fetched successfully", resp)
}

func (h *CampaignHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	var req dto.UpdateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	resp, err := h.svc.Update(c.Context(), adminID, id, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update campaign", err))
	}

	return responses.OK(c, "Campaign updated successfully", resp)
}

func (h *CampaignHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	if err := h.svc.Delete(c.Context(), id, nil); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to delete campaign", err))
	}

	return c.SendStatus(fiber.StatusNoContent)
}
