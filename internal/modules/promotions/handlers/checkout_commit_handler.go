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
// @Summary Commit promotion redemption
// @Description Finalize promotion redemption after successful order confirmation
// @Tags promotions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CommitRedemptionRequest true "Commit redemption request"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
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
