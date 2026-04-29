package handlers

import (
	"encoding/json"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	activitydto "github.com/robaa12/goorder-backend/internal/modules/activities/dto"
	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
	activityservice "github.com/robaa12/goorder-backend/internal/modules/activities/service"
	storeservice "github.com/robaa12/goorder-backend/internal/modules/store/services"
)

type ActivityHandler struct {
	activityService *activityservice.ActivityService
	imageService    *storeservice.ImageService
}

func NewActivityHandler(activityService *activityservice.ActivityService, imageService *storeservice.ImageService) *ActivityHandler {
	return &ActivityHandler{activityService: activityService, imageService: imageService}
}

// Create godoc
// @Summary Create an activity
// @Description Create a new activity with localized name translations, category, price, date, location, and optional images. Images are uploaded to Bunny storage and saved as URLs. Use `default_image_index` to select the default image from the uploaded `images[]` files.
// @ID create-activity
// @Tags activities
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param translations formData string true "JSON array of translations [{lang,name}]" default([{"lang":"en","name":"Football Tournament"},{"lang":"ar","name":"بطولة كرة قدم"}])
// @Param category_id formData string true "Category UUID (from categories module)"
// @Param zone_id formData string false "Zone UUID (optional)"
// @Param price formData number true "Activity price" default(150)
// @Param date formData string true "Activity date (RFC3339 or YYYY-MM-DD)" default(2026-05-01T18:00:00Z)
// @Param address formData string true "Activity address" default(5th Settlement, New Cairo, Egypt)
// @Param city_id formData string true "City UUID"
// @Param map_url formData string false "Google Maps or map URL" default(https://maps.google.com/?q=30.0444,31.2357)
// @Param is_active formData boolean false "Whether the activity is active" default(true)
// @Param default_image_index formData int false "Index of default image in images[]" default(0)
// @Param images formData file false "Activity images (multiple files)"
// @Success 201 {object} responses.Response{data=activitydto.ActivityResponse} "Activity created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid form data or JSON payload"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/activities [post]
func (h *ActivityHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	form, err := c.MultipartForm()
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid form data", err))
	}

	translations, transErr := parseTranslations(c.FormValue("translations"), true)
	if transErr != nil {
		return responses.Error(c, transErr)
	}

	name := getENName(translations)
	if name == "" {
		return responses.Error(c, apperrors.BadRequest("English translation for name is required", nil))
	}

	categoryID, parseErr := parseCategoryID(c.FormValue("category_id"), true)
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	price, parseErr := parsePrice(c.FormValue("price"), true)
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	date, parseErr := parseDate(c.FormValue("date"), true)
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	address := c.FormValue("address")
	if address == "" {
		return responses.Error(c, apperrors.BadRequest("address is required", nil))
	}

	cityID, parseErr := parseCityID(c.FormValue("city_id"), true)
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	var zoneID *uuid.UUID
	if v := c.FormValue("zone_id"); v != "" {
		parsedZoneID, parseErr := uuid.Parse(v)
		if parseErr != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid zone ID", parseErr))
		}
		zoneID = &parsedZoneID
	}

	isActive, parseErr := parseBool(c.FormValue("is_active"), true)
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	activity := &activitymodels.Activity{
		CategoryID: categoryID,
		ZoneID:     zoneID,
		Price:      price,
		Date:       date,
		Address:    address,
		CityID:     cityID,
		IsActive:   isActive,
	}

	if v := c.FormValue("map_url"); v != "" {
		activity.MapURL = &v
	}

	images, uploadedURLs, uploadErr := h.uploadImages(c, form.File["images"], c.FormValue("default_image_index"))
	if uploadErr != nil {
		return responses.Error(c, uploadErr)
	}

	result, err := h.activityService.Create(c.Context(), lang, activity, translations, images)
	if err != nil {
		h.cleanupUploaded(c, uploadedURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create activity", err))
	}

	return responses.Created(c, "Activity created successfully", result)
}

