package handlers

import (
	"encoding/json"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	malldto "github.com/robaa12/goorder-backend/internal/modules/malls/dto"
	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
	mallservice "github.com/robaa12/goorder-backend/internal/modules/malls/service"
	storeservice "github.com/robaa12/goorder-backend/internal/modules/store/services"
)

type MallHandler struct {
	mallService  *mallservice.MallService
	imageService *storeservice.ImageService
}

func NewMallHandler(mallService *mallservice.MallService, imageService *storeservice.ImageService) *MallHandler {
	return &MallHandler{mallService: mallService, imageService: imageService}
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

// Create godoc
// @Summary Create a mall
// @Description Create a new mall with translations, branding images, opening hours, and social links. Images are uploaded to Bunny storage and persisted as URLs. Use `default_image_index` to pick the default image from the uploaded `images[]` array.
// @ID create-mall
// @Tags malls
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param translations formData string true "JSON array of translations [{lang,name,description}]" default([{"lang":"en","name":"Mall of Cairo","description":"Large shopping mall with dining and entertainment"},{"lang":"ar","name":"مول القاهرة","description":"مركز تسوق كبير مع مطاعم وترفيه"}])
// @Param map_url formData string false "Google Maps or map URL" default(https://maps.google.com/?q=30.0444,31.2357)
// @Param city_id formData string true "City UUID" default(550e8400-e29b-41d4-a716-446655440000)
// @Param zone_id formData string false "Zone UUID"
// @Param address formData string true "Mall address" default(5th Settlement, New Cairo, Egypt)
// @Param opening_hours formData string false "JSON object of opening hours" default({"monday":{"open":"10:00","close":"23:00","closed":false},"friday":{"open":"13:00","close":"00:00","closed":false}})
// @Param social_links formData string false "JSON array of social links" default([{"type":"facebook","value":"https://facebook.com/mallofcairo"},{"type":"instagram","value":"https://instagram.com/mallofcairo"},{"type":"phone","value":"+201001234567"}])
// @Param categories formData string false "JSON array of category UUIDs" default(["d2f1c2d4-1234-5678-abcd-ef0123456789","e3f1c2d4-1234-5678-abcd-ef0123456789"])
// @Param default_image_index formData int false "Index of default image in images[]" default(0)
// @Param images formData file false "Mall images (multiple files)"
// @Success 201 {object} responses.Response{data=malldto.MallResponse} "Mall created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid form data or JSON payload"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls [post]
func (h *MallHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	form, err := c.MultipartForm()
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid form data", err))
	}

	address := c.FormValue("address")
	if address == "" {
		return responses.Error(c, apperrors.BadRequest("address is required", nil))
	}

	translations, transErr := parseTranslations(c.FormValue("translations"), true)
	if transErr != nil {
		return responses.Error(c, transErr)
	}

	name, description := getENValues(translations)
	if name == "" {
		return responses.Error(c, apperrors.BadRequest("English translation for name is required", nil))
	}

	cityIDStr := c.FormValue("city_id")
	if cityIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("city_id is required", nil))
	}
	cityID, parseErr := uuid.Parse(cityIDStr)
	if parseErr != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid city_id", parseErr))
	}

	var zoneID *uuid.UUID
	if zoneIDStr := c.FormValue("zone_id"); zoneIDStr != "" {
		parsedZoneID, parseErr := uuid.Parse(zoneIDStr)
		if parseErr != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid zone_id", parseErr))
		}
		zoneID = &parsedZoneID
	}

	mall := &mallmodels.Mall{Address: address, CityID: cityID, ZoneID: zoneID}
	if description != "" {
		mall.Description = &description
	}
	if v := c.FormValue("map_url"); v != "" {
		mall.MapURL = &v
	}
	if v := c.FormValue("opening_hours"); v != "" {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(v), &parsed); err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid opening_hours format. Expected JSON object", err))
		}
		b, _ := json.Marshal(parsed)
		mall.OpeningHours = b
	}

	socialLinks, err := parseSocialLinks(c.FormValue("social_links"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid social_links format. Expected JSON array", err))
	}

	categoryIDs, err := parseCategoryIDs(c.FormValue("categories"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err))
	}

	images, uploadedURLs, uploadErr := h.uploadImages(c, form.File["images"], c.FormValue("default_image_index"))
	if uploadErr != nil {
		return responses.Error(c, uploadErr)
	}

	result, err := h.mallService.Create(c.Context(), lang, mall, translations, images, socialLinks, categoryIDs)
	if err != nil {
		h.cleanupUploaded(c, uploadedURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create mall", err))
	}

	return responses.Created(c, "Mall created successfully", result)
}

