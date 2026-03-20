package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// AdminHandler handles admin store management endpoints
type AdminHandler struct {
	storeService services.StoreService
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(storeService services.StoreService) *AdminHandler {
	return &AdminHandler{
		storeService: storeService,
	}
}

// ApproveStore godoc
// @Summary Approve a pending store
// @Description Approves a store registration, allowing it to be visible to customers
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param request body dto.AdminApproveRequest false "Approval notes (optional)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store approved successfully"
// @Failure 400 {object} responses.Response "Invalid status transition"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/admin/stores/{id}/approve [put]
func (h *AdminHandler) ApproveStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request (optional)
	var req dto.AdminApproveRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.ApproveStore(c.Context(), storeID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to approve store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.approved"), store)
}

// RejectStore godoc
// @Summary Reject a pending store
// @Description Rejects a store registration with a reason. Store owner must register a new store.
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param request body dto.AdminRejectRequest true "Rejection reason (required)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store rejected successfully"
// @Failure 400 {object} responses.Response "Invalid status transition or missing reason"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/admin/stores/{id}/reject [put]
func (h *AdminHandler) RejectStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request
	var req dto.AdminRejectRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.RejectStore(c.Context(), storeID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to reject store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.rejected"), store)
}

// SuspendStore godoc
// @Summary Suspend an approved store
// @Description Suspends an active store, preventing it from accepting orders
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param request body dto.AdminSuspendRequest true "Suspension reason (required)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store suspended successfully"
// @Failure 400 {object} responses.Response "Invalid status transition or missing reason"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/admin/stores/{id}/suspend [put]
func (h *AdminHandler) SuspendStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request
	var req dto.AdminSuspendRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.SuspendStore(c.Context(), storeID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to suspend store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.suspended"), store)
}

// RestoreStore godoc
// @Summary Restore a suspended store
// @Description Restores a suspended store back to approved status
// @Tags stores (admin)
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store restored successfully"
// @Failure 400 {object} responses.Response "Invalid status transition"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/admin/stores/{id}/restore [put]
func (h *AdminHandler) RestoreStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Call service
	store, err := h.storeService.RestoreStore(c.Context(), storeID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to restore store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.restored"), store)
}
