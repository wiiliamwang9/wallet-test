package api

import (
	"encoding/json"
	"net/http"

	"github.com/web3-wallet/wallet-service/internal/app"
	"github.com/web3-wallet/wallet-service/internal/model"
)

// Handler holds all service dependencies
type Handler struct {
	userService     *app.UserService
	walletService   *app.WalletService
	transferService *app.TransferService
}

// NewHandler creates a new handler instance
func NewHandler(userService *app.UserService, walletService *app.WalletService, transferService *app.TransferService) *Handler {
	return &Handler{
		userService:     userService,
		walletService:   walletService,
		transferService: transferService,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// respondJSON writes JSON response to the client
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error response to the client
func respondError(w http.ResponseWriter, status int, err error) {
	respondJSON(w, status, ErrorResponse{Error: err.Error()})
}

// getHTTPStatusFromError maps domain errors to HTTP status codes
func getHTTPStatusFromError(err error) int {
	switch err {
	case model.ErrInvalidUsername, model.ErrInvalidUserID, model.ErrInvalidWalletID,
		model.ErrInvalidCurrency, model.ErrInvalidAmount, model.ErrSameWallet,
		model.ErrMissingIdempotencyKey:
		return http.StatusBadRequest
	case model.ErrUserNotFound, model.ErrWalletNotFound, model.ErrTransactionNotFound:
		return http.StatusNotFound
	case model.ErrUserExists, model.ErrDuplicateTransaction:
		return http.StatusConflict
	case model.ErrInsufficientFund:
		return http.StatusPaymentRequired
	default:
		return http.StatusInternalServerError
	}
}
