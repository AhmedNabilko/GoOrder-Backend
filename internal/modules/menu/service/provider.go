package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
)

// GetHydratedItems satisfies the promotion.MenuProvider interface.
func (s *menuServiceBase) GetHydratedItems(ctx context.Context, itemIDs []uuid.UUID, lang string) ([]dto.HydratedItemResponse, error) {
	if len(itemIDs) == 0 {
		return []dto.HydratedItemResponse{}, nil
	}

	items, err := s.repo.GetByIDs(ctx, itemIDs)
	if err != nil {
		return nil, err
	}

	resp := make([]dto.HydratedItemResponse, len(items))
	for i, item := range items {
		primaryImage := ""
		for _, img := range item.Images {
			if img.IsPrimary {
				primaryImage = img.URL
				break
			}
		}
		if primaryImage == "" && len(item.Images) > 0 {
			primaryImage = item.Images[0].URL
		}

		resp[i] = dto.HydratedItemResponse{
			ID:       item.ID.String(),
			Name:     s.resolveTranslation(item.Translations, "name", lang),
			Price:    item.BasePrice,
			ImageURL: primaryImage,
		}
	}

	return resp, nil
}
