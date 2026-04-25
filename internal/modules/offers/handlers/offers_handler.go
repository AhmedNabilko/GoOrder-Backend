package handlers

import (
	"github.com/gofiber/fiber/v2"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

type OffersHandler struct {
	svc service.OffersService
}

func NewOffersHandler(svc service.OffersService) *OffersHandler {
	return &OffersHandler{svc: svc}
}

// CreateOffer godoc
// @Summary Create offer
// @Description Create a new offer (coupon or bundle)
// @Tags offers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateOfferRequest true "Offer payload"
// @Success 201 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/offers [post]
func (h *OffersHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateOfferRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Extract actor ID from context. Auth middleware may set it as string or uuid.UUID.
	var actorIDStr string
	switch v := c.Locals("userID").(type) {
	case string:
		actorIDStr = v
	case interface{ String() string }:
		actorIDStr = v.String()
	default:
		actorIDStr = ""
	}

	offer, err := h.svc.Create(c.Context(), &req, actorIDStr)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create offer", err))
	}

	return responses.Created(c, "Offer created successfully", fiber.Map{"id": offer.ID.String()})
}
