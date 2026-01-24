package services

import (
	"context"
	"fmt"

	"ewallet-wallet/internal/interfaces"
	"ewallet-wallet/internal/models"

	"gorm.io/gorm"
)

type WalletService struct {
	WalletRepo interfaces.IWalletRepo
}

func (s *WalletService) Create(ctx context.Context, wallet *models.Wallet) error {
	return s.WalletRepo.CreateWallet(ctx, wallet)
}

func (s *WalletService) CreditBalance(ctx context.Context, userID int, req models.TransactionRequest) (models.TransactionResponse, error) {
	var resp models.TransactionResponse

	history, err := s.WalletRepo.GetWalletTransactionByReference(ctx, req.Reference)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return resp, fmt.Errorf("failed to check reference: %v", err)
		}
	}
	if history.ID > 0 {
		return resp, fmt.Errorf("reference is duplicated")
	}

	wallet, err := s.WalletRepo.UpdateBalance(ctx, userID, req.Amount)
	if err != nil {
		return resp, fmt.Errorf("failed, to update balance: %v", err)
	}

	walletTransaction := &models.WalletTransaction{
		WalletID:              wallet.ID,
		Amount:                req.Amount,
		Reference:             req.Reference,
		WalletTransactionType: "CREDIT",
	}

	err = s.WalletRepo.CreateWalletTransaction(ctx, walletTransaction)
	if err != nil {
		return resp, fmt.Errorf("failed to insert wallet transaction: %v", err)
	}

	resp.Balance = wallet.Balance + req.Amount

	return resp, nil
}
