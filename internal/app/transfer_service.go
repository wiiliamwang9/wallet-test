package app

import (
	"context"
	"database/sql"

	"github.com/web3-wallet/wallet-service/internal/model"
	"github.com/web3-wallet/wallet-service/internal/repository"
)

// TransferService handles business logic for transfer operations
type TransferService struct {
	db         *sql.DB
	walletRepo *repository.WalletRepository
	txRepo     *repository.TransactionRepository
}

// NewTransferService creates a new transfer service instance
func NewTransferService(db *sql.DB, walletRepo *repository.WalletRepository, txRepo *repository.TransactionRepository) *TransferService {
	return &TransferService{
		db:         db,
		walletRepo: walletRepo,
		txRepo:     txRepo,
	}
}

// Transfer transfers funds from one wallet to another
// This operation is idempotent using the idempotency_key
// Wallets are locked in ascending order by ID to prevent deadlocks
func (s *TransferService) Transfer(ctx context.Context, fromWalletID, toWalletID, amount int64, idempotencyKey string) (*model.Transaction, error) {
	if fromWalletID <= 0 || toWalletID <= 0 {
		return nil, model.ErrInvalidWalletID
	}
	if fromWalletID == toWalletID {
		return nil, model.ErrSameWallet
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

	// Lock wallets in ascending order by ID to prevent deadlocks
	var fromWallet, toWallet *model.Wallet
	if fromWalletID < toWalletID {
		fromWallet, err = s.walletRepo.GetByIDForUpdate(ctx, tx, fromWalletID)
		if err != nil {
			return nil, err
		}
		toWallet, err = s.walletRepo.GetByIDForUpdate(ctx, tx, toWalletID)
		if err != nil {
			return nil, err
		}
	} else {
		toWallet, err = s.walletRepo.GetByIDForUpdate(ctx, tx, toWalletID)
		if err != nil {
			return nil, err
		}
		fromWallet, err = s.walletRepo.GetByIDForUpdate(ctx, tx, fromWalletID)
		if err != nil {
			return nil, err
		}
	}

	// Check if wallets have the same currency
	if fromWallet.Currency != toWallet.Currency {
		return nil, model.ErrInvalidCurrency
	}

	// Check if source wallet has sufficient funds
	if fromWallet.Balance < amount {
		return nil, model.ErrInsufficientFund
	}

	// Update both wallet balances
	err = s.walletRepo.UpdateBalance(ctx, tx, fromWalletID, fromWallet.Balance-amount)
	if err != nil {
		return nil, err
	}

	err = s.walletRepo.UpdateBalance(ctx, tx, toWalletID, toWallet.Balance+amount)
	if err != nil {
		return nil, err
	}

	// Create transaction record
	fromWalletIDNull := sql.NullInt64{Int64: fromWalletID, Valid: true}
	toWalletIDNull := sql.NullInt64{Int64: toWalletID, Valid: true}
	transaction := &model.Transaction{
		TxType:         model.TransactionTypeTransfer,
		Amount:         amount,
		Currency:       fromWallet.Currency,
		FromWalletID:   fromWalletIDNull,
		ToWalletID:     toWalletIDNull,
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

// GetTransactionByID retrieves a transaction by ID
func (s *TransferService) GetTransactionByID(ctx context.Context, id int64) (*model.Transaction, error) {
	if id <= 0 {
		return nil, model.ErrTransactionNotFound
	}

	transaction, err := s.txRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

// GetTransactionsByWalletID retrieves all transactions for a wallet
func (s *TransferService) GetTransactionsByWalletID(ctx context.Context, walletID int64, limit, offset int) ([]*model.Transaction, error) {
	if walletID <= 0 {
		return nil, model.ErrInvalidWalletID
	}

	transactions, err := s.txRepo.GetByWalletID(ctx, walletID, limit, offset)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

// ListTransactions retrieves all transactions with pagination
func (s *TransferService) ListTransactions(ctx context.Context, limit, offset int) ([]*model.Transaction, error) {
	transactions, err := s.txRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}
