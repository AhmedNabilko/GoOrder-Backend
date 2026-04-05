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
// @Summary Evaluate checkout promotions
// @Description Evaluate eligible offers, bundles, and vouchers for checkout
// @Tags promotions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CheckoutEvaluationRequest true "Checkout evaluation request"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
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
