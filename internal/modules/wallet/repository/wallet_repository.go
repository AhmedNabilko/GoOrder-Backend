package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/robaa12/goorder-backend/internal/modules/wallet/models"
)

type WalletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	var w models.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *WalletRepository) Create(ctx context.Context, w *models.Wallet) error {
	return r.db.WithContext(ctx).Create(w).Error
}

// UpdateBalanceTx updates wallet balance and creates a transaction inside provided tx.
func (r *WalletRepository) UpdateBalanceTx(ctx context.Context, tx *gorm.DB, walletID uuid.UUID, amount float64, txType string, description *string, orderID *uuid.UUID) error {
	var wallet models.Wallet
	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", walletID).First(&wallet).Error; err != nil {
		return err
	}

	if txType == "debit" {
		wallet.Balance = wallet.Balance - amount
	} else {
		wallet.Balance = wallet.Balance + amount
	}

	wt := models.WalletTransaction{
		WalletID:        wallet.ID,
		TransactionType: txType,
		Amount:          amount,
		BalanceAfter:    wallet.Balance,
		Description:     description,
		OrderID:         orderID,
	}

	if err := tx.WithContext(ctx).Save(&wallet).Error; err != nil {
		return err
	}
	if err := tx.WithContext(ctx).Create(&wt).Error; err != nil {
		return err
	}
	return nil
}

func (r *WalletRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Wallet, error) {
	var w models.Wallet
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *WalletRepository) List(ctx context.Context, search string, page, pageSize int, sortBy, sortDir string) ([]models.Wallet, int64, error) {
	var wallets []models.Wallet
	var total int64

	q := r.db.WithContext(ctx).Model(&models.Wallet{})
	if search != "" {
		q = q.Joins("LEFT JOIN users ON users.id = wallets.user_id").Where("wallets.id::text = ? OR wallets.user_id::text = ? OR users.email ILIKE ?", search, search, "%"+search+"%")
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// Apply sorting
	sortField := "created_at"
	sortOrder := "desc"
	if sortBy != "" {
		allowed := map[string]bool{"created_at": true, "balance": true, "user_id": true}
		if allowed[sortBy] {
			sortField = sortBy
			if sortDir == "asc" || sortDir == "ASC" {
				sortOrder = "asc"
			}
		}
	}
	if err := q.Order(sortField + " " + sortOrder).Limit(pageSize).Offset(offset).Find(&wallets).Error; err != nil {
		return nil, 0, err
	}

	return wallets, total, nil
}

func (r *WalletRepository) GetTransactions(ctx context.Context, walletID uuid.UUID, page, pageSize int) ([]models.WalletTransaction, int64, error) {
	var txs []models.WalletTransaction
	var total int64
	q := r.db.WithContext(ctx).Model(&models.WalletTransaction{}).Where("wallet_id = ?", walletID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	if err := q.Order("created_at desc").Limit(pageSize).Offset(offset).Find(&txs).Error; err != nil {
		return nil, 0, err
	}
	return txs, total, nil
}
