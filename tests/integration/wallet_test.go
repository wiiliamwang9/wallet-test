//go:build integration
// +build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/web3-wallet/wallet-service/internal/app"
	"github.com/web3-wallet/wallet-service/internal/model"
	"github.com/web3-wallet/wallet-service/internal/repository"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sql.DB {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set, skipping integration tests")
	}

	db, err := sql.Open("postgres", databaseURL)
	require.NoError(t, err)

	err = db.Ping()
	require.NoError(t, err)

	return db
}

// cleanupTestData removes all test data from the database
func cleanupTestData(t *testing.T, db *sql.DB) {
	_, err := db.Exec("DELETE FROM transactions")
	require.NoError(t, err)

	_, err = db.Exec("DELETE FROM wallets")
	require.NoError(t, err)

	_, err = db.Exec("DELETE FROM users")
	require.NoError(t, err)
}

// TestUserCreationAndRetrieval tests creating and retrieving users
func TestUserCreationAndRetrieval(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	ctx := context.Background()

	// Initialize services
	userRepo := repository.NewUserRepository(db)
	userService := app.NewUserService(userRepo)

	// Create a user
	username := fmt.Sprintf("testuser_%d", os.Getpid())
	user, err := userService.CreateUser(ctx, username)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)
	assert.Equal(t, username, user.Username)

	// Retrieve the user by ID
	retrievedUser, err := userService.GetUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.ID, retrievedUser.ID)
	assert.Equal(t, user.Username, retrievedUser.Username)

	// Test duplicate user creation
	_, err = userService.CreateUser(ctx, username)
	assert.Error(t, err)
}

// TestWalletOperations tests wallet creation and balance operations
func TestWalletOperations(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	ctx := context.Background()

	// Initialize services
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	userService := app.NewUserService(userRepo)
	walletService := app.NewWalletService(db, walletRepo, txRepo)

	// Create a user
	username := fmt.Sprintf("testuser_%d", os.Getpid())
	user, err := userService.CreateUser(ctx, username)
	require.NoError(t, err)

	// Create a wallet
	wallet, err := walletService.CreateWallet(ctx, user.ID, "USD")
	require.NoError(t, err)
	assert.NotZero(t, wallet.ID)
	assert.Equal(t, user.ID, wallet.UserID)
	assert.Equal(t, "USD", wallet.Currency)
	assert.Equal(t, int64(0), wallet.Balance)

	// Deposit funds
	depositTx, err := walletService.Deposit(ctx, wallet.ID, 1000, "deposit-1")
	require.NoError(t, err)
	assert.Equal(t, model.TransactionTypeDeposit, depositTx.TxType)
	assert.Equal(t, int64(1000), depositTx.Amount)

	// Check balance after deposit
	updatedWallet, err := walletService.GetWallet(ctx, wallet.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), updatedWallet.Balance)

	// Test idempotency - same deposit should return existing transaction
	depositTx2, err := walletService.Deposit(ctx, wallet.ID, 1000, "deposit-1")
	require.NoError(t, err)
	assert.Equal(t, depositTx.ID, depositTx2.ID)

	// Balance should remain the same
	updatedWallet, err = walletService.GetWallet(ctx, wallet.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), updatedWallet.Balance)

	// Withdraw funds
	withdrawTx, err := walletService.Withdraw(ctx, wallet.ID, 300, "withdraw-1")
	require.NoError(t, err)
	assert.Equal(t, model.TransactionTypeWithdraw, withdrawTx.TxType)
	assert.Equal(t, int64(300), withdrawTx.Amount)

	// Check balance after withdrawal
	updatedWallet, err = walletService.GetWallet(ctx, wallet.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(700), updatedWallet.Balance)

	// Test insufficient funds
	_, err = walletService.Withdraw(ctx, wallet.ID, 1000, "withdraw-2")
	assert.Equal(t, model.ErrInsufficientFund, err)
}

// TestTransferBetweenWallets tests transferring funds between wallets
func TestTransferBetweenWallets(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	ctx := context.Background()

	// Initialize services
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	userService := app.NewUserService(userRepo)
	walletService := app.NewWalletService(db, walletRepo, txRepo)
	transferService := app.NewTransferService(db, walletRepo, txRepo)

	// Create two users
	user1, err := userService.CreateUser(ctx, fmt.Sprintf("user1_%d", os.Getpid()))
	require.NoError(t, err)
	user2, err := userService.CreateUser(ctx, fmt.Sprintf("user2_%d", os.Getpid()))
	require.NoError(t, err)

	// Create wallets for both users
	wallet1, err := walletService.CreateWallet(ctx, user1.ID, "USD")
	require.NoError(t, err)
	wallet2, err := walletService.CreateWallet(ctx, user2.ID, "USD")
	require.NoError(t, err)

	// Deposit funds to wallet1
	_, err = walletService.Deposit(ctx, wallet1.ID, 1000, "deposit-wallet1")
	require.NoError(t, err)

	// Transfer funds from wallet1 to wallet2
	transferTx, err := transferService.Transfer(ctx, wallet1.ID, wallet2.ID, 400, "transfer-1")
	require.NoError(t, err)
	assert.Equal(t, model.TransactionTypeTransfer, transferTx.TxType)
	assert.Equal(t, int64(400), transferTx.Amount)

	// Check balances after transfer
	updatedWallet1, err := walletService.GetWallet(ctx, wallet1.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(600), updatedWallet1.Balance)

	updatedWallet2, err := walletService.GetWallet(ctx, wallet2.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(400), updatedWallet2.Balance)

	// Test idempotency - same transfer should return existing transaction
	transferTx2, err := transferService.Transfer(ctx, wallet1.ID, wallet2.ID, 400, "transfer-1")
	require.NoError(t, err)
	assert.Equal(t, transferTx.ID, transferTx2.ID)

	// Balances should remain the same
	updatedWallet1, err = walletService.GetWallet(ctx, wallet1.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(600), updatedWallet1.Balance)

	updatedWallet2, err = walletService.GetWallet(ctx, wallet2.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(400), updatedWallet2.Balance)

	// Test insufficient funds
	_, err = transferService.Transfer(ctx, wallet1.ID, wallet2.ID, 1000, "transfer-2")
	assert.Equal(t, model.ErrInsufficientFund, err)
}
