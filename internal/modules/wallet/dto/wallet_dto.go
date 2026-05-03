package walletdto

import (
	"github.com/google/uuid"
	walletmodels "github.com/robaa12/goorder-backend/internal/modules/wallet/models"
)

type CreditRequest struct {
	Amount      float64 `json:"amount" validate:"required,gt=0" example:"100.50"`
	Description string  `json:"description" example:"Manual payout"`
}

type WalletResponse struct {
	ID      uuid.UUID `json:"id"`
	UserID  uuid.UUID `json:"user_id"`
	Balance float64   `json:"balance"`
}

type WalletTransactionResponse struct {
	ID              uuid.UUID  `json:"id"`
	TransactionType string     `json:"transaction_type"`
	Amount          float64    `json:"amount"`
	BalanceAfter    float64    `json:"balance_after"`
	Description     *string    `json:"description"`
	OrderID         *uuid.UUID `json:"order_id"`
	CreatedAt       string     `json:"created_at"`
}

func ToWalletResponse(w *walletmodels.Wallet) *WalletResponse {
	if w == nil {
		return nil
	}
	return &WalletResponse{ID: w.ID, UserID: w.UserID, Balance: w.Balance}
}

func ToWalletTransactionResponse(t *walletmodels.WalletTransaction) *WalletTransactionResponse {
	if t == nil {
		return nil
	}
	return &WalletTransactionResponse{
		ID:              t.ID,
		TransactionType: t.TransactionType,
		Amount:          t.Amount,
		BalanceAfter:    t.BalanceAfter,
		Description:     t.Description,
		OrderID:         t.OrderID,
		CreatedAt:       t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