// Update godoc
// @Summary Update an activity
// @Description Update activity fields with multipart form-data. Use `old_image_ids` to remove specific existing images and `new_images` to upload additional files.
// @ID update-activity
// @Tags activities
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path string true "Activity UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param translations formData string false "JSON array of translations [{lang,name}]" default([{"lang":"en","name":"Updated Activity Name"},{"lang":"ar","name":"اسم نشاط محدث"}])
// @Param category_id formData string false "Category UUID (from categories module)"
// @Param zone_id formData string false "Zone UUID (optional)"
// @Param price formData number false "Activity price"
// @Param date formData string false "Activity date (RFC3339 or YYYY-MM-DD)"
// @Param address formData string false "Activity address"
// @Param city_id formData string false "City UUID"
// @Param map_url formData string false "Google Maps or map URL"
// @Param is_active formData boolean false "Whether the activity is active"
// @Param old_image_ids formData string false "JSON array or CSV of existing image UUIDs to delete"
// @Param default_image_index formData int false "Index of default image in new_images[]" default(0)
// @Param new_images formData file false "New activity images to upload and append"
// @Param images formData file false "Deprecated alias for new_images"
// @Success 200 {object} responses.Response{data=activitydto.ActivityResponse} "Activity updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID, form data, or JSON payload"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Activity not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/activities/{id} [put]
func (h *ActivityHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid activity ID", err))
	}

	existing, err := h.activityService.GetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Activity not found", err))
	}

	form, err := c.MultipartForm()
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid form data", err))
	}

	activity := &activitymodels.Activity{
		CategoryID: existing.CategoryID,
		Price:      existing.Price,
		Date:       existing.Date,
		Address:    existing.Address,
		CityID:     existing.CityID,
		MapURL:     existing.MapURL,
		IsActive:   existing.IsActive,
	}
	activity.ID = id

	if v := c.FormValue("category_id"); v != "" {
		parsedCategoryID, parseErr := parseCategoryID(v, false)
		if parseErr != nil {
			return responses.Error(c, parseErr)
		}
		activity.CategoryID = parsedCategoryID
	}
	if v := c.FormValue("price"); v != "" {
		parsedPrice, parseErr := parsePrice(v, false)
		if parseErr != nil {
			return responses.Error(c, parseErr)
		}
		activity.Price = parsedPrice
	}
	if v := c.FormValue("date"); v != "" {
		parsedDate, parseErr := parseDate(v, false)
		if parseErr != nil {
			return responses.Error(c, parseErr)
		}
		activity.Date = parsedDate
	}
	if v := c.FormValue("address"); v != "" {
		activity.Address = v
	}
	if v := c.FormValue("city_id"); v != "" {
		parsedCityID, parseErr := parseCityID(v, false)
		if parseErr != nil {
			return responses.Error(c, parseErr)
		}
		activity.CityID = parsedCityID
	}
	if v := c.FormValue("zone_id"); v != "" {
		parsedZoneID, parseErr := uuid.Parse(v)
		if parseErr != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid zone ID", parseErr))
		}
		activity.ZoneID = &parsedZoneID
	}
	if v := c.FormValue("map_url"); v != "" {
		activity.MapURL = &v
	}
	if v := c.FormValue("is_active"); v != "" {
		parsedIsActive, parseErr := parseBool(v, false)
		if parseErr != nil {
			return responses.Error(c, parseErr)
		}
		activity.IsActive = parsedIsActive
	}

	upsertTranslations := false
	translations := []activitymodels.ActivityTranslation{}
	if v := c.FormValue("translations"); v != "" {
		upsertTranslations = true
		var transErr *apperrors.AppError
		translations, transErr = parseTranslations(v, false)
		if transErr != nil {
			return responses.Error(c, transErr)
		}
	}

	oldImageIDs, parseErr := parseImageIDs(c.FormValue("old_image_ids"))
	if parseErr != nil {
		return responses.Error(c, parseErr)
	}

	newImageFiles := form.File["new_images"]
	if len(newImageFiles) == 0 {
		newImageFiles = form.File["images"]
	}

	replaceImages := len(oldImageIDs) > 0 || len(newImageFiles) > 0
	images := []activitymodels.ActivityImage{}
	uploadedURLs := []string{}
	imageURLsToDelete := []string{}
	if replaceImages {
		removeByID := make(map[uuid.UUID]struct{}, len(oldImageIDs))
		for _, imageID := range oldImageIDs {
			removeByID[imageID] = struct{}{}
		}

		seenRemovals := make(map[uuid.UUID]bool, len(removeByID))
		for _, existingImage := range existing.Images {
			if _, shouldDelete := removeByID[existingImage.ID]; shouldDelete {
				seenRemovals[existingImage.ID] = true
				imageURLsToDelete = append(imageURLsToDelete, existingImage.ImageURL)
				continue
			}

			images = append(images, activitymodels.ActivityImage{
				ImageURL:  existingImage.ImageURL,
				IsDefault: existingImage.IsDefault,
			})
		}

		for _, imageID := range oldImageIDs {
			if !seenRemovals[imageID] {
				return responses.Error(c, apperrors.BadRequest("old_image_ids contains an image that does not belong to this activity", nil))
			}
		}

		if len(newImageFiles) > 0 {
			var uploadErr *apperrors.AppError
			var newImages []activitymodels.ActivityImage
			newImages, uploadedURLs, uploadErr = h.uploadImages(c, newImageFiles, c.FormValue("default_image_index"))
			if uploadErr != nil {
				return responses.Error(c, uploadErr)
			}
			images = append(images, newImages...)
		}

		defaultIndexProvided := c.FormValue("default_image_index") != ""
		normalizeActivityImages(images, defaultIndexProvided)

		if len(images) == 0 {
			replaceImages = true
		}
	}

	result, err := h.activityService.Update(c.Context(), lang, activity, translations, images, replaceImages, upsertTranslations)
	if err != nil {
		h.cleanupUploaded(c, uploadedURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update activity", err))
	}

	for _, imageURL := range imageURLsToDelete {
		_ = h.imageService.DeleteStoreImage(c.Context(), imageURL)
	}

	return responses.OK(c, "Activity updated successfully", result)
}

