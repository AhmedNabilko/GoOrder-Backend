package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	reviewDto "github.com/robaa12/goorder-backend/internal/modules/review/dto"
	reviewService "github.com/robaa12/goorder-backend/internal/modules/review/service"
)

type ReviewHandler struct {
	svc *reviewService.ReviewService
}

func NewReviewHandler(svc *reviewService.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

// CreateReview godoc
// @Summary Create a store review
// @Description Create a review for a store by an authenticated user
// @Tags reviews
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param store_id path string true "Store UUID"
// @Param body body reviewDto.CreateReviewRequest true "Review payload"
// @Success 201 {object} responses.Response{data=reviewDto.ReviewResponse}
// @Failure 400 {object} responses.ErrorResponse
// @Failure 401 {object} responses.ErrorResponse
// @Router /api/v1/stores/{store_id}/reviews [post]
func (h *ReviewHandler) CreateReview(c *fiber.Ctx) error {
	storeIDParam := c.Params("store_id")
	storeID, err := uuid.Parse(storeIDParam)
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid store ID", err))
	}

	var req reviewDto.CreateReviewRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userIDVal := c.Locals("userID")
	var userID uuid.UUID
	switch v := userIDVal.(type) {
	case uuid.UUID:
		userID = v
	case string:
		if parsed, perr := uuid.Parse(v); perr == nil {
			userID = parsed
		}
	}
	if userID == uuid.Nil {
		return responses.Error(c, errors.Unauthorized("Invalid user", nil))
	}

	rv, err := h.svc.CreateReview(c.Context(), storeID, userID, req.Rating, req.Comment)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to create review", err))
	}
	resp := reviewDto.ToReviewResponse(rv)
	return responses.Created(c, "Review created", resp)
}

// ListReviews godoc
// @Summary List store reviews
// @Description List reviews for a given store
// @Tags reviews
// @Produce json
// @Param store_id path string true "Store UUID"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} reviewDto.PaginatedReviewsResponse
// @Router /api/v1/stores/{store_id}/reviews [get]
func (h *ReviewHandler) ListReviews(c *fiber.Ctx) error {
	storeID, err := uuid.Parse(c.Params("store_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid store ID", err))
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	reviews, total, err := h.svc.ListReviews(c.Context(), storeID, page, pageSize)
	if err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to load reviews", err))
	}
	resp := reviewDto.PaginatedReviewsResponse{
		Reviews:    make([]reviewDto.ReviewResponse, len(reviews)),
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
	}
	for i, r := range reviews {
		resp.Reviews[i] = reviewDto.ToReviewResponse(r)
	}
	return responses.OK(c, "Reviews retrieved", resp)
}

// CreateMallReview godoc
// @Summary Create a mall review
// @Description Create a review for a mall by an authenticated user
// @Tags reviews
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param mall_id path string true "Mall UUID"
// @Param body body reviewDto.CreateReviewRequest true "Review payload"
// @Success 201 {object} responses.Response{data=reviewDto.ReviewResponse}
// @Failure 400 {object} responses.ErrorResponse
// @Failure 401 {object} responses.ErrorResponse
// @Router /api/v1/malls/{mall_id}/reviews [post]
func (h *ReviewHandler) CreateMallReview(c *fiber.Ctx) error {
	mallIDParam := c.Params("mall_id")
	mallID, err := uuid.Parse(mallIDParam)
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid mall ID", err))
	}

	var req reviewDto.CreateReviewRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userIDVal := c.Locals("userID")
	var userID uuid.UUID
	switch v := userIDVal.(type) {
	case uuid.UUID:
		userID = v
	case string:
		if parsed, perr := uuid.Parse(v); perr == nil {
			userID = parsed
		}
	}
	if userID == uuid.Nil {
		return responses.Error(c, errors.Unauthorized("Invalid user", nil))
	}

	rv, err := h.svc.CreateMallReview(c.Context(), mallID, userID, req.Rating, req.Comment)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to create review", err))
	}
	resp := reviewDto.ToReviewResponse(rv)
	return responses.Created(c, "Review created", resp)
}

// ListMallReviews godoc
// @Summary List mall reviews
// @Description List reviews for a given mall
// @Tags reviews
// @Produce json
// @Param mall_id path string true "Mall UUID"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} reviewDto.PaginatedReviewsResponse
// @Router /api/v1/malls/{mall_id}/reviews [get]
func (h *ReviewHandler) ListMallReviews(c *fiber.Ctx) error {
	mallID, err := uuid.Parse(c.Params("mall_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid mall ID", err))
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	reviews, total, err := h.svc.ListMallReviews(c.Context(), mallID, page, pageSize)
	if err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to load reviews", err))
	}
	resp := reviewDto.PaginatedReviewsResponse{
		Reviews:    make([]reviewDto.ReviewResponse, len(reviews)),
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
	}
	for i, r := range reviews {
		resp.Reviews[i] = reviewDto.ToReviewResponse(r)
	}
	return responses.OK(c, "Reviews retrieved", resp)
}
