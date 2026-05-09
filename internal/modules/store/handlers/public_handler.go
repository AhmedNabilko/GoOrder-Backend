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
	storeService services.PublicStoreService
}

func getOptionalUserID(c *fiber.Ctx) uuid.UUID {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return uuid.Nil
	}
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID
	}
	if userIDStr, ok := userIDValue.(string); ok {
		id, err := uuid.Parse(userIDStr)
		if err == nil {
			return id
		}
	}
	return uuid.Nil
}

// NewPublicHandler creates a new PublicHandler
func NewPublicHandler(storeService services.PublicStoreService) *PublicHandler {
	return &PublicHandler{
		storeService: storeService,
	}
}

// @Summary List and search stores
// @Description Returns a paginated list of approved stores. Supports filtering by category, city (UUID or name), full-text search, proximity search, featured status, open status, and max delivery fee. All filters can be combined.
// @ID list-stores
// @Tags stores
// @Produce json
// @Param Accept-Language header  string  false "Response language (en or ar) - affects translated fields" default(en)
// @Param query           query   string  false "Full-text search across store name and description"
// @Param category_id     query   string  false "Filter by category UUID"
// @Param mall_id         query   string  false "Filter by mall UUID"
// @Param city_id         query   string  false "Filter by city UUID"
// @Param zone_id         query   string  false "Filter by zone UUID"
// @Param city            query   string  false "Filter by city name (partial match)"                       example(Cairo)
// @Param latitude        query   number  false "User latitude for proximity search (requires longitude and radius_km)" minimum(-90) maximum(90)
// @Param longitude       query   number  false "User longitude for proximity search (requires latitude and radius_km)" minimum(-180) maximum(180)
// @Param radius_km       query   number  false "Search radius in kilometers (requires latitude and longitude)" minimum(0.1) maximum(100)
// @Param is_featured     query   boolean false "Filter by featured status"
// @Param is_open         query   boolean false "Filter by open/closed status (omit to return all approved stores)"
// @Param delivery_fee_max query  number  false "Return only stores with delivery fee at or below this value" minimum(0)
// @Param sort            query   string  false "Sort field: created_at, name"                              Enums(created_at,name) default(created_at)
// @Param order           query   string  false "Sort order: asc or desc"                                   Enums(asc,desc) default(desc)
// @Param page            query   int     false "Page number for pagination"                                default(1) minimum(1)
// @Param page_size       query   int     false "Items per page"                                            default(20) minimum(1) maximum(100)
// @Success 200 {object} responses.Response{data=dto.PublicStoreListResponse} "Stores retrieved successfully with pagination metadata"
// @Failure 400 {object} responses.ErrorResponse "Invalid request parameters or validation errors"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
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

	// Optional zone filter
	var zoneID *uuid.UUID
	if zStr := c.Query("zone_id"); zStr != "" {
		if zUUID, err := uuid.Parse(zStr); err == nil {
			zoneID = &zUUID
		}
	}

	var cityID *uuid.UUID
	if cityIDStr := c.Query("city_id"); cityIDStr != "" {
		if cityUUID, err := uuid.Parse(cityIDStr); err == nil {
			cityID = &cityUUID
		}
	}

	var mallID *uuid.UUID
	if mallIDStr := c.Query("mall_id"); mallIDStr != "" {
		if mallUUID, err := uuid.Parse(mallIDStr); err == nil {
			mallID = &mallUUID
		}
	}

	var cityName *string
	if cn := c.Query("city"); cn != "" {
		cityName = &cn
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

	// Only filter by is_open when explicitly passed; otherwise return all approved stores.
	var isOpenPtr *bool
	if isOpenStr := c.Query("is_open"); isOpenStr != "" {
		if v, err := strconv.ParseBool(isOpenStr); err == nil {
			isOpenPtr = &v
		}
	}

	var deliveryFeeMax *float64
	if feeStr := c.Query("delivery_fee_max"); feeStr != "" {
		if fee, err := strconv.ParseFloat(feeStr, 64); err == nil {
			deliveryFeeMax = &fee
		}
	}

	sort := c.Query("sort", "created_at")
	order := c.Query("order", "desc")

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
		Query:          query,
		CategoryID:     categoryID,
		CityID:         cityID,
		MallID:         mallID,
		CityName:       cityName,
		ZoneID:         zoneID,
		Latitude:       latitude,
		Longitude:      longitude,
		RadiusKM:       radiusKM,
		IsFeatured:     isFeatured,
		IsOpen:         isOpenPtr,
		DeliveryFeeMax: deliveryFeeMax,
		Sort:           sort,
		Order:          order,
		Page:           page,
		PageSize:       pageSize,
		Lang:           lang,
		CurrentUserID:  getOptionalUserID(c),
	}

	// Call service
	result, err := h.storeService.ListStores(c.Context(), req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch stores", err), lang)
	}

	// Convert to public response (strips owner_id)
	publicStores := make([]dto.PublicStoreResponse, len(result.Stores))
	for i, s := range result.Stores {
		publicStores[i] = dto.PublicStoreResponse{
			IsFavorite:     s.IsFavorite,
			ID:             s.ID,
			Categories:     s.Categories,
			Status:         s.Status,
			StoreUIType:    s.StoreUIType,
			IsOpen:         s.IsOpen,
			HasDelivery:    s.HasDelivery,
			Name:           s.Name,
			Description:    s.Description,
			Phone:          s.Phone,
			Email:          s.Email,
			CityID:         s.CityID,
			CityName:       s.CityName,
			Address:        s.Address,
			State:          s.State,
			Country:        s.Country,
			PostalCode:     s.PostalCode,
			Latitude:       s.Latitude,
			Longitude:      s.Longitude,
			Distance:       s.Distance,
			DeliveryInfo:   s.DeliveryInfo,
			Branding:       s.Branding,
			Stats:          s.Stats,
			OperatingHours: s.OperatingHours,
			CreatedAt:      s.CreatedAt,
			UpdatedAt:      s.UpdatedAt,
		}
	}

	publicResult := &dto.PublicStoreListResponse{
		Stores:     publicStores,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), publicResult)
}