// Update godoc
// @Summary Update a mall
// @Description Update mall data with multipart form data. Use `old_image_ids` to remove specific existing images and `new_images` to upload additional files.
// @ID update-mall
// @Tags malls
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path string true "Mall UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param translations formData string false "JSON array of translations [{lang,name,description}]" default([{"lang":"en","name":"Mall of Cairo","description":"Updated mall description"},{"lang":"ar","name":"مول القاهرة","description":"وصف محدث للمول"}])
// @Param map_url formData string false "Google Maps or map URL" default(https://maps.google.com/?q=30.0444,31.2357)
// @Param city_id formData string false "City UUID" default(550e8400-e29b-41d4-a716-446655440000)
// @Param zone_id formData string false "Zone UUID"
// @Param address formData string false "Mall address" default(5th Settlement, New Cairo, Egypt)
// @Param opening_hours formData string false "JSON object of opening hours" default({"monday":{"open":"10:00","close":"23:30","closed":false},"saturday":{"open":"10:00","close":"23:30","closed":false}})
// @Param social_links formData string false "JSON array of social links (replace all)" default([{"type":"facebook","value":"https://facebook.com/mallofcairo"},{"type":"custom","value":"https://mall.example.com/support","custom_name":"Support"}])
// @Param categories formData string false "JSON array of category UUIDs (replace all when provided)"
// @Param old_image_ids formData string false "JSON array or CSV of existing image UUIDs to delete"
// @Param default_image_index formData int false "Index of default image in new_images[]" default(0)
// @Param new_images formData file false "New mall images to upload and append"
// @Param images formData file false "Deprecated alias for new_images"
// @Success 200 {object} responses.Response{data=malldto.MallResponse} "Mall updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID, form data, or JSON payload"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Mall not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls/{id} [put]
func (h *MallHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid mall ID", err))
	}

	existing, err := h.mallService.GetByID(c.Context(), id, lang, uuid.Nil)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Mall not found", err))
	}

	form, err := c.MultipartForm()
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid form data", err))
	}

	mall := &mallmodels.Mall{Description: existing.Description, MapURL: existing.MapURL, CityID: existing.CityID, Address: existing.Address}
	mall.ID = id
	if existing.OpeningHours != nil {
		b, _ := json.Marshal(existing.OpeningHours)
		mall.OpeningHours = b
	}

	if v := c.FormValue("map_url"); v != "" {
		mall.MapURL = &v
	}
	if cityIDStr := c.FormValue("city_id"); cityIDStr != "" {
		cityID, parseErr := uuid.Parse(cityIDStr)
		if parseErr != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid city_id", parseErr))
		}
		mall.CityID = cityID
	}
	if zoneIDStr := c.FormValue("zone_id"); zoneIDStr != "" {
		zoneID, parseErr := uuid.Parse(zoneIDStr)
		if parseErr != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid zone_id", parseErr))
		}
		mall.ZoneID = &zoneID
	}
	if v := c.FormValue("address"); v != "" {
		mall.Address = v
	}
	if v := c.FormValue("opening_hours"); v != "" {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(v), &parsed); err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid opening_hours format. Expected JSON object", err))
		}
		b, _ := json.Marshal(parsed)
		mall.OpeningHours = b
	}

	replaceSocialLinks := false
	socialLinks := []mallmodels.MallSocialLink{}
	if v := c.FormValue("social_links"); v != "" {
		replaceSocialLinks = true
		socialLinks, err = parseSocialLinks(v)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid social_links format. Expected JSON array", err))
		}
	}

	replaceCategories := false
	categoryIDs := []uuid.UUID{}
	if v := c.FormValue("categories"); v != "" {
		replaceCategories = true
		categoryIDs, err = parseCategoryIDs(v)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err))
		}
	}

	upsertTranslations := false
	translations := []mallmodels.MallTranslation{}
	if v := c.FormValue("translations"); v != "" {
		upsertTranslations = true
		var transErr *apperrors.AppError
		translations, transErr = parseTranslations(v, false)
		if transErr != nil {
			return responses.Error(c, transErr)
		}
		if _, enDescription := getENValues(translations); enDescription != "" {
			mall.Description = &enDescription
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
	images := []mallmodels.MallImage{}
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

			images = append(images, mallmodels.MallImage{
				ImageURL:  existingImage.ImageURL,
				IsDefault: existingImage.IsDefault,
			})
		}

		for _, imageID := range oldImageIDs {
			if !seenRemovals[imageID] {
				return responses.Error(c, apperrors.BadRequest("old_image_ids contains an image that does not belong to this mall", nil))
			}
		}

		if len(newImageFiles) > 0 {
			var uploadErr *apperrors.AppError
			var newImages []mallmodels.MallImage
			newImages, uploadedURLs, uploadErr = h.uploadImages(c, newImageFiles, c.FormValue("default_image_index"))
			if uploadErr != nil {
				return responses.Error(c, uploadErr)
			}
			images = append(images, newImages...)
		}

		defaultIndexProvided := c.FormValue("default_image_index") != ""
		normalizeMallImages(images, defaultIndexProvided)
	}

	result, err := h.mallService.Update(c.Context(), lang, mall, translations, images, socialLinks, categoryIDs, replaceImages, replaceSocialLinks, upsertTranslations, replaceCategories)
	if err != nil {
		h.cleanupUploaded(c, uploadedURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update mall", err))
	}

	for _, imageURL := range imageURLsToDelete {
		_ = h.imageService.DeleteStoreImage(c.Context(), imageURL)
	}

	return responses.OK(c, "Mall updated successfully", result)
}

