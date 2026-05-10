package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	walletdto "github.com/robaa12/goorder-backend/internal/modules/wallet/dto"
	walletmodels "github.com/robaa12/goorder-backend/internal/modules/wallet/models"
	walletsvc "github.com/robaa12/goorder-backend/internal/modules/wallet/service"
)

type WalletHandler struct {
	svc walletsvc.WalletService
}

func NewWalletHandler(svc walletsvc.WalletService) *WalletHandler {
	return &WalletHandler{svc: svc}
}

// GetMyWallet godoc
// @Summary Get my wallet
// @Description Returns the authenticated user's wallet and recent transactions
// @Tags wallets
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} responses.Response
// @Router /api/v1/stores/my-wallet [get]
func (h *WalletHandler) GetMyWallet(c *fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	w, err := h.svc.GetOrCreateWalletByUserID(c.UserContext(), userID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get or create wallet", err))
	}
	// get first page of transactions
	txs, _, err := h.svc.GetTransactions(c.UserContext(), w.ID, 1, 20)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			txs = []walletmodels.WalletTransaction{}
		} else {
			return responses.Error(c, apperrors.InternalServerError("Failed to get transactions", err))
		}
	}

	res := map[string]interface{}{
		"wallet": walletdto.ToWalletResponse(w),
		"transactions": func() []walletdto.WalletTransactionResponse {
			out := make([]walletdto.WalletTransactionResponse, 0, len(txs))
			for _, t := range txs {
				out = append(out, *walletdto.ToWalletTransactionResponse(&t))
			}
			return out
		}(),
	}
	return responses.OK(c, "Wallet retrieved", res)
}

// Admin: List wallets
// @Summary List wallets (admin)
// @Description List wallets with optional search and pagination
// @Tags wallets
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param search query string false "Search wallet id, user id or user email"
// @Success 200 {object} responses.Response
// @Router /api/v1/admin/wallets [get]
func (h *WalletHandler) AdminListWallets(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	search := c.Query("search", "")
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	wallets, total, err := h.svc.ListWallets(c.UserContext(), search, page, pageSize, sortBy, sortDir)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list wallets", err))
	}

	items := make([]walletdto.WalletResponse, 0, len(wallets))
	for _, w := range wallets {
		items = append(items, *walletdto.ToWalletResponse(&w))
	}

	return responses.OK(c, "Wallets retrieved", map[string]interface{}{"items": items, "total": total, "page": page, "page_size": pageSize})
}

// Admin: Get wallet by store ID
// @Summary Get wallet by store ID (admin)
// @Tags wallets
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param store_id path string true "Store ID"
// @Success 200 {object} responses.Response
// @Router /api/v1/admin/stores/{store_id}/wallet [get]
func (h *WalletHandler) AdminGetWalletByStoreID(c *fiber.Ctx) error {
	storeIDStr := c.Params("store_id")
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid store id", err))
	}

	w, err := h.svc.GetWalletByStoreID(c.UserContext(), storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return responses.Error(c, apperrors.NotFound("Wallet not found", err))
		}
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get wallet", err))
	}

	return responses.OK(c, "Wallet retrieved", walletdto.ToWalletResponse(w))
}

// Admin: Get wallet by ID
// @Summary Get wallet by ID (admin)
// @Tags wallets
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Wallet ID"
// @Success 200 {object} responses.Response
// @Router /api/v1/admin/wallets/{id} [get]
func (h *WalletHandler) AdminGetWalletByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid wallet id", err))
	}
	w, err := h.svc.GetWalletByID(c.UserContext(), id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return responses.Error(c, apperrors.NotFound("Wallet not found", err))
		}
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get wallet", err))
	}
	return responses.OK(c, "Wallet retrieved", walletdto.ToWalletResponse(w))
}

// Admin: Credit wallet (pay)
// @Summary Credit wallet (admin)
// @Tags wallets
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Wallet ID"
// @Param body body walletdto.CreditRequest true "Credit payload"
// @Success 200 {object} responses.Response
// @Router /api/v1/admin/wallets/{id}/credit [post]
func (h *WalletHandler) AdminCreditWallet(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid wallet id", err))
	}
	var req walletdto.CreditRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid payload", err))
	}

	actorID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*apperrors.AppError))
	}

	desc := req.Description
	if desc == "" {
		d := "Admin credit"
		desc = d
	}

	if err := h.svc.CreditWallet(c.UserContext(), id, req.Amount, &desc, actorID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to credit wallet", err))
	}
	return responses.OK(c, "Wallet credited", nil)
}
