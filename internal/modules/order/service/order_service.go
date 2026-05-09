package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	cartmodels "github.com/robaa12/goorder-backend/internal/modules/cart/models"
	cartrepo "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	driverrepo "github.com/robaa12/goorder-backend/internal/modules/driver/repository"
	notifservice "github.com/robaa12/goorder-backend/internal/modules/notifications/service"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
	offerrepo "github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	offersvc "github.com/robaa12/goorder-backend/internal/modules/offers/service"
	orderdto "github.com/robaa12/goorder-backend/internal/modules/order/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	orderrepo "github.com/robaa12/goorder-backend/internal/modules/order/repository"
	storerepo "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	userrepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	paymob "github.com/robaa12/goorder-backend/internal/pkg/paymob"
	"gorm.io/gorm"

	walletservice "github.com/robaa12/goorder-backend/internal/modules/wallet/service"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

type orderNotificationSender interface {
	NotifyOrderStatus(ctx context.Context, orderID, userID uuid.UUID, status string) error
	SendToUser(ctx context.Context, userID uuid.UUID, title, body string, data map[string]any) error
}

type OrderService interface {
	PlaceOrderFromCart(ctx context.Context, input *orderdto.PlaceOrderFromCartInput, lang string) (*ordermodels.Order, error)
	GetOrderByID(ctx context.Context, orderID uuid.UUID) (*ordermodels.Order, error)
	GetCustomerOrders(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir, lang string) (*orderdto.PaginatedOrdersResponse, error)
	GetStoreOrders(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *orderdto.StoreOrdersFilter, sortBy, sortDir, lang string) (*orderdto.PaginatedOrdersResponse, error)
	UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string) (*ordermodels.Order, error)
	CancelOrder(ctx context.Context, orderID uuid.UUID, reason string) (*ordermodels.Order, error)
	AssignDriver(ctx context.Context, orderID uuid.UUID, driverID uuid.UUID) (*ordermodels.Order, error)
	AutoAssignDrivers(ctx context.Context, orderIDs []uuid.UUID) ([]*ordermodels.Order, error)
	HandlePaymentWebhook(ctx context.Context, payload []byte) error
}

type orderService struct {
	db             *gorm.DB
	repo           orderrepo.OrderRepository
	cartRepo       cartrepo.CartRepository
	userRepo       *userrepo.UserRepository
	storeRepo      storerepo.StoreRepository
	driverRepo     driverrepo.DriverRepository
	paymobSvc      *paymob.PaymobService
	offerSvc       offersvc.OfferService
	offerRepo      offerrepo.OfferRepository
	offerUsageRepo offerrepo.OfferUsageRepository
	notifSvc       orderNotificationSender
	walletSvc      walletservice.WalletService
}

func NewOrderService(db *gorm.DB, repo orderrepo.OrderRepository, cartRepo cartrepo.CartRepository, userRepo *userrepo.UserRepository, storeRepo storerepo.StoreRepository, driverRepo driverrepo.DriverRepository, paymobSvc *paymob.PaymobService, notifSvc *notifservice.NotificationService, walletSvc walletservice.WalletService, offerSvc offersvc.OfferService, offerRepo offerrepo.OfferRepository, offerUsageRepo offerrepo.OfferUsageRepository) OrderService {
	return &orderService{db: db, repo: repo, cartRepo: cartRepo, userRepo: userRepo, storeRepo: storeRepo, driverRepo: driverRepo, paymobSvc: paymobSvc, notifSvc: notifSvc, walletSvc: walletSvc, offerSvc: offerSvc, offerRepo: offerRepo, offerUsageRepo: offerUsageRepo}
}

