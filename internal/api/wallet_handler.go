package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/web3-wallet/wallet-service/internal/model"
)

// CreateWallet handles POST /wallets - creates a new wallet
func (h *Handler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	var req model.CreateWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	wallet, err := h.walletService.CreateWallet(r.Context(), req.UserID, req.Currency)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusCreated, wallet)
}

// GetWallet handles GET /wallets/{id} - retrieves a wallet by ID
func (h *Handler) GetWallet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidWalletID)
		return
	}

	wallet, err := h.walletService.GetWallet(r.Context(), id)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, wallet)
}

// GetWalletBalance handles GET /wallets/{id}/balance - retrieves wallet balance
func (h *Handler) GetWalletBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidWalletID)
		return
	}

	wallet, err := h.walletService.GetWallet(r.Context(), id)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	// Return balance information
	balanceInfo := map[string]interface{}{
		"wallet_id": wallet.ID,
		"balance":   wallet.Balance,
		"currency":  wallet.Currency,
	}

	respondJSON(w, http.StatusOK, balanceInfo)
}

// Deposit handles POST /wallets/{id}/deposit - deposits funds to a wallet
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidWalletID)
		return
	}

	var req model.DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	transaction, err := h.walletService.Deposit(r.Context(), id, req.Amount, req.IdempotencyKey)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transaction)
}

// Withdraw handles POST /wallets/{id}/withdraw - withdraws funds from a wallet
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidWalletID)
		return
	}

	var req model.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	transaction, err := h.walletService.Withdraw(r.Context(), id, req.Amount, req.IdempotencyKey)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transaction)
}
