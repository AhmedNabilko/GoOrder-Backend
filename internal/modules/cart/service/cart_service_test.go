package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"gorm.io/gorm"
)

func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }

type mockCartRepository struct {
	ensureCartFn                 func(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error)
	getCartWithItemsByCustomerFn func(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error)
	getCartWithItemsAndPromosFn  func(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error)
}

func (m *mockCartRepository) EnsureCart(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error) {
	if m.ensureCartFn != nil {
		return m.ensureCartFn(ctx, customerID)
	}
	return nil, nil
}

func (m *mockCartRepository) GetCartWithItemsByCustomerID(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error) {
	if m.getCartWithItemsByCustomerFn != nil {
		return m.getCartWithItemsByCustomerFn(ctx, customerID)
	}
	return nil, nil
}

func (m *mockCartRepository) GetCartWithItemsAndPromotionsByCustomerID(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error) {
	if m.getCartWithItemsAndPromosFn != nil {
		return m.getCartWithItemsAndPromosFn(ctx, customerID)
	}
	if m.getCartWithItemsByCustomerFn != nil {
		return m.getCartWithItemsByCustomerFn(ctx, customerID)
	}
	return nil, nil
}

func (m *mockCartRepository) GetCartByID(ctx context.Context, id uuid.UUID) (*cartmodels.Cart, error) {
	return nil, errors.New("not implemented")
}

func (m *mockCartRepository) GetCartItemByID(ctx context.Context, itemID uuid.UUID) (*cartmodels.CartItem, error) {
	return nil, errors.New("not implemented")
}

func (m *mockCartRepository) GetCartItemByCartIDMenuItemIDAndSelectionKey(ctx context.Context, cartID, menuItemID uuid.UUID, selectionKey string) (*cartmodels.CartItem, error) {
	return nil, errors.New("not implemented")
}

func (m *mockCartRepository) CreateCartItem(ctx context.Context, item *cartmodels.CartItem) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) UpdateCartItem(ctx context.Context, item *cartmodels.CartItem) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) DeleteCartItem(ctx context.Context, item *cartmodels.CartItem) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) ClearCart(ctx context.Context, cartID uuid.UUID) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) UpdateCart(ctx context.Context, cart *cartmodels.Cart) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) ClearPromotions(ctx context.Context, cartID uuid.UUID) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) AddPromotion(ctx context.Context, promo *cartmodels.CartAppliedPromotion) error {
	return errors.New("not implemented")
}

func (m *mockCartRepository) DeletePromotion(ctx context.Context, promo *cartmodels.CartAppliedPromotion) error {
	return errors.New("not implemented")
}

func TestCartServiceGetCart_InvalidCartState(t *testing.T) {
	svc := &cartService{
		cartRepo: &mockCartRepository{
			ensureCartFn: func(ctx context.Context, customerID uuid.UUID) (*cartmodels.Cart, error) {
				return &cartmodels.Cart{}, nil
			},
		},
	}

	_, err := svc.GetCart(context.Background(), uuid.New())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestCartServiceGetCart_ReturnsEmptyWhenNotFound(t *testing.T) {
	customerID := uuid.New()
	cartID := uuid.New()
	testCart := &cartmodels.Cart{CustomerID: customerID}
	testCart.ID = cartID

	svc := &cartService{
		cartRepo: &mockCartRepository{
			ensureCartFn: func(ctx context.Context, id uuid.UUID) (*cartmodels.Cart, error) {
				return testCart, nil
			},
			getCartWithItemsByCustomerFn: func(ctx context.Context, id uuid.UUID) (*cartmodels.Cart, error) {
				return nil, gorm.ErrRecordNotFound
			},
		},
	}

	resp, err := svc.GetCart(context.Background(), customerID)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if resp.ID != cartID.String() {
		t.Fatalf("expected cart id %s, got %s", cartID.String(), resp.ID)
	}
	if len(resp.Items) != 0 || resp.TotalAmount != 0 || resp.TotalQuantity != 0 {
		t.Fatalf("expected empty cart payload, got %+v", resp)
	}
}

func TestBuildCartResponse_CalculatesTotals(t *testing.T) {
	svc := &cartService{}
	cartID := uuid.New()
	item1 := cartmodels.CartItem{MenuItemID: ptrUUID(uuid.New()), Quantity: 2, UnitPrice: 10, TotalPrice: 20, ItemName: "A"}
	item2 := cartmodels.CartItem{MenuItemID: ptrUUID(uuid.New()), Quantity: 1, UnitPrice: 15, TotalPrice: 15, ItemName: "B"}
	cart := &cartmodels.Cart{Items: []cartmodels.CartItem{item1, item2}}
	cart.ID = cartID

	resp := svc.buildCartResponse(cart)
	if resp.TotalQuantity != 3 {
		t.Fatalf("expected total quantity 3, got %d", resp.TotalQuantity)
	}
	if resp.TotalAmount != 35 {
		t.Fatalf("expected total amount 35, got %v", resp.TotalAmount)
	}
	if len(resp.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(resp.Items))
	}
}

func TestGetTranslation_Fallbacks(t *testing.T) {
	translations := []menumodels.MenuItemTranslation{
		{Lang: "ar", Field: "name", Value: "اسم"},
		{Lang: "ar", Field: "description", Value: "وصف"},
	}

	name := getTranslation(translations, "name")
	if name != "اسم" {
		t.Fatalf("expected fallback translation, got %q", name)
	}
}

