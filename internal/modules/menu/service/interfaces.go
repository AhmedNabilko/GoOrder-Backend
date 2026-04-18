package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
)

type AdminMenuService interface {
	ListAdmin(ctx context.Context, storeID uuid.UUID, filter dto.AdminListMenuItemsFilter, lang string) ([]dto.MenuItemListResponse, int64, error)
	HardDelete(ctx context.Context, id uuid.UUID) error
}

type OwnerMenuService interface {
	Create(ctx context.Context, storeID uuid.UUID, req *dto.CreateMenuItemRequest, lang string) (*dto.MenuItemResponse, error)
	GetByIDForEdit(ctx context.Context, id, storeID uuid.UUID) (*dto.MenuItemEditResponse, error)
	Update(ctx context.Context, id, storeID uuid.UUID, req *dto.UpdateMenuItemRequest, lang string) (*dto.MenuItemResponse, error)
	Delete(ctx context.Context, storeID, id uuid.UUID, lang string) error
	BulkToggle(ctx context.Context, storeID uuid.UUID, req *dto.BulkToggleRequest) (*dto.BulkToggleResponse, error)
	ToggleItem(ctx context.Context, storeID, id uuid.UUID, req *dto.ToggleMenuItemRequest) (*dto.BulkToggleResponse, error)
	Reorder(ctx context.Context, storeID uuid.UUID, req *dto.ReorderRequest) (*dto.ReorderResponse, error)
}

type PublicMenuService interface {
	GetByID(ctx context.Context, id, storeID uuid.UUID, lang string) (*dto.MenuItemResponse, error)
	GetStoreSectionedMenu(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreSectionedMenuResponse, error)
	List(ctx context.Context, storeID uuid.UUID, filter dto.ListMenuItemsFilter, isOwnerOrAdmin bool, lang string) ([]dto.MenuItemListResponse, int64, error)
	GetHydratedItems(ctx context.Context, itemIDs []uuid.UUID, lang string) ([]dto.HydratedItemResponse, error)
}