func (s *orderService) PlaceOrderFromCart(ctx context.Context, input *orderdto.PlaceOrderFromCartInput, lang string) (*ordermodels.Order, error) {
	// cartDiscountAmount := 0.0
	// cartFreeShipping := false

	if input.IdempotencyKey != "" {
		existing, err := s.repo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil && existing != nil {
			return s.repo.GetByIDWithItems(ctx, existing.ID)
		}
	}

	if len(input.CartItems) == 0 {
		cart, err := s.cartRepo.GetCartWithItemsByCustomerID(ctx, input.CustomerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.BadRequest("Cart is empty", nil)
			}
			return nil, apperrors.InternalServerError("Failed to get cart", err)
		}
		if len(cart.Items) == 0 {
			return nil, apperrors.BadRequest("Cart is empty", nil)
		}

		if cart.StoreID == nil {
			return nil, apperrors.BadRequest("No store selected", nil)
		}

		input.StoreID = *cart.StoreID
		input.CartItems = make([]orderdto.CartItemInput, len(cart.Items))
		for i, item := range cart.Items {
			input.CartItems[i] = orderdto.CartItemInput{
				MenuItemID:        item.MenuItemID,
				BundleOfferID:     item.BundleOfferID,
				SelectionSnapshot: item.SelectionSnapshot,
				Quantity:          item.Quantity,
				UnitPrice:         item.UnitPrice,
				TotalPrice:        item.TotalPrice,
				ItemName:          item.ItemName,
				ItemDetails:       item.ItemDetails,
				ImageURL:          item.ImageURL,
			}
		}

		// cartDiscountAmount = cart.DiscountAmount
		// cartFreeShipping = cart.FreeShipping

		// if len(cart.AppliedPromotions) > 0 {
		// 	input.AppliedPromotions = make([]orderdto.AppliedPromotionInput, len(cart.AppliedPromotions))
		// 	for i, promo := range cart.AppliedPromotions {
		// 		input.AppliedPromotions[i] = orderdto.AppliedPromotionInput{
		// 			CampaignID:     promo.CampaignID,
		// 			CampaignType:   promo.CampaignType,
		// 			CampaignName:   promo.CampaignName,
		// 			DiscountAmount: promo.DiscountAmount,
		// 		}
		// 	}
		// }
	}

	orderNumber, err := s.generateOrderNumber()
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to generate order number", err)
	}

	// Validate address belongs to customer
	address, err := s.userRepo.FindAddressByID(input.AddressID)
	if err != nil || address == nil {
		return nil, apperrors.BadRequest("Address not found", nil)
	}
	if address.UserID != input.CustomerID {
		return nil, apperrors.Forbidden("Address does not belong to user", nil)
	}

	// Validate card if provided
	if input.CardID != nil {
		card, err := s.userRepo.FindCardByID(*input.CardID)
		if err != nil || card == nil {
			return nil, apperrors.BadRequest("Card not found", nil)
		}
		if card.UserID != input.CustomerID {
			return nil, apperrors.Forbidden("Card does not belong to user", nil)
		}
	}

	// Get store delivery fee
	deliveryFee := 0.0
	store, err := s.storeRepo.GetByID(ctx, input.StoreID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServerError("Failed to get store", err)
	}
	if store != nil && store.DeliveryFee != nil {
		deliveryFee = *store.DeliveryFee
	}

	// if cartFreeShipping {
	// 	deliveryFee = 0
	// }

	itemsTotal := 0.0
	for _, item := range input.CartItems {
		itemsTotal += item.TotalPrice
	}

	discountAmount := input.DiscountAmount
	var couponOfferID uuid.UUID
	var evaluatedDeliveryFee float64
	var appliedAmount float64
	if input.CouponCode != nil {
		if s.offerSvc == nil {
			return nil, apperrors.InternalServerError("Coupon evaluation service is not configured", nil)
		}
		if input.StoreID == uuid.Nil {
			return nil, apperrors.BadRequest("Coupon requires a valid store", nil)
		}

		couponOfferID, _, evaluatedDeliveryFee, appliedAmount, err = s.offerSvc.EvaluateCoupon(ctx, input.CustomerID, input.StoreID, *input.CouponCode, lang)
		if err != nil {
			return nil, err
		}

		discountAmount = appliedAmount
		deliveryFee = evaluatedDeliveryFee
	}

	totalAmount := itemsTotal + deliveryFee - discountAmount
	if totalAmount < 0 {
		totalAmount = 0
	}

	order := &ordermodels.Order{
		OrderNumber:    orderNumber,
		CustomerID:     input.CustomerID,
		StoreID:        input.StoreID,
		AddressID:      input.AddressID,
		CardID:         input.CardID,
		Status:         ordermodels.StatusPending,
		PaymentStatus:  ordermodels.PaymentPending,
		PaymentMethod:  ordermodels.PaymentMethod(input.PaymentMethod),
		ItemsTotal:     itemsTotal,
		DeliveryFee:    deliveryFee,
		TaxAmount:      0,
		DiscountAmount: discountAmount,
		TotalAmount:    totalAmount,
	}

	if input.DeliveryNotes != nil && *input.DeliveryNotes != "" {
		order.DeliveryNotes = input.DeliveryNotes
	}

	if input.IdempotencyKey != "" {
		order.IdempotencyKey = &input.IdempotencyKey
	}

	orderItems := make([]ordermodels.OrderItem, len(input.CartItems))
	for i, item := range input.CartItems {
		orderItems[i] = ordermodels.OrderItem{
			MenuItemID:        item.MenuItemID,
			BundleOfferID:     item.BundleOfferID,
			SelectionSnapshot: item.SelectionSnapshot,
			Quantity:          item.Quantity,
			UnitPrice:         item.UnitPrice,
			TotalPrice:        item.TotalPrice,
			ItemName:          item.ItemName,
			ItemDetails:       item.ItemDetails,
			ImageURL:          item.ImageURL,
		}
	}
	order.Items = orderItems

	// Process payment if using card
	var paymentRef []byte
	paymentFailed := false
	if input.PaymentMethod == "card" && s.paymobSvc != nil && input.CardID != nil {
		logger.Info("Processing card payment for order")
		address, err := s.userRepo.FindAddressByID(input.AddressID)
		if err == nil && address != nil {
			user, userErr := s.userRepo.FindByID(input.CustomerID)
			phone := "NA"
			if userErr == nil && user != nil && user.Phone != "" {
				phone = user.Phone
			}
			logger.Info("Got address for billing: " + address.Label + ", " + address.City)
			billingData := map[string]string{
				"first_name":   address.Label,
				"last_name":    "NA",
				"email":        "customer@email.com",
				"phone_number": phone,
				"city":         address.City,
				"country":      address.Country,
				"street":       address.AddressLine1,
			}

			paymentInput := paymob.CreateIntentionInput{
				Amount:           order.TotalAmount,
				Currency:         "EGP",
				SpecialReference: orderNumber,
				BillingData:      billingData,
				Items: []paymob.IntentionItemInput{
					{Name: "Order Payment", Description: "Order from GoOrder", Amount: order.TotalAmount, Quantity: 1},
				},
			}

			logger.Info("Creating Paymob intention, amount: " + fmt.Sprintf("%.2f", order.TotalAmount))
			if intention, payErr := s.paymobSvc.CreatePaymentIntention(ctx, paymentInput); payErr == nil && intention != nil {
				logger.Info("Paymob intention created, client: " + intention.Client)
				refBytes, err := json.Marshal(intention)
				if err != nil {
					logger.Error(err, "Failed to marshal Paymob intention")
					paymentFailed = true
				} else {
					paymentRef = refBytes
				}
			} else {
				logger.Error(payErr, "Failed to create Paymob intention")
				paymentFailed = true
			}
		} else {
			logger.Error(err, "Failed to get address for billing")
			paymentFailed = true
		}
	}

	if input.PaymentMethod == "card" && paymentFailed {
		return nil, apperrors.BadRequest("Payment processing failed. Please try again or use cash.", nil)
	}

	order.PaymentRef = paymentRef

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		discountOfferIDs, inferErr := s.inferDiscountOfferIDsForOrderItems(ctx, input.StoreID, order.Items)
		if inferErr != nil {
			return inferErr
		}

		usageOfferIDs := collectUsedOfferIDs(order.Items, couponOfferID, discountOfferIDs)
		for offerID := range usageOfferIDs {
			usage := &offermodels.OfferUsage{
				OfferID: offerID,
				UserID:  input.CustomerID,
				OrderID: order.ID,
				UsedAt:  time.Now().UTC(),
			}
			if err := s.offerUsageRepo.CreateWithTx(ctx, tx, usage); err != nil {
				return err
			}
		}

		cart, err := s.cartRepo.EnsureCart(ctx, input.CustomerID)
		if err == nil && cart.ID != uuid.Nil {
			if err := tx.Where("cart_id = ?", cart.ID).Delete(&cartmodels.CartItem{}).Error; err != nil {
				return err
			}
		}

		if err := s.storeRepo.IncrementTotalOrdersWithTx(ctx, tx, input.StoreID, 1); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, apperrors.InternalServerError("Failed to create order", err)
	}

	return s.repo.GetByIDWithItems(ctx, order.ID)
}

