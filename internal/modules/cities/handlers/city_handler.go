package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// CityHandler handles HTTP requests for the cities module.
type CityHandler struct {
	svc service.CityService
}

// NewCityHandler creates a new CityHandler.
func NewCityHandler(svc service.CityService) *CityHandler {
	return &CityHandler{svc: svc}
}

// List godoc
// @Summary List cities
// @Description Returns a paginated list of active cities. Pass `q` to search across all language translations. Results are translated into the requested language.
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param q      query string false "Search term matched against name/description in all languages"
// @Param page   query int    false "Page number (default: 1)"
// @Param limit  query int    false "Items per page, 1–100 (default: 20)"
// @Success 200 {object} responses.Response{data=[]dto.CityResponse} "Cities fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities [get]
func (h *CityHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	params := service.ListParams{
		Query: c.Query("q"),
		Page:  page,
		Limit: limit,
	}

	cities, total, err := h.svc.List(c.Context(), params, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to list cities", err), lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "city.fetched"), cities, meta)
}

// DeliveryCheck godoc
// @Summary Check delivery availability by GPS coordinates
// @Description Checks if delivery is available at the given GPS coordinates. Returns is_available=true with city fee info if inside an active delivery zone. Invalid or out-of-range coordinates return is_available=false without an error.
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param lat query number true  "User latitude (-90 to 90)"    example(30.052)
// @Param lng query number true  "User longitude (-180 to 180)" example(31.248)
// @Success 200 {object} responses.Response{data=dto.DeliveryCheckResponse} "Delivery check completed"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/delivery-check [get]
func (h *CityHandler) DeliveryCheck(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng"), 64)

	result, err := h.svc.CheckDelivery(c.Context(), lat, lng, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to check delivery", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "city.delivery_checked"), result)
}

// GetByID godoc
// @Summary Get city by ID
// @Description Fetch a single city by UUID. Name and description resolved for requested language (falls back to English).
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID" example(a1b2c3d4-e5f6-7890-abcd-ef1234567890)
// @Success 200 {object} responses.Response{data=dto.CityResponse} "City fetched successfully"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [get]
func (h *CityHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("city.not_found", "City not found", fiber.StatusNotFound, err), lang)
	}

	city, err := h.svc.GetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch city", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "city.fetched"), city)
}

// Create godoc
// @Summary Create a city
// @Description Create a new city with multi-language translations. English name must be unique. Admin only.
// @Tags cities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateCityRequest true "City data"
// @Success 201 {object} responses.Response{data=dto.CityResponse} "City created successfully"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 409 {object} responses.Response "City name already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities [post]
func (h *CityHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.CreateCityRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Create(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create city", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "city.created"), result)
}

// Update godoc
// @Summary Update a city
// @Description Update an existing city. All fields optional; only supplied fields are changed. Provide translations array to upsert specific language entries.
// @Tags cities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID"
// @Param request body dto.UpdateCityRequest true "Fields to update"
// @Success 200 {object} responses.Response{data=dto.CityResponse} "City updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or malformed UUID"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 409 {object} responses.Response "City name already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [put]
func (h *CityHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("city.not_found", "City not found", fiber.StatusNotFound, err), lang)
	}

	var req dto.UpdateCityRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Update(c.Context(), id, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update city", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "city.updated"), result)
}

// Delete godoc
// @Summary Delete a city
// @Description Soft-delete a city by UUID. City is immediately hidden from all public endpoints.
// @Tags cities
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID"
// @Success 200 {object} responses.Response "City deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [delete]
func (h *CityHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("city.not_found", "City not found", fiber.StatusNotFound, err), lang)
	}

	if err := h.svc.Delete(c.Context(), id); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete city", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "city.deleted"), nil)
}
