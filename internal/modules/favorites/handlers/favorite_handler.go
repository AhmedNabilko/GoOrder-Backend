package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/dto"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/service"
)

type FavoriteHandler struct {
	svc service.FavoriteService
}

func NewFavoriteHandler(svc service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{svc: svc}
}

// AddFavorite godoc
// @Summary Add a favorite
// @Description Add a store or mall to user's favorites
// @Tags favorites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.AddFavoriteRequest true "Favorite payload"
// @Success 201 {object} responses.Response{data=dto.FavoriteResponse}
// @Failure 400 {object} responses.ErrorResponse
// @Failure 401 {object} responses.ErrorResponse
// @Failure 409 {object} responses.ErrorResponse
// @Router /api/v1/favorites [post]
func (h *FavoriteHandler) AddFavorite(c *fiber.Ctx) error {
	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Invalid user", nil))
	}

	var req dto.AddFavoriteRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	fav, err := h.svc.AddFavorite(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add favorite", err))
	}

	return responses.Created(c, "Added to favorites", fav)
}

// RemoveFavorite godoc
// @Summary Remove a favorite
// @Description Remove a store or mall from user's favorites
// @Tags favorites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param entity_id path string true "Entity UUID"
// @Param entity_type path string true "Entity type (store or mall)"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.ErrorResponse
// @Failure 401 {object} responses.ErrorResponse
// @Router /api/v1/favorites/{entity_type}/{entity_id} [delete]
func (h *FavoriteHandler) RemoveFavorite(c *fiber.Ctx) error {
	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Invalid user", nil))
	}

	entityID, err := uuid.Parse(c.Params("entity_id"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid entity_id", err))
	}

	entityType := c.Params("entity_type")
	if entityType != "store" && entityType != "mall" {
		return responses.Error(c, apperrors.BadRequest("Invalid entity_type. Must be 'store' or 'mall'", nil))
	}

	err = h.svc.RemoveFavorite(c.Context(), userID, entityID, entityType)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove favorite", err))
	}

	return responses.OK(c, "Removed from favorites", nil)
}

// ListFavorites godoc
// @Summary List favorites
// @Description List user's favorite stores and malls with optional search and filters
// @Tags favorites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param query query string false "Search term"
// @Param entity_type query string false "Filter by type (store or mall)"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} responses.Response{data=dto.FavoriteListResponse}
// @Failure 401 {object} responses.ErrorResponse
// @Router /api/v1/favorites [get]
func (h *FavoriteHandler) ListFavorites(c *fiber.Ctx) error {
	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Invalid user", nil))
	}

	var req dto.FavoriteSearchRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	result, err := h.svc.ListFavorites(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list favorites", err))
	}

	return responses.OK(c, "Favorites fetched successfully", result)
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userIDVal := c.Locals("userID")
	if userID, ok := userIDVal.(uuid.UUID); ok {
		return userID, nil
	}
	if userIDStr, ok := userIDVal.(string); ok {
		return uuid.Parse(userIDStr)
	}
	return uuid.Nil, errors.New("invalid user")
}