// List godoc
// @Summary List activities
// @Description List activities with localized names and optional filters by query, category, city, and active status. Supports sorting by date, created_at, or translated name.
// @ID list-activities
// @Tags activities
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param query query string false "Search in translated activity name (partial match)"
// @Param category_id query string false "Filter by category UUID"
// @Param city_id query string false "Filter by city UUID"
// @Param is_active query boolean false "Filter by active status"
// @Param sort query string false "Sort field: date, created_at, or name" Enums(date,created_at,name) default(date)
// @Param order query string false "Sort order: asc or desc" Enums(asc,desc) default(desc)
// @Success 200 {object} responses.Response{data=[]activitydto.ActivityResponse} "Activities fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid query parameters"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/activities [get]
func (h *ActivityHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	sort := c.Query("sort", "date")
	order := c.Query("order", "desc")

	if sort != "date" && sort != "created_at" && sort != "name" {
		return responses.Error(c, apperrors.BadRequest("Invalid sort. Allowed values: date, created_at, name", nil))
	}
	if order != "asc" && order != "desc" {
		return responses.Error(c, apperrors.BadRequest("Invalid order. Allowed values: asc, desc", nil))
	}

	var categoryID *uuid.UUID
	if v := c.Query("category_id"); v != "" {
		parsed, err := uuid.Parse(v)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid category_id", err))
		}
		categoryID = &parsed
	}

	var cityID *uuid.UUID
	if v := c.Query("city_id"); v != "" {
		parsedCityID, err := uuid.Parse(v)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid city_id", err))
		}
		cityID = &parsedCityID
	}

	var isActive *bool
	if v := c.Query("is_active"); v != "" {
		parsedIsActive, err := strconv.ParseBool(v)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid is_active. Allowed values: true, false", err))
		}
		isActive = &parsedIsActive
	}

	var query *string
	if v := c.Query("query"); v != "" {
		query = &v
	}

	listReq := &activitydto.ActivityListRequest{
		Query:      query,
		CategoryID: categoryID,
		CityID:     cityID,
		IsActive:   isActive,
		Sort:       sort,
		Order:      order,
	}

	items, err := h.activityService.List(c.Context(), lang, listReq)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list activities", err))
	}

	return responses.OK(c, "Activities fetched successfully", items)
}

// GetByID godoc
// @Summary Get activity by ID
// @Description Get one activity by ID with localized name and images.
// @ID get-activity
// @Tags activities
// @Produce json
// @Param id path string true "Activity UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=activitydto.ActivityResponse} "Activity fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid activity ID"
// @Failure 404 {object} responses.ErrorResponse "Activity not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/activities/{id} [get]
func (h *ActivityHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid activity ID", err))
	}

	item, err := h.activityService.GetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Activity not found", err))
	}

	return responses.OK(c, "Activity fetched successfully", item)
}

