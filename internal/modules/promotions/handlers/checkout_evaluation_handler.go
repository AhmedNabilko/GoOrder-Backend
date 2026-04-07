package handlers

import (
	"github.com/gofiber/fiber/v2"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/service"
)

type CheckoutEvaluationHandler struct {
	svc service.CheckoutEvaluationService
}

func NewCheckoutEvaluationHandler(svc service.CheckoutEvaluationService) *CheckoutEvaluationHandler {
	return &CheckoutEvaluationHandler{svc: svc}
}

// Evaluate godoc
// @Summary Evaluate promotions for checkout (preview only)
// @Description Calculate all applicable offers, bundles, and vouchers for checkout. Read-only preview that does NOT commit changes. Returns applied promotions with discounts, rejected promotions with reasons, total discount, and final total. Handles eligibility checks, redemption caps, conflict resolution, voucher validation, and abuse detection automatically. Use when displaying checkout summary to customers.
// @ID           evaluate-checkout-promotions
// @Tags         promotions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        request body dto.CheckoutEvaluationRequest true "Checkout details with customer_id, store_id, optional voucher_codes, subtotal, and delivery_fee"
// @Success      200 {object} responses.Response{data=dto.CheckoutEvaluationResponse} "Successfully evaluated promotions"
// @Failure 400 {object} responses.Response "Invalid request parameters"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/checkout/evaluate [post]
func (h *CheckoutEvaluationHandler) Evaluate(c *fiber.Ctx) error {
	var req dto.CheckoutEvaluationRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.svc.Evaluate(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to evaluate promotions", err))
	}

	return responses.OK(c, "Checkout promotions evaluated", result)
}
