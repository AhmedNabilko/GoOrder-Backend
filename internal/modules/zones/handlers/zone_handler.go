package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	zonesdto "github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	"github.com/robaa12/goorder-backend/internal/modules/zones/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// ZoneHandler handles HTTP requests for zones.
type ZoneHandler struct {
	svc service.ZoneService
}

// NewZoneHandler constructs a ZoneHandler.
func NewZoneHandler(svc service.ZoneService) *ZoneHandler {
	return &ZoneHandler{svc: svc}
}

// Create godoc
// @Summary Create a zone
// @Description Create a new operational/delivery zone linked to a city. Provide translations for supported languages (en, ar) in the `translations` array. Example translations: [{"lang":"en","name":"Downtown"},{"lang":"ar","name":"وسط المدينة"}]
// @ID create-zone
// @Tags zones
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Security BearerAuth
// @Param request body zonesdto.CreateZoneRequest true "Zone details. Field `translations` must include entries for all supported languages." example({"translations":[{"lang":"en","name":"Downtown"},{"lang":"ar","name":"وسط المدينة"}],"city_id":"550e8400-e29b-41d4-a716-446655440000","latitude":30.0444,"longitude":31.2357})
// @Success 201 {object} responses.Response{data=zonesdto.ZoneResponse} "Zone created successfully"
// @Failure 400 {object} responses.Response "Invalid request body or city UUID"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones [post]
func (h *ZoneHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req zonesdto.CreateZoneRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Create(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create zone", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "zone.created"), result)
}

// Update godoc
// @Summary Update a zone
// @Description Update an existing zone. All fields optional; only supplied fields are changed. Provide translations array to upsert specific language entries.
// @ID update-zone
// @Tags zones
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Security BearerAuth
// @Param id path string true "Zone UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param request body zonesdto.UpdateZoneRequest true "Fields to update"
// @Success 200 {object} responses.Response{data=zonesdto.ZoneResponse} "Zone updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or malformed UUID"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Zone not found"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones/{id} [put]
func (h *ZoneHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("zone.not_found", "Zone not found", fiber.StatusNotFound, err), lang)
	}

	var req zonesdto.UpdateZoneRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, apperrors.NewAppError("zone.invalid_request", "Invalid request body", fiber.StatusBadRequest, err), lang)
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Update(c.Context(), id, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update zone", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "zone.updated"), result)
}

// Delete godoc
// @Summary Delete a zone
// @Description Soft-delete a zone by UUID. Zone is immediately hidden from public endpoints.
// @ID           delete-zone
// @Tags zones
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param id path string true "Zone UUID"
// @Success 200 {object} responses.Response "Zone deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Zone not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones/{id} [delete]
func (h *ZoneHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("zone.not_found", "Zone not found", fiber.StatusNotFound, err), lang)
	}

	if err := h.svc.Delete(c.Context(), id); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete zone", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "zone.deleted"), nil)
}

// GetByID godoc
// @Summary Get zone by ID
// @Description Fetch a single zone by UUID. Name is resolved for requested language (falls back to English).
// @ID get-zone-by-id
// @Tags zones
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param id path string true "Zone UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Success 200 {object} responses.Response{data=zonesdto.ZoneResponse} "Zone fetched successfully"
// @Failure 404 {object} responses.Response "Zone not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones/{id} [get]
func (h *ZoneHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("zone.not_found", "Zone not found", fiber.StatusNotFound, err), lang)
	}

	zone, err := h.svc.GetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch zone", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "zone.fetched"), zone)
}

// AdminGetByID godoc
// @Summary Get zone by ID for admin
// @Description Fetch a single zone by UUID including all its translations, suitable for editing.
// @ID admin-get-zone-by-id
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param id path string true "Zone UUID" example(550e8400-e29b-41d4-a716-446655440000)
// @Success 200 {object} responses.Response{data=zonesdto.AdminZoneResponse} "Zone fetched successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Zone not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/admin/zones/{id} [get]
func (h *ZoneHandler) AdminGetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("zone.not_found", "Zone not found", fiber.StatusNotFound, err), lang)
	}

	zone, err := h.svc.AdminGetByID(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch zone", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "zone.fetched"), zone)
}

// List godoc
// @Summary List zones
// @Description Returns a paginated list of zones. Supports filtering by city_id and searching by name. Results are translated to requested language.
// @ID list-zones
// @Tags zones
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param q query string false "Search term (prefix match)"
// @Param city_id query string false "Filter by city UUID"
// @Param page query int false "Page number (default: 1)" default(1)
// @Param limit query int false "Items per page (default: 20)" default(20)
// @Param sort_by query string false "Sort field: created_at, name" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} responses.Response{data=[]zonesdto.ZoneListItem} "Zones fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones [get]
func (h *ZoneHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var cityIDPtr *uuid.UUID
	if cid := c.Query("city_id", ""); cid != "" {
		if parsed, err := uuid.Parse(cid); err == nil {
			cityIDPtr = &parsed
		}
	}

	params := service.ListParams{
		Search:  c.Query("q", ""),
		CityID:  cityIDPtr,
		Page:    page,
		Limit:   limit,
		SortBy:  c.Query("sort_by"),
		SortDir: c.Query("sort_dir"),
	}

	zones, total, err := h.svc.List(c.Context(), params, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to list zones", err), lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "zone.fetched"), zones, meta)
}
