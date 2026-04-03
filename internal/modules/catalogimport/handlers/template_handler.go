package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/service"
)

// TemplateHandler handles template download HTTP requests.
type TemplateHandler struct {
	service     *service.TemplateService
	rateLimiter *service.RateLimiter
}

// NewTemplateHandler creates a new TemplateHandler.
func NewTemplateHandler(svc *service.TemplateService, rl *service.RateLimiter) *TemplateHandler {
	return &TemplateHandler{
		service:     svc,
		rateLimiter: rl,
	}
}

// DownloadTemplates godoc
// @Summary      Download catalog import templates
// @Description  Downloads ZIP archive containing CSV templates for importing store catalog (products, options, variations). Templates include required headers and sample data.
// @ID           download-catalog-templates
// @Tags         admin
// @Produce      application/zip
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {string} string "ZIP file"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      429 {object} responses.Response "Too many requests"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/stores/catalog/import/templates [get]
func (h *TemplateHandler) DownloadTemplates(c *fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		h.logAttempt(c, uuid.Nil, "unauthorized")
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.Unauthorized("Invalid user ID", err))
	}

	if !h.rateLimiter.Allow(userID.String()) {
		h.logAttempt(c, userID, "rate_limited")
		return responses.Error(c, errors.NewAppError(
			"RATE_LIMIT_EXCEEDED",
			"Too many requests. Please try again later.",
			fiber.StatusTooManyRequests,
			nil,
		))
	}

	data, err := h.service.GetTemplateArchive()
	if err != nil {
		h.logAttempt(c, userID, "error")
		return responses.Error(c, errors.InternalServerError("Failed to load template archive", err))
	}

	h.logAttempt(c, userID, "success")

	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="catalog_import_templates.zip"`)

	return c.Send(data)
}

func (h *TemplateHandler) logAttempt(c *fiber.Ctx, userID uuid.UUID, status string) {
	ip := c.IP()
	logEvent := log.Info().
		Str("action", "download_import_templates").
		Str("status", status).
		Str("ip", ip)

	if userID != uuid.Nil {
		logEvent = logEvent.Str("user_id", userID.String())
	}

	logEvent.Msg("Template download attempt")
}
