package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	cartrepo "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	menurepo "github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"gorm.io/gorm"
)

type CartService interface {
	AddItem(ctx context.Context, customerID uuid.UUID, req *cartdto.AddCartItemRequest) (*cartdto.CartResponse, error)
	UpdateItem(ctx context.Context, customerID uuid.UUID, itemID uuid.UUID, req *cartdto.UpdateCartItemRequest) (*cartdto.CartResponse, error)
	RemoveItem(ctx context.Context, customerID uuid.UUID, itemID uuid.UUID) (*cartdto.CartResponse, error)
	ClearCart(ctx context.Context, customerID uuid.UUID) error
	GetCart(ctx context.Context, customerID uuid.UUID) (*cartdto.CartResponse, error)
}

type cartService struct {
	cartRepo cartrepo.CartRepository
	menuRepo menurepo.MenuRepository
	promoSvc PromotionService
}

func NewCartService(cartRepo cartrepo.CartRepository, menuRepo menurepo.MenuRepository, promoSvc PromotionService) CartService {
	return &cartService{cartRepo: cartRepo, menuRepo: menuRepo, promoSvc: promoSvc}
}

func (s *cartService) AddItem(ctx context.Context, customerID uuid.UUID, req *cartdto.AddCartItemRequest) (*cartdto.CartResponse, error) {
	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid store ID", err)
	}
	menuItemID, err := uuid.Parse(req.MenuItemID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid menu item ID", err)
	}

	menuItem, err := s.menuRepo.GetByID(ctx, menuItemID, storeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Menu item not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load menu item", err)
	}

	cart, err := s.cartRepo.EnsureCart(ctx, customerID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load cart", err)
	}

	if cart.StoreID != nil && *cart.StoreID != storeID {
		return nil, apperrors.Conflict("Cart may contain items from only one store", nil)
	}

	if cart.StoreID == nil {
		cart.StoreID = &storeID
		if err := s.cartRepo.UpdateCart(ctx, cart); err != nil {
			return nil, apperrors.InternalServerError("Failed to initialize cart store", err)
		}
	}

	existingItem, itemErr := s.cartRepo.GetCartItemByCartIDAndMenuItemID(ctx, cart.ID, menuItemID)
	if itemErr == nil {
		if existingItem.DeletedAt.Valid {
			existingItem.Quantity = req.Quantity
			existingItem.TotalPrice = float64(req.Quantity) * existingItem.UnitPrice
			existingItem.DeletedAt = gorm.DeletedAt{}
		} else {
			existingItem.Quantity += req.Quantity
			existingItem.TotalPrice = float64(existingItem.Quantity) * existingItem.UnitPrice
		}
		if err := s.cartRepo.UpdateCartItem(ctx, existingItem); err != nil {
			return nil, apperrors.InternalServerError("Failed to update cart item", err)
		}
		return s.GetCart(ctx, customerID)
	}

	if !errors.Is(itemErr, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServerError("Failed to inspect cart", itemErr)
	}

	itemName := s.getMenuItemName(menuItem)
	itemDetails := s.getMenuItemDescription(menuItem)
	imageURL := s.getMenuItemPrimaryImage(menuItem)

	cartItem := &cartmodels.CartItem{
		CartID:      cart.ID,
		MenuItemID:  menuItemID,
		Quantity:    req.Quantity,
		UnitPrice:   menuItem.BasePrice,
		TotalPrice:  float64(req.Quantity) * menuItem.BasePrice,
		ItemName:    itemName,
		ItemDetails: itemDetails,
		ImageURL:    imageURL,
	}

	if err := s.cartRepo.CreateCartItem(ctx, cartItem); err != nil {
		return nil, apperrors.InternalServerError("Failed to add item to cart", err)
	}

	return s.GetCart(ctx, customerID)
}

func (s *cartService) UpdateItem(ctx context.Context, customerID uuid.UUID, itemID uuid.UUID, req *cartdto.UpdateCartItemRequest) (*cartdto.CartResponse, error) {
	cartItem, err := s.cartRepo.GetCartItemByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Cart item not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load cart item", err)
	}

	cart, err := s.cartRepo.GetCartByID(ctx, cartItem.CartID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Cart not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load cart", err)
	}
	if cart.CustomerID != customerID {
		return nil, apperrors.Forbidden("Cart item does not belong to the current user", nil)
	}

	cartItem.Quantity = req.Quantity
	cartItem.TotalPrice = float64(req.Quantity) * cartItem.UnitPrice
	if err := s.cartRepo.UpdateCartItem(ctx, cartItem); err != nil {
		return nil, apperrors.InternalServerError("Failed to update cart item", err)
	}

	return s.GetCart(ctx, customerID)
}

