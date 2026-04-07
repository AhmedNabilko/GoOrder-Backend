package handlers

import (
	"github.com/gofiber/fiber/v2"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/service"
)

type CheckoutCommitHandler struct {
	svc service.RedemptionCommitService
}

func NewCheckoutCommitHandler(svc service.RedemptionCommitService) *CheckoutCommitHandler {
	return &CheckoutCommitHandler{svc: svc}
}

// Commit godoc
// @Summary Commit promotion redemptions after payment
// @Description Finalize and permanently record promotion redemptions after successful payment. This consumes redemption limits, marks vouchers as used, updates performance metrics, creates audit trail, and triggers abuse detection. Idempotent using idempotency_key to prevent double-redemption. CRITICAL: Call only once per order after payment confirmation, not before payment or on failed orders.
// @ID           commit-checkout-promotions
// @Tags         promotions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        request body dto.CommitRedemptionRequest true "Order details with order_id, customer_id, store_id, idempotency_key, and applied_campaign_ids"
// @Success      200 {object} responses.Response{data=dto.CommitRedemptionResponse} "Redemptions committed successfully"
// @Failure 400 {object} responses.Response "Invalid request parameters"
// @Failure 500 {object} responses.Response "Internal server error - commit failed"
// @Router /api/v1/promotions/checkout/commit [post]
func (h *CheckoutCommitHandler) Commit(c *fiber.Ctx) error {
	var req dto.CommitRedemptionRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.svc.Commit(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to commit redemption", err))
	}

	return responses.OK(c, "Promotion redemption committed", result)
}
