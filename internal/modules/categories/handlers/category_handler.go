package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/categories/dto"
	"github.com/robaa12/goorder-backend/internal/modules/categories/models"
	"github.com/robaa12/goorder-backend/internal/modules/categories/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
	"github.com/rs/zerolog/log"
)

const (
	maxCategoryImageSize = 5 * 1024 * 1024 // 5 MB
	maxCategoryImages    = 10
)

// CategoryHandler handles HTTP requests for the categories module.
type CategoryHandler struct {
	svc     service.CategoryService
	storage storage.StorageBackend
}

// NewCategoryHandler creates a new CategoryHandler.
func NewCategoryHandler(svc service.CategoryService, storageBackend storage.StorageBackend) *CategoryHandler {
	return &CategoryHandler{svc: svc, storage: storageBackend}
}

// List godoc
// @Summary List categories
// @Description Returns a list of categories. Pass `tree=true` to get a nested tree structure (no pagination). Otherwise returns a flat paginated list. Pass `published=all` to include unpublished categories (admin intent; no server-side role enforcement on this query param).
// @ID           list-categories
// @Tags categories
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param q query string false "Search term matched against name/description in all languages" default(Cairo)
// @Param tree query bool false "Return nested tree structure instead of a flat paginated list" default(false)
// @Param published query string false "Set to 'all' to include unpublished categories. Default: published only"
// @Param parent_id query string false "Filter by parent category UUID (flat list mode only)"
// @Param page query int false "Page number (default: 1)" default(1)
// @Param limit query int false "Items per page, 1–100 (default: 20)" default(20)
// @Param sort_by query string false "Sort field: sort_order, created_at, name" default(sort_order)
// @Param sort_dir query string false "Sort direction: asc, desc" default(asc)
// @Success 200 {object} responses.Response{data=[]dto.CategoryResponse} "Categories fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories [get]
func (h *CategoryHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	if c.Query("tree") == "true" {
		publishedOnly := c.Query("published") != "all"
		tree, err := h.svc.ListTree(c.Context(), publishedOnly, lang)
		if err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
		}
		return responses.OK(c, i18n.T(lang, "category.fetched"), tree)
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	params := service.ListParams{
		Q:            c.Query("q"),
		PublishedAll: c.Query("published") == "all",
		Page:         page,
		Limit:        limit,
		SortBy:       c.Query("sort_by"),
		SortDir:      c.Query("sort_dir"),
	}

	if pidStr := c.Query("parent_id"); pidStr != "" {
		pid, err := uuid.Parse(pidStr)
		if err == nil {
			params.ParentID = &pid
		}
	}

	cats, total, err := h.svc.List(c.Context(), params, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "category.fetched"), cats, meta)
}

// ListUsed godoc
// @Summary Get categories by assigned source
// @Description Returns only categories used by the specified source. Pass `source=mall`, `source=activity`, or `source=store`. For categories within a specific zone, use the `/api/v1/zones/{id}` endpoint.
// @ID get-used-categories
// @Tags categories
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param source query string true "One of mall, activity, or store" Enums(mall,activity,store)
// @Param sort_by query string false "Sort field: sort_order, created_at, name" default(sort_order)
// @Param sort_dir query string false "Sort direction: asc, desc" default(asc)
// @Success 200 {object} responses.Response{data=[]dto.CategoryResponse} "Categories fetched successfully"
// @Failure 400 {object} responses.Response "Invalid source"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories/used [get]
func (h *CategoryHandler) ListUsed(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	source := c.Query("source")

	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	cats, err := h.svc.ListUsed(c.Context(), source, lang, sortBy, sortDir)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.fetched"), cats)
}