// AdminGetByID godoc
// @Summary Get activity by ID for admin
// @Description Get an activity with all its localized translations (unresolved array), perfectly suited for edit forms.
// @ID admin-get-activity
// @Tags activities
// @Produce json
// @Security BearerAuth
// @Param id path string true "Activity UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=activitydto.AdminActivityResponse} "Activity fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid activity ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Activity not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/activities/{id} [get]
func (h *ActivityHandler) AdminGetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid activity ID", err))
	}

	item, err := h.activityService.AdminGetByID(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Activity not found", err))
	}

	return responses.OK(c, "Activity fetched successfully", item)
}

// AdminDelete godoc
// @Summary Delete an activity (Admin)
// @Description Soft-delete an activity by UUID. Associated images are removed from storage after a successful delete.
// @ID admin-delete-activity
// @Tags activities
// @Produce json
// @Security BearerAuth
// @Param id path string true "Activity UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response "Activity deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid activity ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Activity not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/activities/{id} [delete]
func (h *ActivityHandler) AdminDelete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid activity ID", err))
	}

	existing, err := h.activityService.GetByID(c.Context(), id, contextutil.GetLang(c))
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Activity not found", err))
	}

	if err := h.activityService.Delete(c.Context(), id); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to delete activity", err))
	}

	for _, image := range existing.Images {
		_ = h.imageService.DeleteStoreImage(c.Context(), image.ImageURL)
	}

	return responses.OK(c, "Activity deleted successfully", nil)
}

func RegisterActivityRoutes(v1 fiber.Router, auth fiber.Handler, prefLang fiber.Handler, adminOnly fiber.Handler, h *ActivityHandler) {
	public := v1.Group("/activities", prefLang)
	public.Get("", h.List)
	public.Get("/:id", h.GetByID)

	admin := v1.Group("/activities", auth, prefLang, adminOnly)
	admin.Post("", h.Create)
	admin.Put("/:id", h.Update)

	adminDedicated := v1.Group("/admin/activities", auth, prefLang, adminOnly)
	adminDedicated.Get("/:id", h.AdminGetByID)
	admin.Delete("/:id", h.AdminDelete)
}

func parseTranslations(raw string, required bool) ([]activitymodels.ActivityTranslation, *apperrors.AppError) {
	if raw == "" {
		if required {
			return nil, apperrors.BadRequest("translations is required", nil)
		}
		return []activitymodels.ActivityTranslation{}, nil
	}

	var req []activitydto.TranslationInput
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return nil, apperrors.BadRequest("Invalid translations format. Expected JSON array", err)
	}

	if required && len(req) == 0 {
		return nil, apperrors.BadRequest("translations is required", nil)
	}

	seen := map[string]bool{}
	out := make([]activitymodels.ActivityTranslation, 0, len(req))
	for _, t := range req {
		if err := validators.ValidateStruct(&t); err != nil {
			return nil, apperrors.BadRequest("Invalid translations payload", err)
		}
		seen[t.Lang] = true
		out = append(out, activitymodels.ActivityTranslation{Field: "name", Lang: t.Lang, Value: t.Name})
	}

	if required && (!seen["en"] || !seen["ar"]) {
		return nil, apperrors.BadRequest("Translations for both en and ar are required", nil)
	}

	return out, nil
}

func parseCategoryID(raw string, required bool) (uuid.UUID, *apperrors.AppError) {
	if raw == "" {
		if required {
			return uuid.Nil, apperrors.BadRequest("category_id is required", nil)
		}
		return uuid.Nil, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperrors.BadRequest("Invalid category_id", err)
	}

	return id, nil
}

func parsePrice(raw string, required bool) (float64, *apperrors.AppError) {
	if raw == "" {
		if required {
			return 0, apperrors.BadRequest("price is required", nil)
		}
		return 0, nil
	}

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, apperrors.BadRequest("Invalid price", err)
	}
	if value < 0 {
		return 0, apperrors.BadRequest("price must be greater than or equal to 0", nil)
	}
	return value, nil
}

