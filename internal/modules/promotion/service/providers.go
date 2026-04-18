package service

import (
	"context"

	"github.com/google/uuid"
	cityDto "github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	menuDto "github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	storeDto "github.com/robaa12/goorder-backend/internal/modules/store/dto"
)

type StoreProvider interface {
	GetMinimalStore(ctx context.Context, storeID uuid.UUID, lang string) (*storeDto.MinimalStoreResponse, error)
}

type CityProvider interface {
	GetMinimalCity(ctx context.Context, cityID uuid.UUID, lang string) (*cityDto.MinimalCityResponse, error)
}

type MenuProvider interface {
	GetHydratedItems(ctx context.Context, itemIDs []uuid.UUID, lang string) ([]menuDto.HydratedItemResponse, error)
}