// GetByID godoc
// @Summary      Get category by ID or slug
// @Description  Fetch a single category by its UUID or slug identifier (e.g. "electronics"). The system detects the identifier type automatically. The name and description fields are resolved for the requested language.
// @ID           get-category
// @Tags         categories
// @Produce      json
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        identifier path string true "Category UUID or slug" default(electronics)
// @Success      200 {object} responses.Response{data=dto.CategoryResponse} "Category fetched successfully"
// @Failure      404 {object} responses.Response "Category not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/categories/{identifier} [get]
func (h *CategoryHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	identifier := c.Params("identifier")

	var cat *dto.CategoryResponse
	var err error

	if id, parseErr := uuid.Parse(identifier); parseErr == nil {
		cat, err = h.svc.GetByID(c.Context(), id, lang)
	} else {
		cat, err = h.svc.GetBySlug(c.Context(), identifier, lang)
	}

	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.fetched"), cat)
}

// Create godoc
// @Summary      Create a category
// @Description  Create a new category. Both "en" and "ar" translations are required. Optionally provide a custom `slug` or nest under a `parent_id`.
// @ID           create-category
// @Tags         categories
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header   string false "Preferred language (en or ar). Default: en" default(en)
// @Param        image           formData file   false "Legacy single category image (JPEG, PNG, or WebP, max 5 MB)"
// @Param        images          formData file   false "Category images (up to 10; repeatable field; JPEG, PNG, or WebP, max 5 MB each)"
// @Param        slug            formData string false "Custom URL-friendly slug (auto-generated if omitted)" default(electronics)
// @Param        parent_id       formData string false "Parent category UUID"
// @Param        href            formData string false "Category URL path" default(/categories/food)
// @Param        color           formData string false "Hex color code" default(#FF5733)
// @Param        is_new          formData bool   false "Mark as new" default(false)
// @Param        is_coming_soon  formData bool   false "Mark as coming soon" default(false)
// @Param        is_published    formData bool   false "Publish the category" default(true)
// @Param        sort_order      formData int    false "Sort order" default(1)
// @Param        translations    formData string true  "JSON array of translations" default([{"lang":"en","name":"Food"},{"lang":"ar","name":"طعام"}])
// @Success      201 {object} responses.Response{data=dto.CategoryResponse} "Category created successfully"
// @Failure      400 {object} responses.Response "Invalid request body or slug empty"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      409 {object} responses.Response "Slug or name already exists"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/categories [post]
func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	req, parseErr := parseCategoryCreateForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid form data", err), lang)
	}

	imageFiles := collectCategoryImageFiles(form)
	if len(imageFiles) > maxCategoryImages {
		return responses.I18nError(c, apperrors.BadRequest(fmt.Sprintf("Maximum %d images allowed", maxCategoryImages), nil), lang)
	}
	imageURLs, uploadErr := h.uploadCategoryImageURLs(c.Context(), imageFiles)
	if uploadErr != nil {
		return responses.I18nError(c, uploadErr, lang)
	}
	if len(imageURLs) > 0 {
		req.ImageURLs = imageURLs
		req.ImageURL = &imageURLs[0]
	}

	result, err := h.svc.Create(c.Context(), req, lang)
	if err != nil {
		_ = h.cleanupCategoryImageURLs(context.Background(), imageURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	return responses.Created(c, i18n.T(lang, "category.created"), result)
}

// Update godoc
// @Summary Update a category
// @Description Update an existing category by its UUID. All fields are optional — only supplied fields are changed. To update images, use `old_image_ids` to specify which existing images to delete and `images` to upload new ones. Existing images not in `old_image_ids` are preserved.
// @ID           update-category
// @Tags categories
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language   header   string false "Preferred language (en or ar). Default: en" default(en)
// @Param id                path     string true  "Category UUID"
// @Param image             formData file   false "Legacy single category image (JPEG, PNG, or WebP, max 5 MB)"
// @Param images            formData file   false "New category images (up to 10 total including kept images; repeatable field; JPEG, PNG, or WebP, max 5 MB each)"
// @Param old_image_ids     formData string false "JSON array or comma-separated UUIDs of existing images to delete"
// @Param parent_id         formData string false "Parent category UUID"
// @Param clear_parent_id   formData bool   false "Set to true to remove/unset parent category"
// @Param href              formData string false "Category URL path" default(/categories/food)
// @Param color             formData string false "Hex color code" default(#FF5733)
// @Param is_new            formData bool   false "Mark as new" default(false)
// @Param is_coming_soon    formData bool   false "Mark as coming soon" default(false)
// @Param is_published      formData bool   false "Publish the category" default(true)
// @Param sort_order        formData int    false "Sort order" default(1)
// @Param translations      formData string false "JSON array of translation objects" default([{"lang":"en","name":"Food","description":"All food categories"},{"lang":"ar","name":"طعام","description":"جميع فئات الطعام"}])
// @Success 200 {object} responses.Response{data=dto.CategoryResponse} "Category updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or malformed UUID"
// @Failure 401 {object} responses.Response "Unauthorized - missing or invalid JWT token"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Category not found"
// @Failure 409 {object} responses.Response "Category name already exists or circular parent reference"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories/{id} [put]
func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("category.not_found", "Category not found", fiber.StatusNotFound, err), lang)
	}

	req, parseErr := parseCategoryUpdateForm(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid form data", err), lang)
	}

	existing, svcErr := h.svc.GetByID(c.Context(), id, lang)
	if svcErr != nil {
		if appErr, ok := svcErr.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, svcErr), lang)
	}

	oldImageIDs, parseErr := parseImageIDs(c.FormValue("old_image_ids"))
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	newImageFiles := form.File["images"]
	if len(newImageFiles) == 0 {
		newImageFiles = form.File["image"]
	}

	replaceImages := len(oldImageIDs) > 0 || len(newImageFiles) > 0
	images := []models.CategoryImage{}
	imageURLsToDelete := []string{}
	uploadedURLs := []string{}

	if replaceImages {
		removeByID := make(map[uuid.UUID]struct{}, len(oldImageIDs))
		for _, imageID := range oldImageIDs {
			removeByID[imageID] = struct{}{}
		}

		seenRemovals := make(map[uuid.UUID]bool, len(removeByID))
		for _, existingImage := range existing.Images {
			if _, shouldDelete := removeByID[existingImage.ID]; shouldDelete {
				seenRemovals[existingImage.ID] = true
				imageURLsToDelete = append(imageURLsToDelete, existingImage.URL)
				continue
			}
			images = append(images, models.CategoryImage{
				URL:       existingImage.URL,
				SortOrder: existingImage.SortOrder,
			})
		}

		for _, imageID := range oldImageIDs {
			if !seenRemovals[imageID] {
				return responses.I18nError(c, apperrors.BadRequest("old_image_ids contains an image that does not belong to this category", nil), lang)
			}
		}

		if len(newImageFiles) > 0 {
			if len(images)+len(newImageFiles) > maxCategoryImages {
				return responses.I18nError(c, apperrors.BadRequest(fmt.Sprintf("Maximum %d images allowed", maxCategoryImages), nil), lang)
			}

			newURLs, uploadErr := h.uploadCategoryImageURLs(c.Context(), newImageFiles)
			if uploadErr != nil {
				return responses.I18nError(c, uploadErr, lang)
			}
			uploadedURLs = newURLs
			for index, url := range newURLs {
				images = append(images, models.CategoryImage{
					URL:       url,
					SortOrder: len(images) + index,
				})
			}
		}

		normalizeCategoryImages(images)
	}

	result, err := h.svc.Update(c.Context(), id, req, lang, images, replaceImages)
	if err != nil {
		_ = h.cleanupCategoryImageURLs(context.Background(), uploadedURLs)
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	for _, imageURL := range imageURLsToDelete {
		_ = h.deleteCategoryImageURL(c.Context(), imageURL)
	}

	return responses.OK(c, i18n.T(lang, "category.updated"), result)
}

