package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/web3-wallet/wallet-service/internal/model"
)

// TestCreateUserRequestValidate tests the validation of CreateUserRequest
func TestCreateUserRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     model.CreateUserRequest
		wantErr error
	}{
		{
			name:    "valid request",
			req:     model.CreateUserRequest{Username: "alice"},
			wantErr: nil,
		},
		{
			name:    "empty username",
			req:     model.CreateUserRequest{Username: ""},
			wantErr: model.ErrInvalidUsername,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestCreateWalletRequestValidate tests the validation of CreateWalletRequest
func TestCreateWalletRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     model.CreateWalletRequest
		wantErr error
	}{
		{
			name:    "valid request",
			req:     model.CreateWalletRequest{UserID: 1, Currency: "USD"},
			wantErr: nil,
		},
		{
			name:    "invalid user ID",
			req:     model.CreateWalletRequest{UserID: 0, Currency: "USD"},
			wantErr: model.ErrInvalidUserID,
		},
		{
			name:    "empty currency",
			req:     model.CreateWalletRequest{UserID: 1, Currency: ""},
			wantErr: model.ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestDepositRequestValidate tests the validation of DepositRequest
func TestDepositRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     model.DepositRequest
		wantErr error
	}{
		{
			name:    "valid request",
			req:     model.DepositRequest{Amount: 1000, IdempotencyKey: "key-1"},
			wantErr: nil,
		},
		{
			name:    "invalid amount",
			req:     model.DepositRequest{Amount: 0, IdempotencyKey: "key-1"},
			wantErr: model.ErrInvalidAmount,
		},
		{
			name:    "negative amount",
			req:     model.DepositRequest{Amount: -100, IdempotencyKey: "key-1"},
			wantErr: model.ErrInvalidAmount,
		},
		{
			name:    "missing idempotency key",
			req:     model.DepositRequest{Amount: 1000, IdempotencyKey: ""},
			wantErr: model.ErrMissingIdempotencyKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestTransferRequestValidate tests the validation of TransferRequest
func TestTransferRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     model.TransferRequest
		wantErr error
	}{
		{
			name: "valid request",
			req: model.TransferRequest{
				FromWalletID:   1,
				ToWalletID:     2,
				Amount:         500,
				IdempotencyKey: "key-1",
			},
			wantErr: nil,
		},
		{
			name: "same wallet",
			req: model.TransferRequest{
				FromWalletID:   1,
				ToWalletID:     1,
				Amount:         500,
				IdempotencyKey: "key-1",
			},
			wantErr: model.ErrSameWallet,
		},
		{
			name: "invalid from wallet",
			req: model.TransferRequest{
				FromWalletID:   0,
				ToWalletID:     2,
				Amount:         500,
				IdempotencyKey: "key-1",
			},
			wantErr: model.ErrInvalidWalletID,
		},
		{
			name: "invalid to wallet",
			req: model.TransferRequest{
				FromWalletID:   1,
				ToWalletID:     0,
				Amount:         500,
				IdempotencyKey: "key-1",
			},
			wantErr: model.ErrInvalidWalletID,
		},
		{
			name: "invalid amount",
			req: model.TransferRequest{
				FromWalletID:   1,
				ToWalletID:     2,
				Amount:         0,
				IdempotencyKey: "key-1",
			},
			wantErr: model.ErrInvalidAmount,
		},
		{
			name: "missing idempotency key",
			req: model.TransferRequest{
				FromWalletID:   1,
				ToWalletID:     2,
				Amount:         500,
				IdempotencyKey: "",
			},
			wantErr: model.ErrMissingIdempotencyKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
