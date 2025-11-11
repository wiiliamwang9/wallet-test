package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/web3-wallet/wallet-service/internal/model"
)

// TransactionRepository handles database operations for transactions
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository instance
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create creates a new transaction record
// This should only be called within a transaction
func (r *TransactionRepository) Create(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) (*model.Transaction, error) {
	query := `
		INSERT INTO transactions (tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at
	`

	result := &model.Transaction{}
	err := tx.QueryRowContext(ctx, query,
		transaction.TxType,
		transaction.Amount,
		transaction.Currency,
		transaction.FromWalletID,
		transaction.ToWalletID,
		transaction.Status,
		transaction.IdempotencyKey,
		transaction.Metadata,
	).Scan(
		&result.ID,
		&result.TxType,
		&result.Amount,
		&result.Currency,
		&result.FromWalletID,
		&result.ToWalletID,
		&result.Status,
		&result.IdempotencyKey,
		&result.Metadata,
		&result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetByID retrieves a transaction by its ID
func (r *TransactionRepository) GetByID(ctx context.Context, id int64) (*model.Transaction, error) {
	query := `
		SELECT id, tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at
		FROM transactions
		WHERE id = $1
	`

	transaction := &model.Transaction{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transaction.ID,
		&transaction.TxType,
		&transaction.Amount,
		&transaction.Currency,
		&transaction.FromWalletID,
		&transaction.ToWalletID,
		&transaction.Status,
		&transaction.IdempotencyKey,
		&transaction.Metadata,
		&transaction.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrTransactionNotFound
		}
		return nil, err
	}

	return transaction, nil
}

// GetByIdempotencyKey retrieves a transaction by its idempotency key
func (r *TransactionRepository) GetByIdempotencyKey(ctx context.Context, idempotencyKey string) (*model.Transaction, error) {
	query := `
		SELECT id, tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at
		FROM transactions
		WHERE idempotency_key = $1
	`

	transaction := &model.Transaction{}
	err := r.db.QueryRowContext(ctx, query, idempotencyKey).Scan(
		&transaction.ID,
		&transaction.TxType,
		&transaction.Amount,
		&transaction.Currency,
		&transaction.FromWalletID,
		&transaction.ToWalletID,
		&transaction.Status,
		&transaction.IdempotencyKey,
		&transaction.Metadata,
		&transaction.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrTransactionNotFound
		}
		return nil, err
	}

	return transaction, nil
}

// GetByWalletID retrieves all transactions for a specific wallet
func (r *TransactionRepository) GetByWalletID(ctx context.Context, walletID int64, limit, offset int) ([]*model.Transaction, error) {
	query := `
		SELECT id, tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at
		FROM transactions
		WHERE from_wallet_id = $1 OR to_wallet_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, walletID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		transaction := &model.Transaction{}
		err := rows.Scan(
			&transaction.ID,
			&transaction.TxType,
			&transaction.Amount,
			&transaction.Currency,
			&transaction.FromWalletID,
			&transaction.ToWalletID,
			&transaction.Status,
			&transaction.IdempotencyKey,
			&transaction.Metadata,
			&transaction.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

// List retrieves all transactions with pagination
func (r *TransactionRepository) List(ctx context.Context, limit, offset int) ([]*model.Transaction, error) {
	query := `
		SELECT id, tx_type, amount, currency, from_wallet_id, to_wallet_id, status, idempotency_key, metadata, created_at
		FROM transactions
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		transaction := &model.Transaction{}
		err := rows.Scan(
			&transaction.ID,
			&transaction.TxType,
			&transaction.Amount,
			&transaction.Currency,
			&transaction.FromWalletID,
			&transaction.ToWalletID,
			&transaction.Status,
			&transaction.IdempotencyKey,
			&transaction.Metadata,
			&transaction.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}
