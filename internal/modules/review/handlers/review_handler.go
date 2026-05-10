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
// @Description List reviews for a given store with optional sorting
// @Tags reviews
// @Produce json
// @Param store_id path string true "Store UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param sort_by query string false "Sort field: created_at, rating" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} reviewDto.PaginatedReviewsResponse
// @Router /api/v1/stores/{store_id}/reviews [get]
func (h *ReviewHandler) ListReviews(c *fiber.Ctx) error {
	storeID, err := uuid.Parse(c.Params("store_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid store ID", err))
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	reviews, total, err := h.svc.ListReviews(c.Context(), storeID, page, pageSize, sortBy, sortDir)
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

// UpdateReview godoc
// @Summary Update a store review
// @Description Update an existing review for a store by the authenticated user who created it
// @Tags reviews
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param review_id path string true "Review UUID"
// @Param body body reviewDto.CreateReviewRequest true "Updated review payload"
// @Success 200 {object} responses.Response{data=reviewDto.ReviewResponse}
// @Failure 400 {object} responses.ErrorResponse
// @Failure 401 {object} responses.ErrorResponse
// @Failure 403 {object} responses.ErrorResponse
// @Failure 404 {object} responses.ErrorResponse
// @Router /api/v1/reviews/{review_id} [put]
func (h *ReviewHandler) UpdateReview(c *fiber.Ctx) error {
	reviewID, err := uuid.Parse(c.Params("review_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid review ID", err))
	}

	var req reviewDto.CreateReviewRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Invalid user", err))
	}

	rv, err := h.svc.UpdateReview(c.Context(), reviewID, userID, req.Rating, req.Comment)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to update review", err))
	}
	resp := reviewDto.ToReviewResponse(rv)
	return responses.OK(c, "Review updated", resp)
}

// DeleteReview godoc
// @Summary Delete a review
// @Description Delete an existing review by the authenticated user who created it
// @Tags reviews
// @Produce json
// @Security BearerAuth
// @Param review_id path string true "Review UUID"
// @Success 200 {object} responses.Response
// @Failure 401 {object} responses.ErrorResponse
// @Failure 403 {object} responses.ErrorResponse
// @Failure 404 {object} responses.ErrorResponse
// @Router /api/v1/reviews/{review_id} [delete]
func (h *ReviewHandler) DeleteReview(c *fiber.Ctx) error {
	reviewID, err := uuid.Parse(c.Params("review_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid review ID", err))
	}

	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Invalid user", err))
	}

	if err := h.svc.DeleteReview(c.Context(), reviewID, userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to delete review", err))
	}
	return responses.OK(c, "Review deleted", nil)
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userIDVal := c.Locals("userID")
	switch v := userIDVal.(type) {
	case uuid.UUID:
		return v, nil
	case string:
		return uuid.Parse(v)
	default:
		return uuid.Nil, errors.Unauthorized("Invalid user ID", nil)
	}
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
// @Description List reviews for a given mall with optional sorting
// @Tags reviews
// @Produce json
// @Param mall_id path string true "Mall UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param sort_by query string false "Sort field: created_at, rating" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} reviewDto.PaginatedReviewsResponse
// @Router /api/v1/malls/{mall_id}/reviews [get]
func (h *ReviewHandler) ListMallReviews(c *fiber.Ctx) error {
	mallID, err := uuid.Parse(c.Params("mall_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid mall ID", err))
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")
	reviews, total, err := h.svc.ListMallReviews(c.Context(), mallID, page, pageSize, sortBy, sortDir)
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
