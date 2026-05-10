package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

const maxCityImageSize = 5 * 1024 * 1024 // 5 MB

// CityHandler handles HTTP requests for the cities module.
type CityHandler struct {
	svc     service.CityService
	storage storage.StorageBackend
}

// NewCityHandler creates a new CityHandler.
func NewCityHandler(svc service.CityService, storageBackend storage.StorageBackend) *CityHandler {
	return &CityHandler{svc: svc, storage: storageBackend}
}

// List godoc
// @Summary List cities
// @Description Returns a paginated list of active cities with optional sorting. Pass `q` to search across all language translations. Results are translated into the requested language.
// @ID           list-cities
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param q      query string false "Search term matched against name/description in all languages" default(Cairo)
// @Param page   query int    false "Page number (default: 1)" default(1)
// @Param limit  query int    false "Items per page, 1–100 (default: 20)" default(20)
// @Param sort_by query string false "Sort field: created_at, name" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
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
		Query:   c.Query("q"),
		Page:    page,
		Limit:   limit,
		SortBy:  c.Query("sort_by"),
		SortDir: c.Query("sort_dir"),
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
// @ID           delivery-check
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param lat query number true  "User latitude (-90 to 90)"    default(30.0444)
// @Param lng query number true  "User longitude (-180 to 180)" default(31.2357)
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
// @ID           get-city-by-id
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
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
// @ID           create-city
// @Tags cities
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param image           formData file   false "City image (JPEG, PNG, or WebP, max 5 MB)"
// @Param country_code    formData string true  "Country code (e.g. EG)" default(EG)
// @Param country_name    formData string true  "Country name (e.g. Egypt)" default(Egypt)
// @Param currency_code   formData string true  "Currency code (e.g. EGP)" default(EGP)
// @Param latitude        formData number true  "Latitude" default(30.0444)
// @Param longitude       formData number true  "Longitude" default(31.2357)
// @Param status          formData bool   false "Active status (default: true)" default(true)
// @Param is_delivery_enabled formData bool false "Delivery enabled (default: true)" default(true)
// @Param base_delivery_fee   formData number false "Base delivery fee" default(10.00)
// @Param service_fee_rate    formData number false "Service fee rate (0–1)" default(0.05)
// @Param support_phone       formData string false "Support phone number" default(+20225791111)
// @Param translations        formData string true  "JSON array of translation objects e.g. [{\"lang\":\"en\",\"name\":\"Cairo\"}]" default([{"lang":"en","name":"Cairo","description":"The capital city of Egypt."},{"lang":"ar","name":"القاهرة","description":"عاصمة جمهورية مصر العربية."}])
// @Param boundary_polygon    formData string false "JSON array of GeoPoint objects e.g. [{\"lat\":30.0,\"lng\":31.0},...]" default([{"lat":30.1,"lng":31.1},{"lat":30.1,"lng":31.4},{"lat":29.9,"lng":31.4},{"lat":29.9,"lng":31.1}])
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

	req, parseErr := parseCityCreateForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	// Upload image if provided
	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, uploadErr := h.uploadCityImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	result, err := h.svc.Create(c.Context(), req, lang)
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
// @ID           update-city
// @Tags cities
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param id              path     string false "City UUID"
// @Param image           formData file   false "New city image (JPEG, PNG, or WebP, max 5 MB)"
// @Param country_code    formData string false "Country code" default(EG)
// @Param country_name    formData string false "Country name" default(Egypt)
// @Param currency_code   formData string false "Currency code" default(EGP)
// @Param latitude        formData number false "Latitude" default(30.0444)
// @Param longitude       formData number false "Longitude" default(31.2357)
// @Param status          formData bool   false "Active status" default(true)
// @Param is_delivery_enabled formData bool   false "Delivery enabled" default(true)
// @Param base_delivery_fee   formData number false "Base delivery fee" default(10.00)
// @Param service_fee_rate    formData number false "Service fee rate (0–1)" default(0.05)
// @Param support_phone       formData string false "Support phone number" default(+20225791111)
// @Param translations        formData string false "JSON array of translation objects" default([{"lang":"en","name":"Cairo","description":"The capital city of Egypt."},{"lang":"ar","name":"القاهرة","description":"عاصمة جمهورية مصر العربية."}])
// @Param boundary_polygon    formData string false "JSON array of GeoPoint objects" default([{"lat":30.1,"lng":31.1},{"lat":30.1,"lng":31.4},{"lat":29.9,"lng":31.4},{"lat":29.9,"lng":31.1}])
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

	req, parseErr := parseCityUpdateForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	// Upload new image if provided
	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, uploadErr := h.uploadCityImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	result, err := h.svc.Update(c.Context(), id, req, lang)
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
// @ID           delete-city
// @Tags cities
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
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

