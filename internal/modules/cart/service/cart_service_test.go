package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"gorm.io/gorm"
)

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

func (m *mockCartRepository) GetCartItemByCartIDAndMenuItemID(ctx context.Context, cartID, menuItemID uuid.UUID) (*cartmodels.CartItem, error) {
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
	item1 := cartmodels.CartItem{MenuItemID: uuid.New(), Quantity: 2, UnitPrice: 10, TotalPrice: 20, ItemName: "A"}
	item2 := cartmodels.CartItem{MenuItemID: uuid.New(), Quantity: 1, UnitPrice: 15, TotalPrice: 15, ItemName: "B"}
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
