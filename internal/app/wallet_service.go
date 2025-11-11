package app

import (
	"context"
	"database/sql"

	"github.com/web3-wallet/wallet-service/internal/model"
	"github.com/web3-wallet/wallet-service/internal/repository"
)

// WalletService handles business logic for wallet operations
type WalletService struct {
	db         *sql.DB
	walletRepo *repository.WalletRepository
	txRepo     *repository.TransactionRepository
}

// NewWalletService creates a new wallet service instance
func NewWalletService(db *sql.DB, walletRepo *repository.WalletRepository, txRepo *repository.TransactionRepository) *WalletService {
	return &WalletService{
		db:         db,
		walletRepo: walletRepo,
		txRepo:     txRepo,
	}
}

// CreateWallet creates a new wallet for a user
func (s *WalletService) CreateWallet(ctx context.Context, userID int64, currency string) (*model.Wallet, error) {
	if userID <= 0 {
		return nil, model.ErrInvalidUserID
	}
	if currency == "" {
		return nil, model.ErrInvalidCurrency
	}

	wallet, err := s.walletRepo.Create(ctx, userID, currency)
	if err != nil {
		return nil, err
	}

	return wallet, nil
}

// GetWallet retrieves a wallet by ID
func (s *WalletService) GetWallet(ctx context.Context, id int64) (*model.Wallet, error) {
	if id <= 0 {
		return nil, model.ErrInvalidWalletID
	}

	wallet, err := s.walletRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return wallet, nil
}

// GetWalletsByUserID retrieves all wallets for a user
func (s *WalletService) GetWalletsByUserID(ctx context.Context, userID int64) ([]*model.Wallet, error) {
	if userID <= 0 {
		return nil, model.ErrInvalidUserID
	}

	wallets, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return wallets, nil
}

// Deposit adds funds to a wallet
// This operation is idempotent using the idempotency_key
func (s *WalletService) Deposit(ctx context.Context, walletID int64, amount int64, idempotencyKey string) (*model.Transaction, error) {
	if walletID <= 0 {
		return nil, model.ErrInvalidWalletID
	}
	if amount <= 0 {
		return nil, model.ErrInvalidAmount
	}
	if idempotencyKey == "" {
		return nil, model.ErrMissingIdempotencyKey
	}

	// Check if transaction with this idempotency key already exists
	existingTx, err := s.txRepo.GetByIdempotencyKey(ctx, idempotencyKey)
	if err == nil && existingTx != nil {
		// Transaction already processed, return the existing one
		return existingTx, nil
	}

	// Start a database transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Lock the wallet for update
	wallet, err := s.walletRepo.GetByIDForUpdate(ctx, tx, walletID)
	if err != nil {
		return nil, err
	}

	// Update the wallet balance
	newBalance := wallet.Balance + amount
	err = s.walletRepo.UpdateBalance(ctx, tx, walletID, newBalance)
	if err != nil {
		return nil, err
	}

	// Create transaction record
	toWalletID := sql.NullInt64{Int64: walletID, Valid: true}
	transaction := &model.Transaction{
		TxType:         model.TransactionTypeDeposit,
		Amount:         amount,
		Currency:       wallet.Currency,
		ToWalletID:     toWalletID,
		Status:         model.TransactionStatusCompleted,
		IdempotencyKey: idempotencyKey,
	}

	result, err := s.txRepo.Create(ctx, tx, transaction)
	if err != nil {
		return nil, err
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}

// Withdraw removes funds from a wallet
// This operation is idempotent using the idempotency_key
func (s *WalletService) Withdraw(ctx context.Context, walletID int64, amount int64, idempotencyKey string) (*model.Transaction, error) {
	if walletID <= 0 {
		return nil, model.ErrInvalidWalletID
	}
	if amount <= 0 {
		return nil, model.ErrInvalidAmount
	}
	if idempotencyKey == "" {
		return nil, model.ErrMissingIdempotencyKey
	}

	// Check if transaction with this idempotency key already exists
	existingTx, err := s.txRepo.GetByIdempotencyKey(ctx, idempotencyKey)
	if err == nil && existingTx != nil {
		// Transaction already processed, return the existing one
		return existingTx, nil
	}

	// Start a database transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Lock the wallet for update
	wallet, err := s.walletRepo.GetByIDForUpdate(ctx, tx, walletID)
	if err != nil {
		return nil, err
	}

	// Check if wallet has sufficient funds
	if wallet.Balance < amount {
		return nil, model.ErrInsufficientFund
	}

	// Update the wallet balance
	newBalance := wallet.Balance - amount
	err = s.walletRepo.UpdateBalance(ctx, tx, walletID, newBalance)
	if err != nil {
		return nil, err
	}

	// Create transaction record
	fromWalletID := sql.NullInt64{Int64: walletID, Valid: true}
	transaction := &model.Transaction{
		TxType:         model.TransactionTypeWithdraw,
		Amount:         amount,
		Currency:       wallet.Currency,
		FromWalletID:   fromWalletID,
		Status:         model.TransactionStatusCompleted,
		IdempotencyKey: idempotencyKey,
	}

	result, err := s.txRepo.Create(ctx, tx, transaction)
	if err != nil {
		return nil, err
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}
