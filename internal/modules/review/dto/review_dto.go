package dto

import (
	"time"

	reviewModels "github.com/robaa12/goorder-backend/internal/modules/review/models"
)

type CreateReviewRequest struct {
	Rating  int    `json:"rating" validate:"required,min=1,max=5"`
	Comment string `json:"comment,omitempty"`
}

// UserInfo represents minimal user information for review responses
type UserInfo struct {
	ID        string  `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Avatar    *string `json:"avatar,omitempty"`
}

type ReviewResponse struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	User             *UserInfo `json:"user,omitempty"`
	ReviewableID     string    `json:"reviewable_id"`
	ReviewableType   string    `json:"reviewable_type"`
	Rating           int       `json:"rating"`
	Comment          string    `json:"comment,omitempty"`
	VerifiedPurchase bool      `json:"verified_purchase"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PaginatedReviewsResponse struct {
	Reviews    []ReviewResponse `json:"reviews"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalItems int64            `json:"total_items"`
	TotalPages int              `json:"total_pages"`
}

func ToReviewResponse(r *reviewModels.Review) ReviewResponse {
	resp := ReviewResponse{
		ID:               r.ID.String(),
		UserID:           r.UserID.String(),
		ReviewableID:     r.ReviewableID.String(),
		ReviewableType:   r.ReviewableType,
		Rating:           r.Rating,
		Comment:          r.Comment,
		VerifiedPurchase: r.VerifiedPurchase,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}

	// Include user info if available
	if r.User != nil {
		resp.User = &UserInfo{
			ID:        r.User.ID.String(),
			FirstName: r.User.FirstName,
			LastName:  r.User.LastName,
			Avatar:    r.User.Avatar,
		}
	}

	return resp
}