func collectUsedOfferIDs(items []ordermodels.OrderItem, couponOfferID uuid.UUID, discountOfferIDs map[uuid.UUID]struct{}) map[uuid.UUID]struct{} {
	offerIDs := make(map[uuid.UUID]struct{})
	if couponOfferID != uuid.Nil {
		offerIDs[couponOfferID] = struct{}{}
	}
	for offerID := range discountOfferIDs {
		if offerID == uuid.Nil {
			continue
		}
		offerIDs[offerID] = struct{}{}
	}

	for _, item := range items {
		if item.BundleOfferID != nil && *item.BundleOfferID != uuid.Nil {
			offerIDs[*item.BundleOfferID] = struct{}{}
		}
	}

	return offerIDs
}

func (s *orderService) inferDiscountOfferIDsForOrderItems(ctx context.Context, storeID uuid.UUID, items []ordermodels.OrderItem) (map[uuid.UUID]struct{}, error) {
	offerIDs := make(map[uuid.UUID]struct{})
	if s.offerRepo == nil || storeID == uuid.Nil || len(items) == 0 {
		return offerIDs, nil
	}

	menuItemIDs := make([]uuid.UUID, 0)
	seenMenuItems := make(map[uuid.UUID]struct{})
	for _, item := range items {
		if item.MenuItemID == nil || *item.MenuItemID == uuid.Nil {
			continue
		}
		if _, ok := seenMenuItems[*item.MenuItemID]; ok {
			continue
		}
		seenMenuItems[*item.MenuItemID] = struct{}{}
		menuItemIDs = append(menuItemIDs, *item.MenuItemID)
	}

	if len(menuItemIDs) == 0 {
		return offerIDs, nil
	}

	offers, err := s.offerRepo.FindActiveDiscountOffersForMenuItems(ctx, storeID, menuItemIDs)
	if err != nil {
		return nil, err
	}
	if len(offers) == 0 {
		return offerIDs, nil
	}

	offersByMenuItem := make(map[uuid.UUID][]offermodels.Offer)
	for i := range offers {
		for _, product := range offers[i].DiscountProducts {
			offersByMenuItem[product.MenuItemID] = append(offersByMenuItem[product.MenuItemID], offers[i])
		}
	}

	for _, item := range items {
		if item.MenuItemID == nil || *item.MenuItemID == uuid.Nil {
			continue
		}
		candidates := offersByMenuItem[*item.MenuItemID]
		if len(candidates) == 0 {
			continue
		}

		basePrice := resolveOrderItemBasePrice(item)
		bestID := uuid.Nil
		bestPrice := basePrice
		for _, offer := range candidates {
			priceAfter := calculateOfferDiscountedPrice(basePrice, offer)
			if bestID == uuid.Nil || priceAfter < bestPrice {
				bestID = offer.ID
				bestPrice = priceAfter
			}
		}
		if bestID != uuid.Nil {
			offerIDs[bestID] = struct{}{}
		}
	}

	return offerIDs, nil
}