// List godoc
// @Summary List malls
// @Description List malls with localized fields and optional filtering by translated query (name/description) and category. Supports sorting by created_at or translated name.
// @ID list-malls
// @Tags malls
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param query query string false "Search in translated mall name and description (partial match)"
// @Param category_id query string false "Filter by category UUID"
// @Param city_id query string false "Filter by city UUID"
// @Param zone_id query string false "Filter by zone UUID"
// @Param page query int false "Page number (default: 1)" default(1)
// @Param limit query int false "Items per page (default: 20)" default(20)
// @Param sort query string false "Sort field: created_at or name" Enums(created_at,name) default(created_at)
// @Param order query string false "Sort order: asc or desc" Enums(asc,desc) default(desc)
// @Success 200 {object} responses.Response{data=[]malldto.MallResponse} "Malls fetched successfully"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls [get]
func (h *MallHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	sort := c.Query("sort", "created_at")
	order := c.Query("order", "desc")

	if sort != "created_at" && sort != "name" {
		return responses.Error(c, apperrors.BadRequest("Invalid sort. Allowed values: created_at, name", nil))
	}
	if order != "asc" && order != "desc" {
		return responses.Error(c, apperrors.BadRequest("Invalid order. Allowed values: asc, desc", nil))
	}

	var categoryID *uuid.UUID
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		parsedID, err := uuid.Parse(categoryIDStr)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid category_id", err))
		}
		categoryID = &parsedID
	}

	var cityID *uuid.UUID
	if cityIDStr := c.Query("city_id"); cityIDStr != "" {
		parsedID, err := uuid.Parse(cityIDStr)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid city_id", err))
		}
		cityID = &parsedID
	}

	var zoneID *uuid.UUID
	if zoneIDStr := c.Query("zone_id"); zoneIDStr != "" {
		parsedID, err := uuid.Parse(zoneIDStr)
		if err != nil {
			return responses.Error(c, apperrors.BadRequest("Invalid zone_id", err))
		}
		zoneID = &parsedID
	}

	var query *string
	if value := c.Query("query"); value != "" {
		query = &value
	}

	listReq := &malldto.MallListRequest{
		Query:      query,
		CategoryID: categoryID,
		CityID:     cityID,
		ZoneID:     zoneID,
		Sort:       sort,
		Order:      order,
		Page:       page,
		Limit:      limit,
	}

	items, total, err := h.mallService.List(c.Context(), lang, listReq, getOptionalUserID(c))
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list malls", err))
	}
	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, "Malls fetched successfully", items, meta)
}

