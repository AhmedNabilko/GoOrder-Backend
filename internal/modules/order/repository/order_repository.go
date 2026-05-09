package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/modules/order/models"
)

type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	GetByIDWithItems(ctx context.Context, id uuid.UUID) (*models.Order, error)
	GetByIDWithStore(ctx context.Context, id uuid.UUID) (*models.Order, error)
	GetByCustomerID(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir string) ([]models.Order, int64, error)
	GetByStoreID(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *StoreOrdersFilter, sortBy, sortDir string) ([]models.Order, int64, error)
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Order, error)
	GetByIDsWithStoreCity(ctx context.Context, ids []uuid.UUID) ([]models.Order, error)
	Update(ctx context.Context, order *models.Order) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.OrderStatus) error
	GetByIdempotencyKey(ctx context.Context, key string) (*models.Order, error)
	GetActiveOrderCountByDriverID(ctx context.Context, driverID uuid.UUID) (int64, error)
	GetActiveOrderCountsByDriverIDs(ctx context.Context, driverIDs []uuid.UUID) ([]DriverOrderCount, error)
}

type orderRepository struct {
	db *gorm.DB
}

type StoreOrdersFilter struct {
	OrderNumber   string
	Status        string
	PaymentStatus string
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *models.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

func (r *orderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Where("order_number = ? AND deleted_at IS NULL", orderNumber).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByIDWithItems(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Preload("Items", "deleted_at IS NULL").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByCustomerID(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir string) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Order{}).
		Where("customer_id = ? AND deleted_at IS NULL", customerID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.
		Preload("Items", "deleted_at IS NULL").
		Preload("Store").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Order(r.orderSortClause(sortBy, sortDir)).
		Offset(offset).
		Limit(pageSize).
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepository) GetByStoreID(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *StoreOrdersFilter, sortBy, sortDir string) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Order{}).
		Where("store_id = ? AND deleted_at IS NULL", storeID)

	if filters != nil {
		if filters.OrderNumber != "" {
			query = query.Where("order_number = ?", filters.OrderNumber)
		}
		if filters.Status != "" {
			query = query.Where("status = ?", filters.Status)
		}
		if filters.PaymentStatus != "" {
			query = query.Where("payment_status = ?", filters.PaymentStatus)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.
		Preload("Items", "deleted_at IS NULL").
		Preload("Store").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Order(r.orderSortClause(sortBy, sortDir)).
		Offset(offset).
		Limit(pageSize).
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepository) orderSortClause(sortBy, sortDir string) string {
	sortField := "created_at"
	dir := "desc"
	if sortBy != "" {
		allowed := map[string]bool{"created_at": true, "order_number": true, "total": true, "status": true}
		if allowed[sortBy] {
			sortField = sortBy
			if sortDir == "asc" || sortDir == "ASC" {
				dir = "asc"
			}
		}
	}
	return sortField + " " + dir
}

func (r *orderRepository) Update(ctx context.Context, order *models.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.OrderStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.Order{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *orderRepository) GetByIdempotencyKey(ctx context.Context, key string) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Preload("Items", "deleted_at IS NULL").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Where("idempotency_key = ? AND deleted_at IS NULL", key).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByIDWithStore(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.WithContext(ctx).
		Preload("Items", "deleted_at IS NULL").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Joins("JOIN stores ON stores.id = orders.store_id").
		Where("orders.id = ? AND orders.deleted_at IS NULL", id).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.WithContext(ctx).
		Where("id IN ? AND deleted_at IS NULL", ids).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) GetActiveOrderCountByDriverID(ctx context.Context, driverID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Order{}).
		Where("driver_id = ? AND status NOT IN ? AND deleted_at IS NULL", driverID, []string{"delivered", "cancelled"}).
		Count(&count).Error
	return count, err
}

type DriverOrderCount struct {
	DriverID uuid.UUID
	Count    int64
}

func (r *orderRepository) GetActiveOrderCountsByDriverIDs(ctx context.Context, driverIDs []uuid.UUID) ([]DriverOrderCount, error) {
	if len(driverIDs) == 0 {
		return nil, nil
	}

	var results []DriverOrderCount
	err := r.db.WithContext(ctx).
		Model(&models.Order{}).
		Select("driver_id as driver_id, COUNT(*) as count").
		Where("driver_id IN ? AND status NOT IN ? AND deleted_at IS NULL", driverIDs, []string{"delivered", "cancelled"}).
		Group("driver_id").
		Find(&results).Error
	return results, err
}

func (r *orderRepository) GetByIDsWithStoreCity(ctx context.Context, ids []uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.WithContext(ctx).
		Preload("Items", "deleted_at IS NULL").
		Preload("Store.Translations", "deleted_at IS NULL").
		Preload("Customer").
		Preload("Address").
		Preload("Driver").
		Joins("JOIN stores ON stores.id = orders.store_id").
		Where("orders.id IN ? AND orders.deleted_at IS NULL", ids).
		Find(&orders).Error
	return orders, err
}
