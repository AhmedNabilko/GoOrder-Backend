package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	cartrepo "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	menurepo "github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"gorm.io/datatypes"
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

	selectionSnapshot, selectionKey, unitPrice, err := s.buildSelectionSnapshot(menuItem, req)
	if err != nil {
		return nil, err
	}

	existingItem, itemErr := s.cartRepo.GetCartItemByCartIDMenuItemIDAndSelectionKey(ctx, cart.ID, menuItemID, selectionKey)
	if itemErr == nil {
		if existingItem.DeletedAt.Valid {
			existingItem.Quantity = req.Quantity
			existingItem.UnitPrice = unitPrice
			existingItem.TotalPrice = float64(req.Quantity) * existingItem.UnitPrice
			existingItem.SelectionSnapshot = selectionSnapshot
			existingItem.SelectionKey = selectionKey
			existingItem.DeletedAt = gorm.DeletedAt{}
		} else {
			existingItem.Quantity += req.Quantity
			existingItem.UnitPrice = unitPrice
			existingItem.TotalPrice = float64(existingItem.Quantity) * existingItem.UnitPrice
			existingItem.SelectionSnapshot = selectionSnapshot
			existingItem.SelectionKey = selectionKey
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
		CartID:            cart.ID,
		MenuItemID:        menuItemID,
		SelectionKey:      selectionKey,
		SelectionSnapshot: selectionSnapshot,
		Quantity:          req.Quantity,
		UnitPrice:         unitPrice,
		TotalPrice:        float64(req.Quantity) * unitPrice,
		ItemName:          itemName,
		ItemDetails:       itemDetails,
		ImageURL:          imageURL,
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
		var selections *cartdto.SelectionSnapshotResponse
		if len(item.SelectionSnapshot) > 0 {
			var snapshot cartdto.SelectionSnapshotResponse
			if err := json.Unmarshal(item.SelectionSnapshot, &snapshot); err == nil {
				selections = &snapshot
			}
		}
		items = append(items, cartdto.CartItemResponse{
			ID:          item.ID.String(),
			MenuItemID:  item.MenuItemID.String(),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
			ItemName:    item.ItemName,
			ItemDetails: item.ItemDetails,
			ImageURL:    item.ImageURL,
			Selections:  selections,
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

func (s *cartService) buildSelectionSnapshot(item *menumodels.MenuItem, req *cartdto.AddCartItemRequest) (datatypes.JSON, string, float64, error) {
	variants, variantAdjustment, err := s.validateAndBuildGroupSelections(item, req.Variants, true)
	if err != nil {
		return nil, "", 0, err
	}

	options, optionAdjustment, err := s.validateAndBuildGroupSelections(item, req.Options, false)
	if err != nil {
		return nil, "", 0, err
	}

	snapshot := cartdto.SelectionSnapshotResponse{
		BasePrice: item.BasePrice,
		UnitPrice: item.BasePrice + variantAdjustment + optionAdjustment,
		Variants:  variants,
		Options:   options,
	}
	if snapshot.UnitPrice < 0 {
		snapshot.UnitPrice = 0
	}

	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, "", 0, apperrors.InternalServerError("Failed to serialize item selections", err)
	}

	key, err := selectionSnapshotKey(raw)
	if err != nil {
		return nil, "", 0, apperrors.InternalServerError("Failed to hash item selections", err)
	}

	return datatypes.JSON(raw), key, snapshot.UnitPrice, nil
}

func (s *cartService) validateAndBuildGroupSelections(item *menumodels.MenuItem, inputs []cartdto.SelectedGroupInput, required bool) ([]cartdto.SelectionGroupResponse, float64, error) {
	if len(inputs) == 0 {
		if required {
			for _, group := range item.OptionGroups {
				if group.IsRequired {
					return nil, 0, apperrors.BadRequest("Missing required variant selection", nil)
				}
			}
		}
		return []cartdto.SelectionGroupResponse{}, 0, nil
	}

	requestedGroups := make(map[string]cartdto.SelectedGroupInput, len(inputs))
	for _, input := range inputs {
		if _, exists := requestedGroups[input.GroupID]; exists {
			return nil, 0, apperrors.BadRequest("Duplicate option group selection", nil)
		}
		requestedGroups[input.GroupID] = input
	}

	selections := make([]cartdto.SelectionGroupResponse, 0, len(inputs))
	totalAdjustment := 0.0

	for _, group := range item.OptionGroups {
		input, ok := requestedGroups[group.ID.String()]
		if !ok {
			continue
		}
		if group.IsRequired != required {
			return nil, 0, apperrors.BadRequest("Selected option group type does not match the menu item configuration", nil)
		}
		if len(input.ValueIDs) < group.MinSelections {
			return nil, 0, apperrors.BadRequest("Not enough selections for the chosen group", nil)
		}
		if group.MaxSelections != nil && len(input.ValueIDs) > *group.MaxSelections {
			return nil, 0, apperrors.BadRequest("Too many selections for the chosen group", nil)
		}

		selectedValueIDs := make(map[string]bool, len(input.ValueIDs))
		for _, valueID := range input.ValueIDs {
			if selectedValueIDs[valueID] {
				return nil, 0, apperrors.BadRequest("Duplicate option value selection", nil)
			}
			selectedValueIDs[valueID] = true
		}

		selectedValues := make([]cartdto.SelectedValueResponse, 0, len(input.ValueIDs))
		for _, value := range group.Values {
			if !selectedValueIDs[value.ID.String()] {
				continue
			}
			if !value.IsAvailable {
				return nil, 0, apperrors.BadRequest("Selected option value is unavailable", nil)
			}

			selectedValues = append(selectedValues, cartdto.SelectedValueResponse{
				ID:              value.ID.String(),
				Name:            s.getMenuOptionValueName(&value),
				PriceAdjustment: value.PriceAdjustment,
			})
			totalAdjustment += value.PriceAdjustment
		}

		if len(selectedValues) != len(input.ValueIDs) {
			return nil, 0, apperrors.BadRequest("One or more selected option values are invalid for this menu item", nil)
		}

		selection := cartdto.SelectionGroupResponse{
			ID:              group.ID.String(),
			Name:            s.getMenuOptionGroupName(&group),
			IsRequired:      group.IsRequired,
			MinSelections:   group.MinSelections,
			MaxSelections:   group.MaxSelections,
			SortOrder:       group.SortOrder,
			PriceAdjustment: 0,
			Values:          selectedValues,
		}
		for _, value := range selectedValues {
			selection.PriceAdjustment += value.PriceAdjustment
		}
		selections = append(selections, selection)
	}

	if len(selections) != len(inputs) {
		return nil, 0, apperrors.BadRequest("One or more selected option groups are invalid for this menu item", nil)
	}

	if required {
		for _, group := range item.OptionGroups {
			if group.IsRequired {
				if _, ok := requestedGroups[group.ID.String()]; !ok {
					return nil, 0, apperrors.BadRequest("Missing required variant selection", nil)
				}
			}
		}
	}

	return selections, totalAdjustment, nil
}

func (s *cartService) getMenuOptionGroupName(group *menumodels.MenuItemOptionGroup) string {
	for _, translation := range group.Translations {
		if translation.Field == "name" && translation.Lang == "en" {
			return translation.Value
		}
	}
	for _, translation := range group.Translations {
		if translation.Field == "name" {
			return translation.Value
		}
	}
	return ""
}

func (s *cartService) getMenuOptionValueName(value *menumodels.MenuItemOptionValue) string {
	for _, translation := range value.Translations {
		if translation.Field == "name" && translation.Lang == "en" {
			return translation.Value
		}
	}
	for _, translation := range value.Translations {
		if translation.Field == "name" {
			return translation.Value
		}
	}
	return ""
}

func selectionSnapshotKey(raw []byte) (string, error) {
	hash := sha256.Sum256(raw)
	return fmt.Sprintf("%x", hash[:]), nil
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