// Delete godoc
// @Summary Delete a category
// @Description Soft-delete a category by its UUID. Child categories and associated products are NOT automatically deleted; the caller is responsible for re-parenting or removing them beforehand.
// @ID           delete-category
// @Tags categories
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param id path string true "Category UUID"
// @Success 200 {object} responses.Response "Category deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized - missing or invalid JWT token"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Category not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories/{id} [delete]
func (h *CategoryHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("category.not_found", "Category not found", fiber.StatusNotFound, err), lang)
	}

	if err := h.svc.Delete(c.Context(), id); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.NewAppError("error.internal", "Internal server error", fiber.StatusInternalServerError, err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.deleted"), nil)
}

// ExportCSV godoc
// @Summary      Export categories as ZIP (CSV inside)
// @Description  Exports all categories as a CSV file compressed inside a ZIP archive. Pass `published=true` to export only published categories.
// @ID           export-categories-csv
// @Tags         categories
// @Produce      application/zip
// @Security     BearerAuth
// @Param        published query bool false "Export only published categories" default(false)
// @Success      200 {file} file "ZIP archive containing CSV"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/categories/export [get]
func (h *CategoryHandler) ExportCSV(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	publishedOnly := c.Query("published") == "true"

	timestamp := time.Now().Format("20060102_1504")
	csvFilename := fmt.Sprintf("categories_export_%s.csv", timestamp)
	zipFilename := fmt.Sprintf("categories_export_%s.zip", timestamp)

	var csvBuf bytes.Buffer
	if err := h.svc.ExportCSV(c.Context(), &csvBuf, publishedOnly); err != nil {
		log.Error().Err(err).Msg("Failed to export categories CSV")
		return responses.I18nError(c, apperrors.InternalServerError("Failed to export categories", err), lang)
	}

	var zipBuf bytes.Buffer
	zipWriter := zip.NewWriter(&zipBuf)

	entry, err := zipWriter.Create(csvFilename)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create ZIP entry")
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create export archive", err), lang)
	}

	if _, err := entry.Write(csvBuf.Bytes()); err != nil {
		log.Error().Err(err).Msg("Failed to write CSV into ZIP")
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create export archive", err), lang)
	}

	if err := zipWriter.Close(); err != nil {
		log.Error().Err(err).Msg("Failed to finalize ZIP archive")
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create export archive", err), lang)
	}

	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, zipFilename))

	return c.Send(zipBuf.Bytes())
}