func resolveOrderItemBasePrice(item ordermodels.OrderItem) float64 {
	if len(item.SelectionSnapshot) > 0 {
		var snapshot cartdto.SelectionSnapshotResponse
		if err := json.Unmarshal(item.SelectionSnapshot, &snapshot); err == nil && snapshot.UnitPrice > 0 {
			return snapshot.UnitPrice
		}
	}
	return item.UnitPrice
}

func calculateOfferDiscountedPrice(priceBefore float64, offer offermodels.Offer) float64 {
	if priceBefore < 0 {
		priceBefore = 0
	}

	priceAfter := priceBefore
	switch offer.DiscountType {
	case offermodels.DiscountTypeValue:
		priceAfter = priceBefore - offer.Value
	case offermodels.DiscountTypePercentage:
		priceAfter = priceBefore * (1 - (offer.Value / 100.0))
	case offermodels.DiscountTypeFreeShipping:
		priceAfter = priceBefore
	default:
		priceAfter = priceBefore
	}

	if priceAfter < 0 {
		return 0
	}
	return priceAfter
}

func (s *orderService) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*ordermodels.Order, error) {
	order, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Order not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to get order", err)
	}
	return order, nil
}

func (s *orderService) GetCustomerOrders(ctx context.Context, customerID uuid.UUID, page, pageSize int, sortBy, sortDir, lang string) (*orderdto.PaginatedOrdersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	orders, total, err := s.repo.GetByCustomerID(ctx, customerID, page, pageSize, sortBy, sortDir)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to get orders", err)
	}

	orderResponses := make([]orderdto.OrderListResponse, len(orders))
	for i, order := range orders {
		orderResponses[i] = orderdto.ToOrderListResponse(&order, lang)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &orderdto.PaginatedOrdersResponse{
		Orders:     orderResponses,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (s *orderService) GetStoreOrders(ctx context.Context, storeID uuid.UUID, page, pageSize int, filters *orderdto.StoreOrdersFilter, sortBy, sortDir, lang string) (*orderdto.PaginatedOrdersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	if filters == nil {
		filters = &orderdto.StoreOrdersFilter{}
	}

	orders, total, err := s.repo.GetByStoreID(ctx, storeID, page, pageSize, &orderrepo.StoreOrdersFilter{
		OrderNumber:   filters.OrderNumber,
		Status:        filters.Status,
		PaymentStatus: filters.PaymentStatus,
	}, sortBy, sortDir)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to get orders", err)
	}

	orderResponses := make([]orderdto.OrderListResponse, len(orders))
	for i, order := range orders {
		orderResponses[i] = orderdto.ToOrderListResponse(&order, lang)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &orderdto.PaginatedOrdersResponse{
		Orders:     orderResponses,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string) (*ordermodels.Order, error) {
	order, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Order not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to get order", err)
	}

	if !order.CanUpdateStatus() {
		return nil, apperrors.BadRequest("Order status cannot be changed", nil)
	}

	newStatus := ordermodels.OrderStatus(status)
	validTransitions := map[ordermodels.OrderStatus][]ordermodels.OrderStatus{
		ordermodels.StatusPending:        {ordermodels.StatusConfirmed, ordermodels.StatusCancelled},
		ordermodels.StatusConfirmed:      {ordermodels.StatusPreparing, ordermodels.StatusCancelled},
		ordermodels.StatusPreparing:      {ordermodels.StatusReady, ordermodels.StatusCancelled},
		ordermodels.StatusReady:          {ordermodels.StatusOutForDelivery},
		ordermodels.StatusOutForDelivery: {ordermodels.StatusDelivered},
	}

	allowed, exists := validTransitions[order.Status]
	if !exists {
		return nil, apperrors.BadRequest("Invalid status transition", nil)
	}

	valid := false
	for _, allowedStatus := range allowed {
		if newStatus == allowedStatus {
			valid = true
			break
		}
	}

	if !valid {
		return nil, apperrors.BadRequest("Invalid status transition from current status", nil)
	}

	if newStatus == ordermodels.StatusCancelled {
		now := time.Now()
		order.CancelledAt = &now
		order.CancelReason = nil
		if err := s.repo.Update(ctx, order); err != nil {
			return nil, apperrors.InternalServerError("Failed to cancel order", err)
		}

		// Decrement total orders for the store
		if err := s.storeRepo.IncrementTotalOrders(ctx, order.StoreID, -1); err != nil {
			logger.Error(err, "Failed to decrement store total orders on cancellation")
		}

		updatedOrder, err := s.repo.GetByIDWithItems(ctx, orderID)
		if err != nil {
			return nil, err
		}
		s.notifyOrderStatusUpdates(ctx, updatedOrder)
		return updatedOrder, nil
	}

	if err := s.repo.UpdateStatus(ctx, orderID, newStatus); err != nil {
		return nil, apperrors.InternalServerError("Failed to update order status", err)
	}

	updatedOrder, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	s.notifyOrderStatusUpdates(ctx, updatedOrder)
	return updatedOrder, nil
}

func (s *orderService) CancelOrder(ctx context.Context, orderID uuid.UUID, reason string) (*ordermodels.Order, error) {
	order, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Order not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to get order", err)
	}

	if !order.IsCancellable() {
		return nil, apperrors.BadRequest("Order cannot be cancelled in current status", nil)
	}

	now := time.Now()
	order.Status = ordermodels.StatusCancelled
	order.CancelledAt = &now
	order.CancelReason = &reason

	if err := s.repo.Update(ctx, order); err != nil {
		return nil, apperrors.InternalServerError("Failed to cancel order", err)
	}

	// Decrement total orders for the store
	if err := s.storeRepo.IncrementTotalOrders(ctx, order.StoreID, -1); err != nil {
		logger.Error(err, "Failed to decrement store total orders on cancellation")
	}

	updatedOrder, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	s.notifyOrderStatusUpdates(ctx, updatedOrder)
	return updatedOrder, nil
}

func (s *orderService) generateOrderNumber() (string, error) {
	timestamp := time.Now().Format("20060102150405")
	randBytes := make([]byte, 3)
	if _, err := rand.Read(randBytes); err != nil {
		return "", err
	}
	randHex := hex.EncodeToString(randBytes)
	return "ORD" + timestamp + randHex, nil
}

func (s *orderService) AssignDriver(ctx context.Context, orderID uuid.UUID, driverID uuid.UUID) (*ordermodels.Order, error) {
	order, err := s.repo.GetByIDWithItems(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Order not found", err)
		}
		return nil, apperrors.InternalServerError("Failed to get order", err)
	}

	if order.Status == ordermodels.StatusDelivered || order.Status == ordermodels.StatusCancelled {
		return nil, apperrors.BadRequest("Cannot assign driver to delivered or cancelled order", nil)
	}

	_, err = s.driverRepo.GetByUserID(ctx, driverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.BadRequest("Driver not found", nil)
		}
		return nil, apperrors.InternalServerError("Failed to verify driver", err)
	}

	order.DriverID = &driverID
	if err := s.repo.Update(ctx, order); err != nil {
		return nil, apperrors.InternalServerError("Failed to assign driver", err)
	}

	return s.repo.GetByIDWithItems(ctx, orderID)
}