func (s *cartService) RemoveItem(ctx context.Context, customerID uuid.UUID, itemID uuid.UUID) (*cartdto.CartResponse, error) {
	cartItem, err := s.cartRepo.GetCartItemByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Cart item not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load cart item", err)
	}

	cart, err := s.cartRepo.GetCartByID(ctx, cartItem.CartID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Cart not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to load cart", err)
	}
	if cart.CustomerID != customerID {
		return nil, apperrors.Forbidden("Cart item does not belong to the current user", nil)
	}

	if err := s.cartRepo.DeleteCartItem(ctx, cartItem); err != nil {
		return nil, apperrors.InternalServerError("Failed to remove cart item", err)
	}

	if err := s.synchronizeCartStore(ctx, cart); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, customerID)
}

func (s *cartService) ClearCart(ctx context.Context, customerID uuid.UUID) error {
	cart, err := s.cartRepo.EnsureCart(ctx, customerID)
	if err != nil {
		return apperrors.InternalServerError("Failed to load cart", err)
	}
	return s.cartRepo.ClearCart(ctx, cart.ID)
}

func (s *cartService) GetCart(ctx context.Context, customerID uuid.UUID) (*cartdto.CartResponse, error) {
	if s.promoSvc != nil {
		if err := s.promoSvc.RefreshPromotions(ctx, customerID); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return nil, appErr
			}
			return nil, apperrors.InternalServerError("Failed to refresh cart promotions", err)
		}
	}

	cart, err := s.cartRepo.EnsureCart(ctx, customerID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load cart", err)
	}
	if cart.ID == uuid.Nil {
		return nil, apperrors.InternalServerError("Invalid cart state", nil)
	}

	loaded, err := s.cartRepo.GetCartWithItemsAndPromotionsByCustomerID(ctx, customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &cartdto.CartResponse{
				ID:                cart.ID.String(),
				Items:             []cartdto.CartItemResponse{},
				TotalQuantity:     0,
				Subtotal:          0,
				DiscountAmount:    0,
				FreeShipping:      false,
				DeliveryFee:       0,
				TotalAmount:       0,
				AppliedPromotions: []cartdto.AppliedPromotionDTO{},
			}, nil
		}
		return nil, apperrors.InternalServerError("Failed to load cart items", err)
	}
	return s.buildCartResponse(loaded), nil
}

func (s *cartService) synchronizeCartStore(ctx context.Context, cart *cartmodels.Cart) error {
	loaded, err := s.cartRepo.GetCartWithItemsByCustomerID(ctx, cart.CustomerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return apperrors.InternalServerError("Failed to synchronize cart state", err)
	}
	if len(loaded.Items) == 0 && loaded.StoreID != nil {
		loaded.StoreID = nil
		if err := s.cartRepo.UpdateCart(ctx, loaded); err != nil {
			return apperrors.InternalServerError("Failed to reset cart store", err)
		}
	}
	return nil
}

func (s *cartService) buildCartResponse(cart *cartmodels.Cart) *cartdto.CartResponse {
	items := make([]cartdto.CartItemResponse, 0, len(cart.Items))
	totalQuantity := 0
	subtotal := 0.0
	for _, item := range cart.Items {
		items = append(items, cartdto.CartItemResponse{
			ID:          item.ID.String(),
			MenuItemID:  item.MenuItemID.String(),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
			ItemName:    item.ItemName,
			ItemDetails: item.ItemDetails,
			ImageURL:    item.ImageURL,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		})
		totalQuantity += item.Quantity
		subtotal += item.TotalPrice
	}

	promos := mapAppliedPromotionsToDTO(cart.AppliedPromotions)

	discountAmount := cart.DiscountAmount
	if !cart.FreeShipping && discountAmount == 0 {
		discountAmount = calculatePromotionsDiscount(cart.AppliedPromotions)
	}

	totalAmount := subtotal - discountAmount
	if totalAmount < 0 {
		totalAmount = 0
	}

	return &cartdto.CartResponse{
		ID:                cart.ID.String(),
		Items:             items,
		TotalQuantity:     totalQuantity,
		Subtotal:          subtotal,
		DiscountAmount:    discountAmount,
		FreeShipping:      cart.FreeShipping,
		DeliveryFee:       0,
		TotalAmount:       totalAmount,
		AppliedPromotions: promos,
		CreatedAt:         cart.CreatedAt,
		UpdatedAt:         cart.UpdatedAt,
	}
}

func (s *cartService) getMenuItemName(item *menumodels.MenuItem) string {
	return getTranslation(item.Translations, "name")
}

func (s *cartService) getMenuItemDescription(item *menumodels.MenuItem) string {
	return getTranslation(item.Translations, "description")
}

func (s *cartService) getMenuItemPrimaryImage(item *menumodels.MenuItem) string {
	for _, img := range item.Images {
		if img.IsPrimary {
			return img.URL
		}
	}
	return ""
}

func getTranslation(translations []menumodels.MenuItemTranslation, field string) string {
	for _, t := range translations {
		if t.Lang == "en" && t.Field == field {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field {
			return t.Value
		}
	}
	return ""
}
