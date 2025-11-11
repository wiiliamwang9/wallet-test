package model

import "errors"

// Common errors used throughout the application
var (
	// User errors
	ErrInvalidUsername = errors.New("invalid username")
	ErrUserNotFound    = errors.New("user not found")
	ErrUserExists      = errors.New("user already exists")

	// Wallet errors
	ErrInvalidUserID    = errors.New("invalid user ID")
	ErrInvalidWalletID  = errors.New("invalid wallet ID")
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrWalletNotFound   = errors.New("wallet not found")
	ErrInsufficientFund = errors.New("insufficient funds")
	ErrSameWallet       = errors.New("cannot transfer to the same wallet")

	// Transaction errors
	ErrMissingIdempotencyKey = errors.New("missing idempotency key")
	ErrDuplicateTransaction  = errors.New("duplicate transaction")
	ErrTransactionNotFound   = errors.New("transaction not found")
)
