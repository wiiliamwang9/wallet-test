package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/web3-wallet/wallet-service/internal/model"
)

// Transfer handles POST /transfers - transfers funds between wallets
func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req model.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	transaction, err := h.transferService.Transfer(
		r.Context(),
		req.FromWalletID,
		req.ToWalletID,
		req.Amount,
		req.IdempotencyKey,
	)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transaction)
}

// GetTransaction handles GET /transactions/{id} - retrieves a transaction by ID
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrTransactionNotFound)
		return
	}

	transaction, err := h.transferService.GetTransactionByID(r.Context(), id)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transaction)
}

// ListTransactions handles GET /transactions - lists all transactions with pagination
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for pagination
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50 // default limit
	offset := 0 // default offset

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := h.transferService.ListTransactions(r.Context(), limit, offset)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transactions)
}

// GetWalletTransactions handles GET /wallets/{id}/transactions - retrieves transactions for a wallet
func (h *Handler) GetWalletTransactions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidWalletID)
		return
	}

	// Parse query parameters for pagination
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50 // default limit
	offset := 0 // default offset

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := h.transferService.GetTransactionsByWalletID(r.Context(), id, limit, offset)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, transactions)
}
