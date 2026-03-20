package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// PublicHandler handles public store endpoints
type PublicHandler struct {
	storeService    services.StoreService
	categoryService services.CategoryService
}

// NewPublicHandler creates a new PublicHandler
func NewPublicHandler(
	storeService services.StoreService,
	categoryService services.CategoryService,
) *PublicHandler {
	return &PublicHandler{
		storeService:    storeService,
		categoryService: categoryService,
	}
}

// ListStores godoc
// @Summary List and search stores
// @Description Returns a paginated list of approved stores. Supports filtering by category, city, proximity search, and text search across store names/descriptions.
// @Tags stores
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param query query string false "Search term matched against store name/description"
// @Param category_id query string false "Filter by category UUID"
// @Param city query string false "Filter by city name"
// @Param latitude query number false "User latitude for proximity search (-90 to 90)"
// @Param longitude query number false "User longitude for proximity search (-180 to 180)"
// @Param radius_km query number false "Search radius in kilometers (0.1 to 100)"
// @Param is_featured query boolean false "Filter by featured status"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Items per page, 1-100 (default: 20)"
// @Success 200 {object} responses.Response{data=dto.StoreListResponse} "Stores fetched successfully"
// @Failure 400 {object} responses.Response "Invalid request parameters"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/stores [get]
func (h *PublicHandler) ListStores(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	// Parse filters
	var categoryID *uuid.UUID
	if catIDStr := c.Query("category_id"); catIDStr != "" {
		if catUUID, err := uuid.Parse(catIDStr); err == nil {
			categoryID = &catUUID
		}
	}

	var city *string
	if cityStr := c.Query("city"); cityStr != "" {
		city = &cityStr
	}

	var query *string
	if q := c.Query("query"); q != "" {
		query = &q
	}

	var isFeatured *bool
	if featStr := c.Query("is_featured"); featStr != "" {
		if feat, err := strconv.ParseBool(featStr); err == nil {
			isFeatured = &feat
		}
	}

	// Parse proximity search
	var latitude, longitude, radiusKM *float64
	if latStr := c.Query("latitude"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			latitude = &lat
		}
	}
	if lngStr := c.Query("longitude"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			longitude = &lng
		}
	}
	if radStr := c.Query("radius_km"); radStr != "" {
		if rad, err := strconv.ParseFloat(radStr, 64); err == nil {
			radiusKM = &rad
		}
	}

	// Build request
	req := &dto.StoreSearchRequest{
		Query:      query,
		CategoryID: categoryID,
		City:       city,
		Latitude:   latitude,
		Longitude:  longitude,
		RadiusKM:   radiusKM,
		IsFeatured: isFeatured,
		Page:       page,
		PageSize:   pageSize,
		Lang:       lang,
	}

	// Call service
	result, err := h.storeService.ListStores(c.Context(), req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch stores", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), result)
}

// GetStoreByID godoc
// @Summary Get store details
// @Description Fetches detailed information about a specific store by ID. Only returns approved stores.
// @Tags stores
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param latitude query number false "User latitude for distance calculation (-90 to 90)"
// @Param longitude query number false "User longitude for distance calculation (-180 to 180)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store fetched successfully"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/stores/{id} [get]
func (h *PublicHandler) GetStoreByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse user location for distance calculation
	var userLat, userLng *float64
	if latStr := c.Query("latitude"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			userLat = &lat
		}
	}
	if lngStr := c.Query("longitude"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			userLng = &lng
		}
	}

	// Call service
	store, err := h.storeService.GetStoreByID(c.Context(), id, lang, userLat, userLng)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), store)
}

// ListCategories godoc
// @Summary List store categories
// @Description Returns all active store categories with localized names
// @Tags stores
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response{data=[]dto.StoreCategoryResponse} "Categories fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/store-categories [get]
func (h *PublicHandler) ListCategories(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Call service
	categories, err := h.categoryService.ListCategories(c.Context(), true, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch categories", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.fetched"), categories)
}
