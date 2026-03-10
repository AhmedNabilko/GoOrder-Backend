package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/categories/dto"
	"github.com/robaa12/goorder-backend/internal/modules/categories/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// CategoryHandler handles HTTP requests for the categories module.
type CategoryHandler struct {
	svc service.CategoryService
}

// NewCategoryHandler creates a new CategoryHandler.
func NewCategoryHandler(svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

// List godoc
// @Summary List categories
// @Description Returns a list of categories. Pass `tree=true` to get a nested tree structure (no pagination). Otherwise returns a flat paginated list. Pass `published=all` to include unpublished categories (admin intent; no server-side role enforcement on this query param).
// @Tags categories
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param tree query bool false "Return nested tree structure instead of a flat paginated list"
// @Param published query string false "Set to 'all' to include unpublished categories. Default: published only"
// @Param parent_id query string false "Filter by parent category UUID (flat list mode only)"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page, 1–100 (default: 20)"
// @Success 200 {object} responses.Response{data=[]dto.CategoryResponse} "Categories fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories [get]
func (h *CategoryHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Tree view — return nested structure without pagination
	if c.Query("tree") == "true" {
		publishedOnly := c.Query("published") != "all"
		tree, err := h.svc.ListTree(c.Context(), publishedOnly, lang)
		if err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch category tree", err), lang)
		}
		return responses.OK(c, i18n.T(lang, "category.fetched"), tree)
	}

	// Flat paginated list
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	params := service.ListParams{
		PublishedAll: c.Query("published") == "all",
		Page:         page,
		Limit:        limit,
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
		return responses.I18nError(c, apperrors.InternalServerError("Failed to list categories", err), lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "category.fetched"), cats, meta)
}

// GetByID godoc
// @Summary Get category by ID
// @Description Fetch a single category by its UUID. The name and description fields are resolved from the category's translations for the requested language (falls back to English if the requested language is not available).
// @Tags categories
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Category UUID"
// @Success 200 {object} responses.Response{data=dto.CategoryResponse} "Category fetched successfully"
// @Failure 404 {object} responses.Response "Category not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories/{id} [get]
func (h *CategoryHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("category.not_found", "Category not found", fiber.StatusNotFound, err), lang)
	}

	cat, err := h.svc.GetByID(c.Context(), id, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch category", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.fetched"), cat)
}

// Update godoc
// @Summary Update a category
// @Description Update an existing category by its UUID. All fields are optional — only supplied fields are changed. To update translations, provide the `translations` array with the desired language entries; existing translations not present in the request are left unchanged.
// @Tags categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Category UUID"
// @Param request body dto.UpdateCategoryRequest true "Fields to update"
// @Success 200 {object} responses.Response{data=dto.CategoryResponse} "Category updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or malformed UUID"
// @Failure 401 {object} responses.Response "Unauthorized - missing or invalid JWT token"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Category not found"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories/{id} [put]
func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("category.not_found", "Category not found", fiber.StatusNotFound, err), lang)
	}

	var req dto.UpdateCategoryRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Update(c.Context(), id, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update category", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.updated"), result)
}

// Delete godoc
// @Summary Delete a category
// @Description Soft-delete a category by its UUID. Child categories and associated products are NOT automatically deleted; the caller is responsible for re-parenting or removing them beforehand.
// @Tags categories
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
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
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete category", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "category.deleted"), nil)
}

// Create godoc
// @Summary Create a category
// @Description Create a new category. At least one translation entry is required. Optionally nest the category under an existing parent by supplying `parent_id`.
// @Tags categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateCategoryRequest true "Category data"
// @Success 201 {object} responses.Response{data=dto.CategoryResponse} "Category created successfully"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized - missing or invalid JWT token"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/categories [post]
func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.CreateCategoryRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Create(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create category", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "category.created"), result)
}
