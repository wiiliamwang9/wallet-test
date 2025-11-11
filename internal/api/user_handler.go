package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/web3-wallet/wallet-service/internal/model"
)

// CreateUser handles POST /users - creates a new user
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	user, err := h.userService.CreateUser(r.Context(), req.Username)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

// GetUser handles GET /users/{id} - retrieves a user by ID
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidUserID)
		return
	}

	user, err := h.userService.GetUser(r.Context(), id)
	if err != nil {
		respondError(w, getHTTPStatusFromError(err), err)
		return
	}

	respondJSON(w, http.StatusOK, user)
}
