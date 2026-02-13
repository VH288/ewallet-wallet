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

func (s *WalletService) GetBalance(ctx context.Context, userID int) (models.BalanceResponse, error) {
	var resp models.BalanceResponse

	wallet, err := s.WalletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return resp, fmt.Errorf("failed to get wallet: %v", err)
	}

	resp.Balance = wallet.Balance

	return resp, nil
}

func (s *WalletService) CreditBalance(ctx context.Context, userID int, req models.TransactionRequest) (models.BalanceResponse, error) {
	var resp models.BalanceResponse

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

func (s *WalletService) DebitBalance(ctx context.Context, userID int, req models.TransactionRequest) (models.BalanceResponse, error) {
	var resp models.BalanceResponse

	history, err := s.WalletRepo.GetWalletTransactionByReference(ctx, req.Reference)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return resp, fmt.Errorf("failed to check reference: %v", err)
		}
	}
	if history.ID > 0 {
		return resp, fmt.Errorf("reference is duplicated")
	}

	if req.Amount < 1 {
		return resp, fmt.Errorf("invalid amount")
	}

	wallet, err := s.WalletRepo.UpdateBalance(ctx, userID, -req.Amount)
	if err != nil {
		return resp, fmt.Errorf("failed, to update balance: %v", err)
	}

	walletTransaction := &models.WalletTransaction{
		WalletID:              wallet.ID,
		Amount:                req.Amount,
		Reference:             req.Reference,
		WalletTransactionType: "DEBIT",
	}

	err = s.WalletRepo.CreateWalletTransaction(ctx, walletTransaction)
	if err != nil {
		return resp, fmt.Errorf("failed to insert wallet transaction: %v", err)
	}

	resp.Balance = wallet.Balance - req.Amount

	return resp, nil
}

func (s *WalletService) GetWalletHistory(ctx context.Context, userID int, param models.WalletHistoryParam) ([]models.WalletTransaction, error) {
	var resp []models.WalletTransaction

	wallet, err := s.WalletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return resp, fmt.Errorf("failed to get wallet: %v", err)
	}

	offset := (param.Page - 1) * param.Limit
	resp, err = s.WalletRepo.GetWalletHistory(ctx, wallet.ID, offset, param.Limit, param.WalletTransactionType)
	if err != nil {
		return resp, fmt.Errorf("failed to get wallet history: %v", err)
	}

	return resp, nil
}
