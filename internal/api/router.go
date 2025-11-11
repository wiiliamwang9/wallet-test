package api

import (
	"github.com/gorilla/mux"
)

// SetupRouter sets up all API routes
func SetupRouter(handler *Handler) *mux.Router {
	router := mux.NewRouter()

	// User routes
	router.HandleFunc("/users", handler.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", handler.GetUser).Methods("GET")

	// Wallet routes
	router.HandleFunc("/wallets", handler.CreateWallet).Methods("POST")
	router.HandleFunc("/wallets/{id}", handler.GetWallet).Methods("GET")
	router.HandleFunc("/wallets/{id}/balance", handler.GetWalletBalance).Methods("GET")
	router.HandleFunc("/wallets/{id}/deposit", handler.Deposit).Methods("POST")
	router.HandleFunc("/wallets/{id}/withdraw", handler.Withdraw).Methods("POST")
	router.HandleFunc("/wallets/{id}/transactions", handler.GetWalletTransactions).Methods("GET")

	// Transfer routes
	router.HandleFunc("/transfers", handler.Transfer).Methods("POST")

	// Transaction routes
	router.HandleFunc("/transactions", handler.ListTransactions).Methods("GET")
	router.HandleFunc("/transactions/{id}", handler.GetTransaction).Methods("GET")

	return router
}