func TestCartServiceBuildSelectionSnapshot_CalculatesAdjustedPriceAndIsStable(t *testing.T) {
	sizeGroupID := uuid.New()
	addonGroupID := uuid.New()
	smallValueID := uuid.New()
	largeValueID := uuid.New()
	addon1ValueID := uuid.New()
	addon2ValueID := uuid.New()

	menuItem := &menumodels.MenuItem{
		BasePrice: 100,
		OptionGroups: []menumodels.MenuItemOptionGroup{
			{
				BaseModel:     cartmodels.Cart{}.BaseModel,
				MenuItemID:    uuid.New(),
				IsRequired:    true,
				MinSelections: 1,
				MaxSelections: func() *int { v := 1; return &v }(),
				SortOrder:     1,
				Translations:  []menumodels.MenuItemOptionGroupTranslation{{Lang: "en", Field: "name", Value: "Size"}},
				Values: []menumodels.MenuItemOptionValue{
					{BaseModel: cartmodels.Cart{}.BaseModel, OptionGroupID: sizeGroupID, PriceAdjustment: 0, IsAvailable: true, SortOrder: 1, Translations: []menumodels.MenuItemOptionValueTranslation{{Lang: "en", Field: "name", Value: "Small"}}},
					{BaseModel: cartmodels.Cart{}.BaseModel, OptionGroupID: sizeGroupID, PriceAdjustment: 10, IsAvailable: true, SortOrder: 2, Translations: []menumodels.MenuItemOptionValueTranslation{{Lang: "en", Field: "name", Value: "Large"}}},
				},
			},
			{
				BaseModel:     cartmodels.Cart{}.BaseModel,
				MenuItemID:    uuid.New(),
				IsRequired:    false,
				MinSelections: 0,
				MaxSelections: func() *int { v := 2; return &v }(),
				SortOrder:     2,
				Translations:  []menumodels.MenuItemOptionGroupTranslation{{Lang: "en", Field: "name", Value: "Add-ons"}},
				Values: []menumodels.MenuItemOptionValue{
					{BaseModel: cartmodels.Cart{}.BaseModel, OptionGroupID: addonGroupID, PriceAdjustment: 3, IsAvailable: true, SortOrder: 1, Translations: []menumodels.MenuItemOptionValueTranslation{{Lang: "en", Field: "name", Value: "Cheese"}}},
					{BaseModel: cartmodels.Cart{}.BaseModel, OptionGroupID: addonGroupID, PriceAdjustment: 2, IsAvailable: true, SortOrder: 2, Translations: []menumodels.MenuItemOptionValueTranslation{{Lang: "en", Field: "name", Value: "Bacon"}}},
				},
			},
		},
	}
	menuItem.OptionGroups[0].ID = sizeGroupID
	menuItem.OptionGroups[1].ID = addonGroupID
	menuItem.OptionGroups[0].Values[0].ID = smallValueID
	menuItem.OptionGroups[0].Values[1].ID = largeValueID
	menuItem.OptionGroups[0].Values[0].OptionGroupID = sizeGroupID
	menuItem.OptionGroups[0].Values[1].OptionGroupID = sizeGroupID
	menuItem.OptionGroups[1].Values[0].ID = addon1ValueID
	menuItem.OptionGroups[1].Values[1].ID = addon2ValueID
	menuItem.OptionGroups[1].Values[0].OptionGroupID = addonGroupID
	menuItem.OptionGroups[1].Values[1].OptionGroupID = addonGroupID

	svc := &cartService{}
	reqA := &cartdto.AddCartItemRequest{
		Variants: []cartdto.SelectedGroupInput{{GroupID: sizeGroupID.String(), ValueIDs: []string{largeValueID.String()}}},
		Options:  []cartdto.SelectedGroupInput{{GroupID: addonGroupID.String(), ValueIDs: []string{addon2ValueID.String(), addon1ValueID.String()}}},
	}
	reqB := &cartdto.AddCartItemRequest{
		Variants: []cartdto.SelectedGroupInput{{GroupID: sizeGroupID.String(), ValueIDs: []string{largeValueID.String()}}},
		Options:  []cartdto.SelectedGroupInput{{GroupID: addonGroupID.String(), ValueIDs: []string{addon1ValueID.String(), addon2ValueID.String()}}},
	}

	rawA, keyA, unitPriceA, err := svc.buildSelectionSnapshot(menuItem, reqA)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	_, keyB, unitPriceB, err := svc.buildSelectionSnapshot(menuItem, reqB)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if unitPriceA != 115 || unitPriceB != 115 {
		t.Fatalf("expected unit price 115, got %v and %v", unitPriceA, unitPriceB)
	}
	if keyA != keyB {
		t.Fatalf("expected stable selection key, got %q and %q", keyA, keyB)
	}

	var snapshot cartdto.SelectionSnapshotResponse
	if err := json.Unmarshal(rawA, &snapshot); err != nil {
		t.Fatalf("expected valid selection snapshot, got %v", err)
	}
	if snapshot.UnitPrice != 115 || len(snapshot.Variants) != 1 || len(snapshot.Options) != 1 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
	if snapshot.Options[0].Values[0].ID != addon1ValueID.String() || snapshot.Options[0].Values[1].ID != addon2ValueID.String() {
		t.Fatalf("expected options to be normalized to menu order, got %+v", snapshot.Options[0].Values)
	}
}
