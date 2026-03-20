package services

import (
	"context"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
)

// CategoryService defines the business logic interface for store categories
type CategoryService interface {
	ListCategories(ctx context.Context, activeOnly bool, lang string) ([]dto.StoreCategoryResponse, error)
}

// categoryService is the concrete implementation
type categoryService struct {
	repo repository.CategoryRepository
}

// NewCategoryService creates a new categoryService
func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{
		repo: repo,
	}
}

// ListCategories returns all categories (optionally filtered by active status)
func (s *categoryService) ListCategories(ctx context.Context, activeOnly bool, lang string) ([]dto.StoreCategoryResponse, error) {
	categories, err := s.repo.List(ctx, activeOnly)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch categories", err)
	}

	responses := make([]dto.StoreCategoryResponse, len(categories))
	for i, cat := range categories {
		name := cat.NameEn
		if lang == "ar" {
			name = cat.NameAr
		}

		responses[i] = dto.StoreCategoryResponse{
			ID:        cat.ID,
			Slug:      cat.Slug,
			Name:      name,
			IconURL:   cat.IconURL,
			SortOrder: cat.SortOrder,
			IsActive:  cat.IsActive,
		}
	}

	return responses, nil
}
