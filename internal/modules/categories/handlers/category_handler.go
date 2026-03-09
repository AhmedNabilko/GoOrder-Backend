package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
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

// List handles GET /api/v1/categories
// Query params: tree (bool), page, limit, parent_id, published (admin: "all")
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

// GetByID handles GET /api/v1/categories/:id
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

// Update handles PUT /api/v1/categories/:id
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

// Delete handles DELETE /api/v1/categories/:id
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

// Create handles POST /api/v1/categories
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
