package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	commonErrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/ai/dto"
	"github.com/robaa12/goorder-backend/internal/modules/ai/service"
)

// ChatHandler handles HTTP requests for the AI chat endpoint.
type ChatHandler struct {
	orchestrator *service.Orchestrator
}

// NewChatHandler creates a ChatHandler with the given orchestrator.
func NewChatHandler(orchestrator *service.Orchestrator) *ChatHandler {
	return &ChatHandler{orchestrator: orchestrator}
}

// HandleChat handles POST /api/v1/ai/chat.
//
// @Summary      AI chat
// @Description  Send a natural language message to the AI assistant
// @Tags         ai
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        X-Idempotency-Key  header    string          false  "Client idempotency key (max 128 chars)"
// @Param        Accept-Language    header    string          false  "Preferred language (en or ar). Default: en" default(en)
// @Param        body               body      dto.ChatRequest true   "Chat request"
// @Success      200                {object}  responses.Response{data=dto.ChatResponse}
// @Failure      400                {object}  responses.Response
// @Failure      401                {object}  responses.Response
// @Failure      429                {object}  responses.Response
// @Router       /api/v1/ai/chat [post]
func (h *ChatHandler) HandleChat(c *fiber.Ctx) error {
	// Parse and validate request body.
	var req dto.ChatRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Merge X-Idempotency-Key header into the request.
	if key := c.Get("X-Idempotency-Key"); key != "" && req.IdempotencyKey == "" {
		req.IdempotencyKey = key
	}

	// Extract userID from the JWT middleware context.
	userID, err := getUserIDFromContext(c)
	if err != nil {
		if appErr, ok := err.(*commonErrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, commonErrors.Unauthorized("Unauthorized", err))
	}

	// Extract language from Fiber context (set by I18nMiddleware).
	lang := "en"
	if l, ok := c.Locals("lang").(string); ok && l != "" {
		lang = l
	}

	// Delegate to the orchestrator.
	resp, err := h.orchestrator.ProcessMessage(c.UserContext(), userID, lang, req.CityID, &req)
	if err != nil {
		if appErr, ok := err.(*commonErrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, commonErrors.InternalServerError("AI processing failed", err))
	}

	return responses.OK(c, "Chat response", resp)
}

// getUserIDFromContext extracts the authenticated user's UUID from the Fiber context.
// Supports both uuid.UUID and string values stored by AuthMiddleware.
func getUserIDFromContext(c *fiber.Ctx) (string, error) {
	userIDValue := c.Locals("userID")
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID.String(), nil
	}
	if userIDStr, ok := userIDValue.(string); ok && userIDStr != "" {
		return userIDStr, nil
	}
	return "", commonErrors.Unauthorized("Missing or invalid user ID in context", nil)
}
