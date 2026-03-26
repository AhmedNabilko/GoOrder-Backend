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

// AdminUpdateStore godoc
// @Summary Update store operational data (Admin)
// @Description Allows an admin to update a store's operational and location data: category, city, address, coordinates, and featured status. All fields are optional. Store owner updates (name, delivery settings, etc.) use PUT /api/v1/stores/{id}.
// @ID admin-update-store
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to update"
// @Param request body dto.AdminUpdateStoreRequest true "Updatable fields: category_id, city_id, address, state, country, postal_code, latitude, longitude, is_featured"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id} [put]
func (h *AdminHandler) AdminUpdateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	var req dto.AdminUpdateStoreRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	store, err := h.storeService.AdminUpdateStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.updated"), store)
}

// ApproveStore godoc
// @Summary Approve a pending store
// @Description Approves a store registration, changing its status from 'pending' to 'approved'. This makes the store visible to customers and allows the owner to open it for orders. Only admins can approve stores. Optionally include approval notes.
// @ID approve-store
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to approve"
// @Param request body dto.AdminApproveRequest false "Optional approval notes"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store approved successfully - status changed to 'approved'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition - store is not in 'pending' status"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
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
	store, err := h.storeService.ApproveStore(c.Context(), storeID, &req, lang)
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
// @Description Rejects a store registration with a required reason, changing status from 'pending' to 'rejected'. The store owner must register a new store to try again. Only admins can reject stores. The rejection reason will be visible to the store owner.
// @ID reject-store
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to reject"
// @Param request body dto.AdminRejectRequest true "Rejection reason (required, min 10 characters)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store rejected successfully - status changed to 'rejected'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition or missing/invalid rejection reason"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error - reason must be at least 10 characters"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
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
	store, err := h.storeService.RejectStore(c.Context(), storeID, &req, lang)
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
// @Description Suspends an active store with a required reason, changing status from 'approved' to 'suspended'. This prevents the store from accepting new orders and makes it invisible to customers. Only admins can suspend stores. The suspension reason will be logged and visible to the store owner.
// @ID suspend-store
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to suspend"
// @Param request body dto.AdminSuspendRequest true "Suspension reason (required, min 10 characters)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store suspended successfully - status changed to 'suspended'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition or missing/invalid suspension reason"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error - reason must be at least 10 characters"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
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
	store, err := h.storeService.SuspendStore(c.Context(), storeID, &req, lang)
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
// @Description Restores a suspended store back to 'approved' status, allowing it to accept orders again. Only previously suspended stores can be restored. The store owner can then reopen the store. Only admins can restore stores.
// @ID restore-store
// @Tags stores (admin)
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to restore"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store restored successfully - status changed back to 'approved'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition - store is not suspended"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/restore [put]
func (h *AdminHandler) RestoreStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Call service
	store, err := h.storeService.RestoreStore(c.Context(), storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to restore store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.restored"), store)
}

// CreateStore godoc
// @Summary Create a store with owner assignment (Admin)
// @Description Allows an admin to create a new store and assign an existing user as its owner. If the user has Customer role, their role will be upgraded to StoreOwner.
// @ID admin-create-store
// @Tags stores (admin)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.AdminStoreCreateRequest true "Store creation request"
// @Success 201 {object} responses.Response{data=dto.AdminStoreResponse} "Store created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "User or category not found"
// @Failure 409 {object} responses.ErrorConflict "User already owns a store"
// @Failure 422 {object} responses.ErrorResponse "User has incompatible role (driver or admin)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores [post]
func (h *AdminHandler) CreateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req dto.AdminStoreCreateRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.storeService.CreateAdminStore(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.created"), result)
}
