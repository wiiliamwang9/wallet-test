package model

import "time"

// Wallet represents a wallet in the system
// Balance is stored as the smallest currency unit (e.g., cents for USD)
type Wallet struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Currency  string    `json:"currency" db:"currency"`
	Balance   int64     `json:"balance" db:"balance"` // Stored in smallest unit (e.g., cents)
	Version   int64     `json:"version" db:"version"` // For optimistic locking
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreateWalletRequest represents the request body for creating a new wallet
type CreateWalletRequest struct {
	UserID   int64  `json:"user_id"`
	Currency string `json:"currency"`
}

// Validate checks if the create wallet request is valid
func (r *CreateWalletRequest) Validate() error {
	if r.UserID <= 0 {
		return ErrInvalidUserID
	}
	if r.Currency == "" {
		return ErrInvalidCurrency
	}
	return nil
}

// DepositRequest represents the request body for depositing funds
type DepositRequest struct {
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Validate checks if the deposit request is valid
func (r *DepositRequest) Validate() error {
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.IdempotencyKey == "" {
		return ErrMissingIdempotencyKey
	}
	return nil
}

// WithdrawRequest represents the request body for withdrawing funds
type WithdrawRequest struct {
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Validate checks if the withdraw request is valid
func (r *WithdrawRequest) Validate() error {
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.IdempotencyKey == "" {
		return ErrMissingIdempotencyKey
	}
	return nil
}