// GetByID godoc
// @Summary Get mall by ID
// @Description Get one mall with localized name/description, images, and social links.
// @ID get-mall
// @Tags malls
// @Produce json
// @Param id path string true "Mall UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=malldto.MallResponse} "Mall fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid mall ID"
// @Failure 404 {object} responses.ErrorResponse "Mall not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls/{id} [get]
func (h *MallHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid mall ID", err))
	}

	item, err := h.mallService.GetByID(c.Context(), id, lang, getOptionalUserID(c))
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Mall not found", err))
	}
	return responses.OK(c, "Mall fetched successfully", item)
}

// AdminGetByID godoc
// @Summary Get mall by ID for admin
// @Description Get a mall with all its localized translations (unresolved array), perfectly suited for edit forms.
// @ID admin-get-mall
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Mall UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=malldto.AdminMallResponse} "Mall fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid mall ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Mall not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/malls/{id} [get]
func (h *MallHandler) AdminGetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid mall ID", err))
	}

	item, err := h.mallService.AdminGetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Mall not found", err))
	}

	return responses.OK(c, "Mall fetched successfully", item)
}

// GetOverview godoc
// @Summary Get mall overview
// @Description Get a full overview of a mall including localized mall details and all linked stores with summary statistics.
// @ID get-mall-overview
// @Tags malls
// @Produce json
// @Param id path string true "Mall UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=malldto.MallOverviewResponse} "Mall overview fetched successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid mall ID"
// @Failure 404 {object} responses.ErrorResponse "Mall not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls/{id}/overview [get]
func (h *MallHandler) GetOverview(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid mall ID", err))
	}

	overview, err := h.mallService.Overview(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to fetch mall overview", err))
	}

	return responses.OK(c, "Mall overview fetched successfully", overview)
}

// AdminDelete godoc
// @Summary Delete a mall (Admin)
// @Description Soft-delete a mall by UUID. Associated images are removed from storage after a successful delete.
// @ID admin-delete-mall
// @Tags malls
// @Produce json
// @Security BearerAuth
// @Param id path string true "Mall UUID"
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response "Mall deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid mall ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Mall not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/malls/{id} [delete]
func (h *MallHandler) AdminDelete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid mall ID", err))
	}

	existing, err := h.mallService.GetByID(c.Context(), id, contextutil.GetLang(c), uuid.Nil)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.NotFound("Mall not found", err))
	}

	if err := h.mallService.Delete(c.Context(), id); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to delete mall", err))
	}

	for _, image := range existing.Images {
		_ = h.imageService.DeleteStoreImage(c.Context(), image.ImageURL)
	}

	return responses.OK(c, "Mall deleted successfully", nil)
}

func RegisterMallRoutes(v1 fiber.Router, auth fiber.Handler, optionalAuth fiber.Handler, prefLang fiber.Handler, adminOnly fiber.Handler, h *MallHandler) {
	public := v1.Group("/malls", optionalAuth, prefLang)
	public.Get("", h.List)
	public.Get("/:id/overview", h.GetOverview)
	public.Get("/:id", h.GetByID)

	admin := v1.Group("/malls", auth, prefLang, adminOnly)
	admin.Post("", h.Create)
	admin.Put("/:id", h.Update)
	admin.Delete("/:id", h.AdminDelete)

	adminDedicated := v1.Group("/admin/malls", auth, prefLang, adminOnly)
	adminDedicated.Get("/:id", h.AdminGetByID)
}