func parseDate(raw string, required bool) (time.Time, *apperrors.AppError) {
	if raw == "" {
		if required {
			return time.Time{}, apperrors.BadRequest("date is required", nil)
		}
		return time.Time{}, nil
	}

	value, err := time.Parse(time.RFC3339, raw)
	if err == nil {
		return value, nil
	}

	value, err = time.Parse("2006-01-02", raw)
	if err == nil {
		return value, nil
	}

	return time.Time{}, apperrors.BadRequest("Invalid date. Use RFC3339 or YYYY-MM-DD", err)
}

func parseCityID(raw string, required bool) (uuid.UUID, *apperrors.AppError) {
	if raw == "" {
		if required {
			return uuid.Nil, apperrors.BadRequest("city_id is required", nil)
		}
		return uuid.Nil, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperrors.BadRequest("Invalid city_id", err)
	}
	return id, nil
}

func parseBool(raw string, required bool) (bool, *apperrors.AppError) {
	if raw == "" {
		if required {
			return true, nil
		}
		return false, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, apperrors.BadRequest("Invalid is_active. Allowed values: true, false", err)
	}

	return value, nil
}

func parseImageIDs(raw string) ([]uuid.UUID, *apperrors.AppError) {
	if raw == "" {
		return []uuid.UUID{}, nil
	}

	ids := []uuid.UUID{}
	if err := json.Unmarshal([]byte(raw), &ids); err == nil {
		return ids, nil
	}

	parts := []string{}
	for _, part := range strings.Split(raw, ",") {
		v := strings.TrimSpace(part)
		if v != "" {
			parts = append(parts, v)
		}
	}

	if len(parts) == 0 {
		return []uuid.UUID{}, nil
	}

	ids = make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		id, err := uuid.Parse(part)
		if err != nil {
			return nil, apperrors.BadRequest("old_image_ids must be a JSON array of UUIDs or a comma-separated list of UUIDs", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func normalizeActivityImages(images []activitymodels.ActivityImage, defaultIndexProvided bool) {
	if len(images) == 0 {
		return
	}

	selectedDefault := -1
	for i := range images {
		if images[i].IsDefault {
			if defaultIndexProvided {
				selectedDefault = i
				continue
			}
			if selectedDefault == -1 {
				selectedDefault = i
			}
		}
	}

	if selectedDefault == -1 {
		selectedDefault = 0
	}

	for i := range images {
		images[i].IsDefault = i == selectedDefault
	}

	for i := range images {
		images[i].SortOrder = i
	}
}

func getENName(rows []activitymodels.ActivityTranslation) string {
	for _, row := range rows {
		if row.Field == "name" && row.Lang == "en" {
			return row.Value
		}
	}
	return ""
}

func (h *ActivityHandler) uploadImages(c *fiber.Ctx, files []*multipart.FileHeader, defaultIndexRaw string) ([]activitymodels.ActivityImage, []string, *apperrors.AppError) {
	defaultIdx := -1
	if defaultIndexRaw != "" {
		idx, err := strconv.Atoi(defaultIndexRaw)
		if err != nil {
			return nil, nil, apperrors.BadRequest("default_image_index must be an integer", err)
		}
		defaultIdx = idx
	}

	if defaultIdx >= len(files) {
		return nil, nil, apperrors.BadRequest("default_image_index out of range", nil)
	}

	images := make([]activitymodels.ActivityImage, 0, len(files))
	uploadedURLs := make([]string, 0, len(files))
	for i, file := range files {
		url, err := h.imageService.UploadImage(c.Context(), file, "activities")
		if err != nil {
			h.cleanupUploaded(c, uploadedURLs)
			if appErr, ok := err.(*apperrors.AppError); ok {
				return nil, nil, appErr
			}
			return nil, nil, apperrors.InternalServerError("Failed to upload image", err)
		}

		uploadedURLs = append(uploadedURLs, url)
		images = append(images, activitymodels.ActivityImage{
			ImageURL:  url,
			IsDefault: (defaultIdx == i) || (defaultIdx == -1 && i == 0),
			SortOrder: i,
		})
	}

	return images, uploadedURLs, nil
}

func (h *ActivityHandler) cleanupUploaded(c *fiber.Ctx, urls []string) {
	for _, u := range urls {
		_ = h.imageService.DeleteStoreImage(c.Context(), u)
	}
}