// ─── Helpers ────────────────────────────────────────────────────────────────

func (h *CategoryHandler) uploadCategoryImage(ctx context.Context, fileHeader *multipart.FileHeader) (string, *apperrors.AppError) {
	if fileHeader.Size > maxCategoryImageSize {
		return "", apperrors.NewAppError("category.image_too_large", "Image file too large (max 5 MB)", fiber.StatusBadRequest, nil)
	}

	contentType := strings.TrimSpace(fileHeader.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return "", apperrors.NewAppError("category.unsupported_image_format", "Unsupported image format. Use JPEG, PNG, or WebP", fiber.StatusBadRequest, nil)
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
		return "", apperrors.NewAppError("error.internal", "Failed to open image file", fiber.StatusInternalServerError, err)
	}
	defer file.Close()

	key := fmt.Sprintf("categories/%s%s", uuid.New().String(), ext)
	url, err := h.storage.UploadFile(ctx, key, file, contentType)
	if err != nil {
		return "", apperrors.NewAppError("error.internal", "Failed to upload category image", fiber.StatusInternalServerError, err)
	}

	return url, nil
}

func collectCategoryImageFiles(form *multipart.Form) []*multipart.FileHeader {
	if form == nil {
		return nil
	}
	files := make([]*multipart.FileHeader, 0, len(form.File["images"])+len(form.File["image"]))
	if legacyFiles := form.File["image"]; len(legacyFiles) > 0 {
		files = append(files, legacyFiles...)
	}
	if imageFiles := form.File["images"]; len(imageFiles) > 0 {
		files = append(files, imageFiles...)
	}
	return files
}

