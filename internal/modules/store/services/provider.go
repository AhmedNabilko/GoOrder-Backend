package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
)

// GetMinimalStore satisfies the promotion.StoreProvider interface.
func (s *storeServiceBase) GetMinimalStore(ctx context.Context, id uuid.UUID, lang string) (*dto.MinimalStoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	logoURL := ""
	if store.LogoURL != nil {
		logoURL = *store.LogoURL
	}

	return &dto.MinimalStoreResponse{
		ID:       store.ID.String(),
		Name:     s.getTranslation(store.Translations, "name", lang),
		ImageURL: logoURL,
	}, nil
}