type driverWithCount struct {
	driverID uuid.UUID
	count    int64
}

func (s *orderService) AutoAssignDrivers(ctx context.Context, orderIDs []uuid.UUID) ([]*ordermodels.Order, error) {
	if len(orderIDs) == 0 {
		return nil, apperrors.BadRequest("No orders provided", nil)
	}

	orders, err := s.repo.GetByIDsWithStoreCity(ctx, orderIDs)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to get orders", err)
	}

	if len(orders) == 0 {
		return nil, apperrors.NotFound("No orders found", nil)
	}

	ordersByCity := make(map[uuid.UUID][]*ordermodels.Order)
	for i := range orders {
		order := &orders[i]
		logger.Info("Checking order: " + order.OrderNumber + " status=" + string(order.Status))
		if order.Status == ordermodels.StatusDelivered || order.Status == ordermodels.StatusCancelled {
			logger.Warn("Order already delivered or cancelled: " + order.OrderNumber)
			continue
		}
		if order.DriverID != nil {
			logger.Warn("Order already has driver: " + order.OrderNumber)
			continue
		}

		store, err := s.storeRepo.GetByID(ctx, order.StoreID)
		if err != nil || store == nil || store.CityID == uuid.Nil {
			logger.Warn("Order store has no city: " + order.OrderNumber)
			continue
		}

		logger.Info("Adding order to city pool: " + order.OrderNumber + " city=" + store.CityID.String())
		ordersByCity[store.CityID] = append(ordersByCity[store.CityID], order)
	}

	if len(ordersByCity) == 0 {
		logger.Warn("No orders in ready status or with valid store cities")
	}

	var assignedOrders []*ordermodels.Order

	for cityID, cityOrders := range ordersByCity {
		logger.Info("Processing city: " + cityID.String() + " with " + fmt.Sprintf("%d", len(cityOrders)) + " orders")
		drivers, err := s.driverRepo.FindAvailableByCity(ctx, cityID)
		if err != nil {
			logger.Error(err, "Error finding drivers by city")
		}
		if len(drivers) == 0 {
			logger.Warn("No available drivers found for city: " + cityID.String())
			continue
		}
		logger.Info("Found " + fmt.Sprintf("%d", len(drivers)) + " available drivers for city: " + cityID.String())

		driverIDs := make([]uuid.UUID, len(drivers))
		for i, d := range drivers {
			driverIDs[i] = d.UserID
		}

		counts, err := s.repo.GetActiveOrderCountsByDriverIDs(ctx, driverIDs)
		if err != nil {
			logger.Error(err, "Failed to get driver order counts")
			continue
		}

		countMap := make(map[uuid.UUID]int64)
		for _, c := range counts {
			countMap[c.DriverID] = c.Count
		}

		driverCounts := make([]driverWithCount, 0, len(drivers))
		for _, driver := range drivers {
			driverCounts = append(driverCounts, driverWithCount{
				driverID: driver.UserID,
				count:    countMap[driver.UserID],
			})
		}

		for _, order := range cityOrders {
			if len(driverCounts) == 0 {
				break
			}

			sort.Slice(driverCounts, func(i, j int) bool {
				if driverCounts[i].count == driverCounts[j].count {
					return driverCounts[i].driverID.String() < driverCounts[j].driverID.String()
				}
				return driverCounts[i].count < driverCounts[j].count
			})

			bestDriver := driverCounts[0]
			order.DriverID = &bestDriver.driverID

			if err := s.repo.Update(ctx, order); err != nil {
				logger.Error(err, "Failed to assign driver to order "+order.OrderNumber)
				continue
			}

			driverCounts[0].count++
			assignedOrders = append(assignedOrders, order)
		}
	}

	if len(assignedOrders) == 0 {
		return nil, apperrors.BadRequest("No orders could be assigned to drivers", nil)
	}

	return assignedOrders, nil
}