// GetStoreByID godoc
// @Summary Get store details by ID
// @Description Fetches detailed information about a specific store by its UUID. Only returns approved stores. Optionally calculates distance from user location if latitude and longitude are provided. Returns localized store name and description based on Accept-Language header.
// @ID get-store-by-id
// @Tags stores
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar) - affects translated fields" default(en)
// @Param id path string true "Store UUID"
// @Param latitude query number false "User latitude for distance calculation" minimum(-90) maximum(90)
// @Param longitude query number false "User longitude for distance calculation" minimum(-180) maximum(180)
// @Success 200 {object} responses.Response{data=dto.PublicStoreResponse} "Store details retrieved successfully - includes distance if coordinates provided"
// @Failure 404 {object} responses.ErrorResponse "Store not found or not approved"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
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
	store, err := h.storeService.GetStoreByID(c.Context(), id, lang, userLat, userLng, getOptionalUserID(c))
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	// Strip owner_id from public response
	public := &dto.PublicStoreResponse{
		IsFavorite:     store.IsFavorite,
		ID:             store.ID,
		Categories:     store.Categories,
		Status:         store.Status,
		StoreUIType:    store.StoreUIType,
		IsOpen:         store.IsOpen,
		HasDelivery:    store.HasDelivery,
		Name:           store.Name,
		Description:    store.Description,
		Phone:          store.Phone,
		Email:          store.Email,
		CityID:         store.CityID,
		CityName:       store.CityName,
		Address:        store.Address,
		State:          store.State,
		Country:        store.Country,
		PostalCode:     store.PostalCode,
		Latitude:       store.Latitude,
		Longitude:      store.Longitude,
		Distance:       store.Distance,
		DeliveryInfo:   store.DeliveryInfo,
		Branding:       store.Branding,
		Stats:          store.Stats,
		OperatingHours: store.OperatingHours,
		CreatedAt:      store.CreatedAt,
		UpdatedAt:      store.UpdatedAt,
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), public)
}
