package interfaces

import (
	"context"

	"ewallet-wallet/internal/models"

	"github.com/gin-gonic/gin"
)

type IWalletRepo interface {
	CreateWallet(ctx context.Context, wallet *models.Wallet) error
	GetWalletByUserID(ctx context.Context, userID int) (models.Wallet, error)
	UpdateBalance(ctx context.Context, userID int, amount float64) (models.Wallet, error)
	CreateWalletTransaction(ctx context.Context, walletTransaction *models.WalletTransaction) error
	GetWalletTransactionByReference(ctx context.Context, reference string) (models.WalletTransaction, error)
	GetWalletHistory(ctx context.Context, walletID int, offset int, limit int, transactionType string) ([]models.WalletTransaction, error)
}

type IWalletService interface {
	Create(ctx context.Context, wallet *models.Wallet) error
	GetBalance(ctx context.Context, userID int) (models.BalanceResponse, error)
	CreditBalance(ctx context.Context, userID int, req models.TransactionRequest) (models.BalanceResponse, error)
	DebitBalance(ctx context.Context, userID int, req models.TransactionRequest) (models.BalanceResponse, error)
	GetWalletHistory(ctx context.Context, userID int, param models.WalletHistoryParam) ([]models.WalletTransaction, error)
}

type IWalletHandler interface {
	Create(c *gin.Context)
	GetBalance(c *gin.Context)
	CreditBalance(c *gin.Context)
	DebitBalance(c *gin.Context)
	GetWalletHistory(c *gin.Context)
}
