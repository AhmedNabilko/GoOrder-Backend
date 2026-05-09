package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	orderdto "github.com/robaa12/goorder-backend/internal/modules/order/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	orderrepo "github.com/robaa12/goorder-backend/internal/modules/order/repository"
	"gorm.io/gorm"
)

type mockOrderRepository struct {
	getByIDWithItemsFn func(ctx context.Context, id uuid.UUID) (*ordermodels.Order, error)
	getByCustomerIDFn  func(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir string) ([]ordermodels.Order, int64, error)
	getByStoreIDFn     func(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *orderrepo.StoreOrdersFilter, sortBy, sortDir string) ([]ordermodels.Order, int64, error)
}

func (m *mockOrderRepository) Create(ctx context.Context, order *ordermodels.Order) error {
	return errors.New("not implemented")
}
func (m *mockOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByIDWithItems(ctx context.Context, id uuid.UUID) (*ordermodels.Order, error) {
	if m.getByIDWithItemsFn != nil {
		return m.getByIDWithItemsFn(ctx, id)
	}
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByIDWithStore(ctx context.Context, id uuid.UUID) (*ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByCustomerID(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir string) ([]ordermodels.Order, int64, error) {
	if m.getByCustomerIDFn != nil {
		return m.getByCustomerIDFn(ctx, customerID, page, pageSize, sortBy, sortDir)
	}
	return nil, 0, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByStoreID(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *orderrepo.StoreOrdersFilter, sortBy, sortDir string) ([]ordermodels.Order, int64, error) {
	if m.getByStoreIDFn != nil {
		return m.getByStoreIDFn(ctx, storeID, page, pageSize, filters, sortBy, sortDir)
	}
	return nil, 0, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetByIDsWithStoreCity(ctx context.Context, ids []uuid.UUID) ([]ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) Update(ctx context.Context, order *ordermodels.Order) error {
	return errors.New("not implemented")
}
func (m *mockOrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status ordermodels.OrderStatus) error {
	return errors.New("not implemented")
}
func (m *mockOrderRepository) GetByIdempotencyKey(ctx context.Context, key string) (*ordermodels.Order, error) {
	return nil, errors.New("not implemented")
}
func (m *mockOrderRepository) GetActiveOrderCountByDriverID(ctx context.Context, driverID uuid.UUID) (int64, error) {
	return 0, errors.New("not implemented")
}
func (m *mockOrderRepository) GetActiveOrderCountsByDriverIDs(ctx context.Context, driverIDs []uuid.UUID) ([]orderrepo.DriverOrderCount, error) {
	return nil, errors.New("not implemented")
}

func TestOrderServiceGetCustomerOrders_DefaultPagination(t *testing.T) {
	capturedPage := 0
	capturedPageSize := 0
	svc := &orderService{
		repo: &mockOrderRepository{
			getByCustomerIDFn: func(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir string) ([]ordermodels.Order, int64, error) {
				capturedPage = page
				capturedPageSize = pageSize
				return []ordermodels.Order{{OrderNumber: "ORD-1"}}, 21, nil
			},
		},
	}

	resp, err := svc.GetCustomerOrders(context.Background(), uuid.New(), 0, 0, "", "", "en")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if capturedPage != 1 || capturedPageSize != 20 {
		t.Fatalf("expected defaults page=1 pageSize=20, got page=%d pageSize=%d", capturedPage, capturedPageSize)
	}
	if resp.TotalPages != 2 {
		t.Fatalf("expected total pages 2, got %d", resp.TotalPages)
	}
}

func TestOrderServiceGetOrderByID_NotFound(t *testing.T) {
	svc := &orderService{
		repo: &mockOrderRepository{
			getByIDWithItemsFn: func(ctx context.Context, id uuid.UUID) (*ordermodels.Order, error) {
				return nil, gorm.ErrRecordNotFound
			},
		},
	}

	_, err := svc.GetOrderByID(context.Background(), uuid.New())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestOrderServiceGenerateOrderNumber(t *testing.T) {
	svc := &orderService{}
	number, err := svc.generateOrderNumber()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(number) < 10 || number[:3] != "ORD" {
		t.Fatalf("expected order number starting with ORD, got %q", number)
	}
}

func TestOrderServiceGetStoreOrders_Pagination(t *testing.T) {
	var capturedFilters *orderrepo.StoreOrdersFilter
	svc := &orderService{
		repo: &mockOrderRepository{
			getByStoreIDFn: func(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *orderrepo.StoreOrdersFilter, sortBy, sortDir string) ([]ordermodels.Order, int64, error) {
				capturedFilters = filters
				return []ordermodels.Order{{OrderNumber: "ORD-2"}, {OrderNumber: "ORD-3"}}, 2, nil
			},
		},
	}

	resp, err := svc.GetStoreOrders(context.Background(), uuid.New(), 1, 10, &orderdto.StoreOrdersFilter{
		OrderNumber:   "ORD-2",
		Status:        string(ordermodels.StatusConfirmed),
		PaymentStatus: string(ordermodels.PaymentPaid),
	}, "", "", "en")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(resp.Orders) != 2 {
		t.Fatalf("expected 2 orders, got %d", len(resp.Orders))
	}
	if resp.TotalPages != 1 {
		t.Fatalf("expected 1 page, got %d", resp.TotalPages)
	}
	if capturedFilters == nil || capturedFilters.OrderNumber != "ORD-2" || capturedFilters.Status != string(ordermodels.StatusConfirmed) || capturedFilters.PaymentStatus != string(ordermodels.PaymentPaid) {
		t.Fatalf("expected filters to be forwarded, got %#v", capturedFilters)
	}
	_ = orderdto.PaginatedOrdersResponse{}
}

func TestCollectUsedOfferIDs_DeduplicatesCouponBundleAndDiscount(t *testing.T) {
	couponID := uuid.New()
	bundleID := uuid.New()
	discountID := uuid.New()

	items := []ordermodels.OrderItem{
		{BundleOfferID: &bundleID},
		{BundleOfferID: &bundleID},
		{BundleOfferID: &couponID}, // overlaps coupon id on purpose
	}
	discountOfferIDs := map[uuid.UUID]struct{}{
		discountID: {},
	}

	ids := collectUsedOfferIDs(items, couponID, discountOfferIDs)
	if len(ids) != 3 {
		t.Fatalf("expected 3 unique offer ids, got %d", len(ids))
	}
	if _, ok := ids[couponID]; !ok {
		t.Fatalf("expected coupon id to exist in usage set")
	}
	if _, ok := ids[bundleID]; !ok {
		t.Fatalf("expected bundle id to exist in usage set")
	}
	if _, ok := ids[discountID]; !ok {
		t.Fatalf("expected discount id to exist in usage set")
	}
}
