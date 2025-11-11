package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/web3-wallet/wallet-service/internal/model"
)

// WalletRepository handles database operations for wallets
type WalletRepository struct {
	db *sql.DB
}

// NewWalletRepository creates a new wallet repository instance
func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// Create creates a new wallet in the database
func (r *WalletRepository) Create(ctx context.Context, userID int64, currency string) (*model.Wallet, error) {
	query := `
		INSERT INTO wallets (user_id, currency, balance, version, created_at, updated_at)
		VALUES ($1, $2, 0, 0, NOW(), NOW())
		RETURNING id, user_id, currency, balance, version, created_at, updated_at
	`

	wallet := &model.Wallet{}
	err := r.db.QueryRowContext(ctx, query, userID, currency).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Currency,
		&wallet.Balance,
		&wallet.Version,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return wallet, nil
}

// GetByID retrieves a wallet by its ID
func (r *WalletRepository) GetByID(ctx context.Context, id int64) (*model.Wallet, error) {
	query := `
		SELECT id, user_id, currency, balance, version, created_at, updated_at
		FROM wallets
		WHERE id = $1
	`

	wallet := &model.Wallet{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Currency,
		&wallet.Balance,
		&wallet.Version,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrWalletNotFound
		}
		return nil, err
	}

	return wallet, nil
}

// GetByIDForUpdate retrieves a wallet by its ID with row-level lock (FOR UPDATE)
// This is used in transactions to ensure consistency
func (r *WalletRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64) (*model.Wallet, error) {
	query := `
		SELECT id, user_id, currency, balance, version, created_at, updated_at
		FROM wallets
		WHERE id = $1
		FOR UPDATE
	`

	wallet := &model.Wallet{}
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Currency,
		&wallet.Balance,
		&wallet.Version,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrWalletNotFound
		}
		return nil, err
	}

	return wallet, nil
}

// UpdateBalance updates the wallet balance
// This should only be called within a transaction
func (r *WalletRepository) UpdateBalance(ctx context.Context, tx *sql.Tx, id int64, newBalance int64) error {
	query := `
		UPDATE wallets
		SET balance = $1, version = version + 1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := tx.ExecContext(ctx, query, newBalance, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return model.ErrWalletNotFound
	}

	return nil
}

// GetByUserID retrieves all wallets belonging to a user
func (r *WalletRepository) GetByUserID(ctx context.Context, userID int64) ([]*model.Wallet, error) {
	query := `
		SELECT id, user_id, currency, balance, version, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wallets []*model.Wallet
	for rows.Next() {
		wallet := &model.Wallet{}
		err := rows.Scan(
			&wallet.ID,
			&wallet.UserID,
			&wallet.Currency,
			&wallet.Balance,
			&wallet.Version,
			&wallet.CreatedAt,
			&wallet.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		wallets = append(wallets, wallet)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return wallets, nil
}
