package model

import (
	"database/sql"
	"time"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeDeposit  TransactionType = "deposit"
	TransactionTypeWithdraw TransactionType = "withdraw"
	TransactionTypeTransfer TransactionType = "transfer"
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

// Transaction represents a transaction record in the system
// This table serves as an immutable audit log
type Transaction struct {
	ID             int64             `json:"id" db:"id"`
	TxType         TransactionType   `json:"tx_type" db:"tx_type"`
	Amount         int64             `json:"amount" db:"amount"` // In smallest currency unit
	Currency       string            `json:"currency" db:"currency"`
	FromWalletID   sql.NullInt64     `json:"from_wallet_id,omitempty" db:"from_wallet_id"`
	ToWalletID     sql.NullInt64     `json:"to_wallet_id,omitempty" db:"to_wallet_id"`
	Status         TransactionStatus `json:"status" db:"status"`
	IdempotencyKey string            `json:"idempotency_key" db:"idempotency_key"`
	Metadata       sql.NullString    `json:"metadata,omitempty" db:"metadata"` // JSON string for additional info
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
}

// TransferRequest represents the request body for transferring funds between wallets
type TransferRequest struct {
	FromWalletID   int64  `json:"from_wallet_id"`
	ToWalletID     int64  `json:"to_wallet_id"`
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Validate checks if the transfer request is valid
func (r *TransferRequest) Validate() error {
	if r.FromWalletID <= 0 {
		return ErrInvalidWalletID
	}
	if r.ToWalletID <= 0 {
		return ErrInvalidWalletID
	}
	if r.FromWalletID == r.ToWalletID {
		return ErrSameWallet
	}
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.IdempotencyKey == "" {
		return ErrMissingIdempotencyKey
	}
	return nil
}