type PaymobWebhookPayload struct {
	Type              string `json:"type"`
	ObjID             string `json:"obj_id"`
	OrderID           string `json:"order_id"`
	TransactionUUID   string `json:"transaction_uuid"`
	TransactionID     int    `json:"transaction_id"`
	Amount            int    `json:"amount"`
	Success           bool   `json:"success"`
	IS3DSecure        bool   `json:"is_3d_secure"`
	MerchantOrderID   string `json:"merchant_order_id"`
	MerchantProfileID string `json:"merchant_profile_id"`
	Token             string `json:"token"`
}

func (s *orderService) HandlePaymentWebhook(ctx context.Context, payload []byte) error {
	var webhook PaymobWebhookPayload
	if err := json.Unmarshal(payload, &webhook); err != nil {
		return apperrors.BadRequest("Invalid webhook payload", err)
	}

	if webhook.Type != "transaction" || !webhook.Success {
		return nil
	}

	orderNumber := webhook.MerchantOrderID
	if orderNumber == "" {
		orderNumber = webhook.OrderID
	}

	order, err := s.repo.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Warn("Webhook received for unknown order: " + orderNumber)
			return nil
		}
		return apperrors.InternalServerError("Failed to find order", err)
	}

	order.PaymentStatus = ordermodels.PaymentPaid
	statusChanged := false

	if order.Status == ordermodels.StatusPending {
		order.Status = ordermodels.StatusConfirmed
		statusChanged = true
	}

	if err := s.repo.Update(ctx, order); err != nil {
		return apperrors.InternalServerError("Failed to update payment status", err)
	}

	if statusChanged {
		s.notifyOrderStatusUpdates(ctx, order)
	}

	logger.Info("Payment confirmed for order: " + order.OrderNumber)
	return nil
}

func (s *orderService) notifyOrderStatusUpdates(ctx context.Context, order *ordermodels.Order) {
	if s.notifSvc == nil || order == nil {
		return
	}

	status := string(order.Status)
	if err := s.notifSvc.NotifyOrderStatus(ctx, order.ID, order.CustomerID, status); err != nil {
		logger.Error(err, "Failed to send order status notification to customer")
	}

	if s.storeRepo == nil {
		return
	}

	store, err := s.storeRepo.GetByID(ctx, order.StoreID)
	if err != nil || store == nil {
		if err != nil {
			logger.Error(err, "Failed to load store for owner notification")
		}
		return
	}

	if store.OwnerID == uuid.Nil {
		return
	}

	if err := s.notifSvc.SendToUser(ctx, store.OwnerID, "Order update", "Order #"+order.OrderNumber+" is now "+status, map[string]any{
		"order_id":     order.ID.String(),
		"order_number": order.OrderNumber,
		"status":       status,
	}); err != nil {
		logger.Error(err, "Failed to send order status notification to store owner")
	}
}
