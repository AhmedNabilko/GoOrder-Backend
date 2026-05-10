package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	storerepo "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	userrepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	walletmodels "github.com/robaa12/goorder-backend/internal/modules/wallet/models"
	walletrepo "github.com/robaa12/goorder-backend/internal/modules/wallet/repository"
)

type WalletService interface {
	DeductForDeliveredOrder(ctx context.Context, order *ordermodels.Order) error
	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*walletmodels.Wallet, error)
	GetWalletByStoreID(ctx context.Context, storeID uuid.UUID) (*walletmodels.Wallet, error)
	GetOrCreateWalletByUserID(ctx context.Context, userID uuid.UUID) (*walletmodels.Wallet, error)
	GetWalletByID(ctx context.Context, id uuid.UUID) (*walletmodels.Wallet, error)
	ListWallets(ctx context.Context, search string, page, pageSize int, sortBy, sortDir string) ([]walletmodels.Wallet, int64, error)
	GetTransactions(ctx context.Context, walletID uuid.UUID, page, pageSize int) ([]walletmodels.WalletTransaction, int64, error)
	CreditWallet(ctx context.Context, walletID uuid.UUID, amount float64, description *string, performedBy uuid.UUID) error
}

type walletService struct {
	db        *gorm.DB
	repo      *walletrepo.WalletRepository
	storeRepo storerepo.StoreRepository
	cityRepo  cityrepo.CityRepository
	userRepo  *userrepo.UserRepository
}

func NewWalletService(db *gorm.DB, repo *walletrepo.WalletRepository, storeRepo storerepo.StoreRepository, cityRepo cityrepo.CityRepository, userRepo *userrepo.UserRepository) WalletService {
	return &walletService{db: db, repo: repo, storeRepo: storeRepo, cityRepo: cityRepo, userRepo: userRepo}
}

func (s *walletService) DeductForDeliveredOrder(ctx context.Context, order *ordermodels.Order) error {
	if order == nil {
		return nil
	}
	store, err := s.storeRepo.GetByID(ctx, order.StoreID)
	if err != nil || store == nil {
		return fmt.Errorf("failed to load store for order: %w", err)
	}
	if store.CityID == uuid.Nil {
		return nil
	}

	city, err := s.cityRepo.GetByID(ctx, store.CityID)
	if err != nil || city == nil {
		return fmt.Errorf("failed to load city for store: %w", err)
	}

	fee := city.ServiceFeeFixed
	if fee <= 0 {
		return nil
	}

	ownerID := store.OwnerID
	if ownerID == uuid.Nil {
		return nil
	}

	wallet, wErr := s.repo.GetByUserID(ctx, ownerID)
	if wErr != nil {
		newW := &walletmodels.Wallet{UserID: ownerID, Balance: 0}
		if err := s.repo.Create(ctx, newW); err != nil {
			return fmt.Errorf("failed to create wallet: %w", err)
		}
		wallet = newW
	}

	desc := fmt.Sprintf("City service fee for order %s", order.OrderNumber)

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := s.repo.UpdateBalanceTx(ctx, tx, wallet.ID, fee, "debit", &desc, &order.ID); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to deduct wallet balance: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit wallet deduction tx: %w", err)
	}

	return nil
}

func (s *walletService) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*walletmodels.Wallet, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *walletService) GetWalletByStoreID(ctx context.Context, storeID uuid.UUID) (*walletmodels.Wallet, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return s.GetOrCreateWalletByUserID(ctx, store.OwnerID)
}

func (s *walletService) GetOrCreateWalletByUserID(ctx context.Context, userID uuid.UUID) (*walletmodels.Wallet, error) {
	w, err := s.repo.GetByUserID(ctx, userID)
	if err == nil {
		return w, nil
	}
	if err != nil && err == gorm.ErrRecordNotFound {
		newW := &walletmodels.Wallet{UserID: userID, Balance: 0}
		if err := s.repo.Create(ctx, newW); err != nil {
			return nil, err
		}
		return newW, nil
	}
	return nil, err
}

func (s *walletService) GetWalletByID(ctx context.Context, id uuid.UUID) (*walletmodels.Wallet, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *walletService) ListWallets(ctx context.Context, search string, page, pageSize int, sortBy, sortDir string) ([]walletmodels.Wallet, int64, error) {
	return s.repo.List(ctx, search, page, pageSize, sortBy, sortDir)
}

func (s *walletService) GetTransactions(ctx context.Context, walletID uuid.UUID, page, pageSize int) ([]walletmodels.WalletTransaction, int64, error) {
	return s.repo.GetTransactions(ctx, walletID, page, pageSize)
}

func (s *walletService) CreditWallet(ctx context.Context, walletID uuid.UUID, amount float64, description *string, performedBy uuid.UUID) error {
	if amount <= 0 {
		return nil
	}

	wallet, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		return err
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := s.repo.UpdateBalanceTx(ctx, tx, wallet.ID, amount, "credit", description, nil); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