// ─── Helpers ────────────────────────────────────────────────────────────────

// uploadCityImage validates and uploads a city image to storage, returning the public URL.
func (h *CityHandler) uploadCityImage(ctx context.Context, fileHeader *multipart.FileHeader) (string, *apperrors.AppError) {
	if fileHeader.Size > maxCityImageSize {
		return "", apperrors.BadRequest("Image file too large (max 5 MB)", nil)
	}

	contentType := strings.TrimSpace(fileHeader.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return "", apperrors.BadRequest("Unsupported image format. Use JPEG, PNG, or WebP", nil)
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch {
	case contentType == "image/jpeg" && (ext == "" || ext == ".jpeg"):
		ext = ".jpg"
	case contentType == "image/png" && ext == "":
		ext = ".png"
	case contentType == "image/webp" && ext == "":
		ext = ".webp"
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", apperrors.InternalServerError("Failed to open image file", err)
	}
	defer file.Close()

	key := fmt.Sprintf("cities/%s%s", uuid.New().String(), ext)
	url, err := h.storage.UploadFile(ctx, key, file, contentType)
	if err != nil {
		return "", apperrors.InternalServerError("Failed to upload city image", err)
	}

	return url, nil
}

// parseCityCreateForm reads all fields of CreateCityRequest from a multipart form.
// Complex fields (translations, boundary_polygon) are expected as JSON strings.
func parseCityCreateForm(c *fiber.Ctx) (*dto.CreateCityRequest, *apperrors.AppError) {
	req := &dto.CreateCityRequest{
		CountryCode:  c.FormValue("country_code"),
		CountryName:  c.FormValue("country_name"),
		CurrencyCode: c.FormValue("currency_code"),
	}

	if v := c.FormValue("latitude"); v != "" {
		if lat, err := strconv.ParseFloat(v, 64); err == nil {
			req.Latitude = lat
		}
	}
	if v := c.FormValue("longitude"); v != "" {
		if lng, err := strconv.ParseFloat(v, 64); err == nil {
			req.Longitude = lng
		}
	}
	if v := c.FormValue("status"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.Status = b
		}
	}
	if v := c.FormValue("is_delivery_enabled"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsDeliveryEnabled = b
		}
	}
	if v := c.FormValue("base_delivery_fee"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.BaseDeliveryFee = f
		}
	}
	if v := c.FormValue("service_fee_fixed"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.ServiceFeeFixed = f
		}
	}
	if v := c.FormValue("support_phone"); v != "" {
		req.SupportPhone = &v
	}

	if v := c.FormValue("translations"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.BadRequest("Invalid translations JSON", err)
		}
	}
	if v := c.FormValue("boundary_polygon"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.BoundaryPolygon); err != nil {
			return nil, apperrors.BadRequest("Invalid boundary_polygon JSON", err)
		}
	}

	return req, nil
}

// parseCityUpdateForm reads all fields of UpdateCityRequest from a multipart form.
// Only fields present in the form are set (partial update semantics).
func parseCityUpdateForm(c *fiber.Ctx) (*dto.UpdateCityRequest, *apperrors.AppError) {
	req := &dto.UpdateCityRequest{}

	if v := c.FormValue("country_code"); v != "" {
		req.CountryCode = &v
	}
	if v := c.FormValue("country_name"); v != "" {
		req.CountryName = &v
	}
	if v := c.FormValue("currency_code"); v != "" {
		req.CurrencyCode = &v
	}
	if v := c.FormValue("latitude"); v != "" {
		if lat, err := strconv.ParseFloat(v, 64); err == nil {
			req.Latitude = &lat
		}
	}
	if v := c.FormValue("longitude"); v != "" {
		if lng, err := strconv.ParseFloat(v, 64); err == nil {
			req.Longitude = &lng
		}
	}
	if v := c.FormValue("status"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.Status = &b
		}
	}
	if v := c.FormValue("is_delivery_enabled"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsDeliveryEnabled = &b
		}
	}
	if v := c.FormValue("base_delivery_fee"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.BaseDeliveryFee = &f
		}
	}
	if v := c.FormValue("service_fee_fixed"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.ServiceFeeFixed = &f
		}
	}
	if v := c.FormValue("support_phone"); v != "" {
		req.SupportPhone = &v
	}

	if v := c.FormValue("translations"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.BadRequest("Invalid translations JSON", err)
		}
	}
	if v := c.FormValue("boundary_polygon"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.BoundaryPolygon); err != nil {
			return nil, apperrors.BadRequest("Invalid boundary_polygon JSON", err)
		}
	}

	return req, nil
}
