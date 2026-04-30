package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/modules/cart/models"
)

type CartRepository interface {
	EnsureCart(ctx context.Context, customerID uuid.UUID) (*models.Cart, error)
	GetCartWithItemsByCustomerID(ctx context.Context, customerID uuid.UUID) (*models.Cart, error)
	GetCartWithItemsAndPromotionsByCustomerID(ctx context.Context, customerID uuid.UUID) (*models.Cart, error)
	GetCartByID(ctx context.Context, id uuid.UUID) (*models.Cart, error)
	GetCartItemByID(ctx context.Context, itemID uuid.UUID) (*models.CartItem, error)
	GetCartItemByCartIDMenuItemIDAndSelectionKey(ctx context.Context, cartID, menuItemID uuid.UUID, selectionKey string) (*models.CartItem, error)
	CreateCartItem(ctx context.Context, item *models.CartItem) error
	UpdateCartItem(ctx context.Context, item *models.CartItem) error
	DeleteCartItem(ctx context.Context, item *models.CartItem) error
	ClearCart(ctx context.Context, cartID uuid.UUID) error
	UpdateCart(ctx context.Context, cart *models.Cart) error
	ClearPromotions(ctx context.Context, cartID uuid.UUID) error
	AddPromotion(ctx context.Context, promo *models.CartAppliedPromotion) error
	DeletePromotion(ctx context.Context, promo *models.CartAppliedPromotion) error
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db: db}
}

func (r *cartRepository) EnsureCart(ctx context.Context, customerID uuid.UUID) (*models.Cart, error) {
	cart := &models.Cart{}
	err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).First(cart).Error
	if err == nil {
		return cart, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cart.CustomerID = customerID
		if err := r.db.WithContext(ctx).Create(cart).Error; err != nil {
			return nil, err
		}
		return cart, nil
	}
	return nil, err
}

func (r *cartRepository) GetCartWithItemsByCustomerID(ctx context.Context, customerID uuid.UUID) (*models.Cart, error) {
	cart := &models.Cart{}
	err := r.db.WithContext(ctx).
		Preload("Items").
		Where("customer_id = ?", customerID).
		First(cart).Error
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (r *cartRepository) GetCartByID(ctx context.Context, id uuid.UUID) (*models.Cart, error) {
	cart := &models.Cart{}
	err := r.db.WithContext(ctx).First(cart, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (r *cartRepository) GetCartItemByID(ctx context.Context, itemID uuid.UUID) (*models.CartItem, error) {
	item := &models.CartItem{}
	err := r.db.WithContext(ctx).First(item, "id = ?", itemID).Error
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *cartRepository) GetCartItemByCartIDMenuItemIDAndSelectionKey(ctx context.Context, cartID, menuItemID uuid.UUID, selectionKey string) (*models.CartItem, error) {
	item := &models.CartItem{}
	err := r.db.WithContext(ctx).
		Unscoped().
		Where("cart_id = ?", cartID).
		Where("menu_item_id = ?", menuItemID).
		Where("selection_key = ?", selectionKey).
		First(item).Error
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *cartRepository) CreateCartItem(ctx context.Context, item *models.CartItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *cartRepository) UpdateCartItem(ctx context.Context, item *models.CartItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *cartRepository) DeleteCartItem(ctx context.Context, item *models.CartItem) error {
	return r.db.WithContext(ctx).Delete(item).Error
}

func (r *cartRepository) ClearCart(ctx context.Context, cartID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		return tx.Model(&models.Cart{}).
			Where("id = ?", cartID).
			Updates(map[string]interface{}{"store_id": nil}).
			Error
	})
}

func (r *cartRepository) UpdateCart(ctx context.Context, cart *models.Cart) error {
	return r.db.WithContext(ctx).Save(cart).Error
}

func (r *cartRepository) GetCartWithItemsAndPromotionsByCustomerID(ctx context.Context, customerID uuid.UUID) (*models.Cart, error) {
	cart := &models.Cart{}
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("AppliedPromotions").
		Where("customer_id = ?", customerID).
		First(cart).Error
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (r *cartRepository) ClearPromotions(ctx context.Context, cartID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("cart_id = ?", cartID).Delete(&models.CartAppliedPromotion{}).Error
}

func (r *cartRepository) AddPromotion(ctx context.Context, promo *models.CartAppliedPromotion) error {
	return r.db.WithContext(ctx).Create(promo).Error
}

func (r *cartRepository) DeletePromotion(ctx context.Context, promo *models.CartAppliedPromotion) error {
	return r.db.WithContext(ctx).Delete(promo).Error
}
