package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cart/service"
)

type CartHandler struct {
	svc      service.CartService
	promoSvc service.PromotionService
}

func NewCartHandler(svc service.CartService, promoSvc service.PromotionService) *CartHandler {
	return &CartHandler{svc: svc, promoSvc: promoSvc}
}

// GetCart godoc
// @Summary Get user's shopping cart
// @Description Returns the current user's cart with all items, including item details and totals.
// @ID get-cart
// @Tags cart
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response "Cart retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart [get]
func (h *CartHandler) GetCart(c *fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.svc.GetCart(c.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to load cart", err))
	}
	return responses.OK(c, "Cart loaded", result)
}

// AddItem godoc
// @Summary Add item to cart
// @Description Adds a menu item to the user's shopping cart with optional variant and option selections. If cart already has items from a different store, the cart is cleared first.
// @ID add-cart-item
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body github_com_robaa12_goorder-backend_internal_modules_cart_dto.AddCartItemRequest true "Add cart item request"
// @Success 200 {object} responses.Response "Item added to cart successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request - validation failed or menu item not found"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/items [post]
func (h *CartHandler) AddItem(c *fiber.Ctx) error {
	var req dto.AddCartItemRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.svc.AddItem(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add item to cart", err))
	}
	return responses.OK(c, "Cart updated", result)
}

// UpdateItem godoc
// @Summary Update cart item quantity
// @Description Updates the quantity of an existing item in the shopping cart.
// @ID update-cart-item
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param item_id path string true "Cart item UUID"
// @Param request body github_com_robaa12_goorder-backend_internal_modules_cart_dto.UpdateCartItemRequest true "Update cart item request"
// @Success 200 {object} responses.Response "Cart item updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request - validation failed or item not found"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/items/{item_id} [put]
func (h *CartHandler) UpdateItem(c *fiber.Ctx) error {
	var req dto.UpdateCartItemRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	itemID, err := uuid.Parse(c.Params("item_id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid cart item ID", err))
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.svc.UpdateItem(c.Context(), userID, itemID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update cart item", err))
	}
	return responses.OK(c, "Cart updated", result)
}

// RemoveItem godoc
// @Summary Remove item from cart
// @Description Removes a specific item from the user's shopping cart.
// @ID remove-cart-item
// @Tags cart
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param item_id path string true "Cart item UUID"
// @Success 200 {object} responses.Response "Cart item removed successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid cart item ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/items/{item_id} [delete]
func (h *CartHandler) RemoveItem(c *fiber.Ctx) error {
	itemID, err := uuid.Parse(c.Params("item_id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid cart item ID", err))
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.svc.RemoveItem(c.Context(), userID, itemID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove cart item", err))
	}
	return responses.OK(c, "Cart updated", result)
}

// ClearCart godoc
// @Summary Clear all cart items
// @Description Removes all items from the user's shopping cart.
// @ID clear-cart
// @Tags cart
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response "Cart cleared successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart [delete]
func (h *CartHandler) ClearCart(c *fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	if err := h.svc.ClearCart(c.Context(), userID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to clear cart", err))
	}
	return responses.OK(c, "Cart cleared", nil)
}

// ApplyVoucher godoc
// @Summary Apply voucher code to cart
// @Description Applies a voucher code to the current cart and calculates the discount.
// @ID apply-voucher
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body github_com_robaa12_goorder-backend_internal_modules_cart_dto.ApplyVoucherRequest true "Apply voucher request"
// @Success 200 {object} responses.Response "Voucher applied successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid voucher code or cart"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/voucher [post]
func (h *CartHandler) ApplyVoucher(c *fiber.Ctx) error {
	if h.promoSvc == nil {
		return responses.Error(c, apperrors.InternalServerError("Promotion service not available", nil))
	}

	var req dto.ApplyVoucherRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.promoSvc.ApplyVoucher(c.Context(), userID, req.VoucherCode)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to apply voucher", err))
	}
	return responses.OK(c, "Voucher applied", result)
}

// AddBundleToCart godoc
// @Summary Add bundle offer to cart
// @Description Adds a bundle offer to the user's shopping cart as a single item with a fixed price. The bundle's items and selections are stored in the selection snapshot.
// @ID add-bundle-to-cart
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body github_com_robaa12_goorder-backend_internal_modules_cart_dto.AddBundleToCartRequest true "Add bundle to cart request"
// @Success 200 {object} responses.Response "Bundle added to cart successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request - validation failed or bundle not found"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/bundles [post]
func (h *CartHandler) AddBundleToCart(c *fiber.Ctx) error {
	var req dto.AddBundleToCartRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	result, err := h.svc.AddBundleToCart(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add bundle to cart", err))
	}
	return responses.OK(c, "Cart updated", result)
}

// RemoveVoucher godoc
// @Summary Remove voucher from cart
// @Description Removes an applied promotion from the cart.
// @ID remove-voucher
// @Tags cart
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param campaign_id path string true "Campaign ID"
// @Success 200 {object} responses.Response "Voucher removed successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid campaign ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cart/voucher/{campaign_id} [delete]
func (h *CartHandler) RemoveVoucher(c *fiber.Ctx) error {
	if h.promoSvc == nil {
		return responses.Error(c, apperrors.InternalServerError("Promotion service not available", nil))
	}

	campaignID, err := uuid.Parse(c.Params("campaign_id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	if err := h.promoSvc.RemoveVoucher(c.Context(), userID, campaignID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove voucher", err))
	}
	return responses.OK(c, "Voucher removed", nil)
}