func (h *CategoryHandler) uploadCategoryImageURLs(ctx context.Context, files []*multipart.FileHeader) ([]string, *apperrors.AppError) {
	if len(files) == 0 {
		return nil, nil
	}

	urls := make([]string, 0, len(files))
	for _, file := range files {
		url, err := h.uploadCategoryImage(ctx, file)
		if err != nil {
			_ = h.cleanupCategoryImageURLs(context.Background(), urls)
			return nil, err
		}
		urls = append(urls, url)
	}

	return urls, nil
}

func (h *CategoryHandler) cleanupCategoryImageURLs(ctx context.Context, urls []string) error {
	for _, imageURL := range urls {
		if err := h.deleteCategoryImageURL(ctx, imageURL); err != nil {
			return err
		}
	}
	return nil
}

func (h *CategoryHandler) deleteCategoryImageURL(ctx context.Context, imageURL string) error {
	if imageURL == "" {
		return nil
	}

	parts := strings.Split(imageURL, "/")
	if len(parts) < 2 {
		return apperrors.BadRequest("Invalid image URL format", nil)
	}

	key := strings.Join(parts[len(parts)-2:], "/")
	if err := h.storage.DeleteFile(ctx, key); err != nil {
		return apperrors.NewAppError("error.internal", "Failed to delete category image", fiber.StatusInternalServerError, err)
	}

	return nil
}

func parseCategoryCreateForm(c *fiber.Ctx) (*dto.CreateCategoryRequest, *apperrors.AppError) {
	req := &dto.CreateCategoryRequest{}

	if v := c.FormValue("parent_id"); v != "" {
		req.ParentID = &v
	}
	if v := c.FormValue("slug"); v != "" {
		req.Slug = &v
	}
	if v := c.FormValue("href"); v != "" {
		req.Href = &v
	}
	if v := c.FormValue("color"); v != "" {
		req.Color = &v
	}
	if v := c.FormValue("is_new"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsNew = b
		}
	}
	if v := c.FormValue("is_coming_soon"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsComingSoon = b
		}
	}
	if v := c.FormValue("is_published"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsPublished = b
		}
	}
	if v := c.FormValue("sort_order"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			req.SortOrder = n
		}
	}

	if v := c.FormValue("translations"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.NewAppError("category.invalid_json", "Invalid translations JSON", fiber.StatusBadRequest, err)
		}
	}

	return req, nil
}

func parseCategoryUpdateForm(c *fiber.Ctx) (*dto.UpdateCategoryRequest, *apperrors.AppError) {
	req := &dto.UpdateCategoryRequest{}

	if v := c.FormValue("parent_id"); v != "" {
		req.ParentID = &v
	}
	if v := c.FormValue("clear_parent_id"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.ClearParentID = b
		}
	}
	if v := c.FormValue("href"); v != "" {
		req.Href = &v
	}
	if v := c.FormValue("color"); v != "" {
		req.Color = &v
	}
	if v := c.FormValue("is_new"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsNew = &b
		}
	}
	if v := c.FormValue("is_coming_soon"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsComingSoon = &b
		}
	}
	if v := c.FormValue("is_published"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			req.IsPublished = &b
		}
	}
	if v := c.FormValue("sort_order"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			req.SortOrder = &n
		}
	}

	if v := c.FormValue("translations"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.NewAppError("category.invalid_json", "Invalid translations JSON", fiber.StatusBadRequest, err)
		}
	}

	return req, nil
}

func parseImageIDs(raw string) ([]uuid.UUID, *apperrors.AppError) {
	if raw == "" {
		return nil, nil
	}

	ids := []uuid.UUID{}
	if err := json.Unmarshal([]byte(raw), &ids); err == nil {
		return ids, nil
	}

	parts := strings.Split(raw, ",")
	parsed := make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := uuid.Parse(part)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid image ID format", err)
		}
		parsed = append(parsed, id)
	}
	return parsed, nil
}

func normalizeCategoryImages(images []models.CategoryImage) {
	for i := range images {
		images[i].SortOrder = i
	}
}