func parseSocialLinks(raw string) ([]mallmodels.MallSocialLink, error) {
	if raw == "" {
		return []mallmodels.MallSocialLink{}, nil
	}

	var req []malldto.SocialLinkRequest
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return nil, err
	}

	out := make([]mallmodels.MallSocialLink, 0, len(req))
	for _, s := range req {
		if err := validators.ValidateStruct(&s); err != nil {
			return nil, err
		}
		out = append(out, mallmodels.MallSocialLink{
			Type:       mallmodels.SocialLinkType(s.Type),
			Value:      s.Value,
			CustomName: s.CustomName,
		})
	}

	return out, nil
}

func parseTranslations(raw string, required bool) ([]mallmodels.MallTranslation, *apperrors.AppError) {
	if raw == "" {
		if required {
			return nil, apperrors.BadRequest("translations is required", nil)
		}
		return []mallmodels.MallTranslation{}, nil
	}

	var req []malldto.TranslationInput
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return nil, apperrors.BadRequest("Invalid translations format. Expected JSON array", err)
	}

	if required && len(req) == 0 {
		return nil, apperrors.BadRequest("translations is required", nil)
	}

	seen := map[string]bool{}
	out := make([]mallmodels.MallTranslation, 0, len(req)*2)
	for _, t := range req {
		if err := validators.ValidateStruct(&t); err != nil {
			return nil, apperrors.BadRequest("Invalid translations payload", err)
		}
		seen[t.Lang] = true
		out = append(out, mallmodels.MallTranslation{Field: "name", Lang: t.Lang, Value: t.Name})
		out = append(out, mallmodels.MallTranslation{Field: "description", Lang: t.Lang, Value: t.Description})
	}

	if required && (!seen["en"] || !seen["ar"]) {
		return nil, apperrors.BadRequest("Translations for both en and ar are required", nil)
	}

	return out, nil
}

func parseCategoryIDs(raw string) ([]uuid.UUID, error) {
	if raw == "" {
		return []uuid.UUID{}, nil
	}

	var ids []uuid.UUID
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, err
	}

	return ids, nil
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

func getENValues(rows []mallmodels.MallTranslation) (string, string) {
	var name string
	var description string
	for _, row := range rows {
		if row.Lang != "en" {
			continue
		}
		if row.Field == "name" {
			name = row.Value
		}
		if row.Field == "description" {
			description = row.Value
		}
	}
	return name, description
}

func normalizeMallImages(images []mallmodels.MallImage, defaultIndexProvided bool) {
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
		images[i].SortOrder = i
	}
}

func (h *MallHandler) uploadImages(c *fiber.Ctx, files []*multipart.FileHeader, defaultIndexRaw string) ([]mallmodels.MallImage, []string, *apperrors.AppError) {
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

	images := make([]mallmodels.MallImage, 0, len(files))
	uploadedURLs := make([]string, 0, len(files))
	for i, f := range files {
		url, err := h.imageService.UploadImage(c.Context(), f, "malls")
		if err != nil {
			h.cleanupUploaded(c, uploadedURLs)
			if appErr, ok := err.(*apperrors.AppError); ok {
				return nil, nil, appErr
			}
			return nil, nil, apperrors.InternalServerError("Failed to upload image", err)
		}
		uploadedURLs = append(uploadedURLs, url)
		images = append(images, mallmodels.MallImage{
			ImageURL:  url,
			IsDefault: (defaultIdx == i) || (defaultIdx == -1 && i == 0),
			SortOrder: i,
		})
	}

	return images, uploadedURLs, nil
}

func (h *MallHandler) cleanupUploaded(c *fiber.Ctx, urls []string) {
	for _, u := range urls {
		_ = h.imageService.DeleteStoreImage(c.Context(), u)
	}
}
