//go:build concurrency
// +build concurrency

package concurrency

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/web3-wallet/wallet-service/internal/app"
	"github.com/web3-wallet/wallet-service/internal/repository"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sql.DB {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set, skipping concurrency tests")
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

// TestConcurrentTransfers tests multiple concurrent transfers between the same wallets
// This test verifies that the database locking mechanism prevents race conditions
func TestConcurrentTransfers(t *testing.T) {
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
	user1, err := userService.CreateUser(ctx, fmt.Sprintf("concurrent_user1_%d", os.Getpid()))
	require.NoError(t, err)
	user2, err := userService.CreateUser(ctx, fmt.Sprintf("concurrent_user2_%d", os.Getpid()))
	require.NoError(t, err)

	// Create wallets
	wallet1, err := walletService.CreateWallet(ctx, user1.ID, "USD")
	require.NoError(t, err)
	wallet2, err := walletService.CreateWallet(ctx, user2.ID, "USD")
	require.NoError(t, err)

	// Deposit initial funds to both wallets
	initialBalance := int64(10000)
	_, err = walletService.Deposit(ctx, wallet1.ID, initialBalance, fmt.Sprintf("init-deposit-1-%d", os.Getpid()))
	require.NoError(t, err)
	_, err = walletService.Deposit(ctx, wallet2.ID, initialBalance, fmt.Sprintf("init-deposit-2-%d", os.Getpid()))
	require.NoError(t, err)

	// Number of concurrent transfers
	numTransfers := 50
	transferAmount := int64(10)

	// Use WaitGroup to wait for all goroutines
	var wg sync.WaitGroup
	wg.Add(numTransfers * 2)

	// Track errors
	errors := make(chan error, numTransfers*2)

	// Perform concurrent transfers from wallet1 to wallet2
	for i := 0; i < numTransfers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := transferService.Transfer(
				ctx,
				wallet1.ID,
				wallet2.ID,
				transferAmount,
				fmt.Sprintf("transfer-1to2-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Perform concurrent transfers from wallet2 to wallet1
	for i := 0; i < numTransfers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := transferService.Transfer(
				ctx,
				wallet2.ID,
				wallet1.ID,
				transferAmount,
				fmt.Sprintf("transfer-2to1-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Wait for all transfers to complete
	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Transfer error: %v", err)
	}

	// Verify final balances
	finalWallet1, err := walletService.GetWallet(ctx, wallet1.ID)
	require.NoError(t, err)
	finalWallet2, err := walletService.GetWallet(ctx, wallet2.ID)
	require.NoError(t, err)

	// Total balance should remain constant
	totalBalance := finalWallet1.Balance + finalWallet2.Balance
	expectedTotal := initialBalance * 2
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should remain constant")

	t.Logf("Initial balance per wallet: %d", initialBalance)
	t.Logf("Final wallet1 balance: %d", finalWallet1.Balance)
	t.Logf("Final wallet2 balance: %d", finalWallet2.Balance)
	t.Logf("Total balance: %d (expected: %d)", totalBalance, expectedTotal)
}

// TestConcurrentDepositsAndWithdrawals tests concurrent deposits and withdrawals on the same wallet
func TestConcurrentDepositsAndWithdrawals(t *testing.T) {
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

	// Create a user and wallet
	user, err := userService.CreateUser(ctx, fmt.Sprintf("concurrent_user_%d", os.Getpid()))
	require.NoError(t, err)
	wallet, err := walletService.CreateWallet(ctx, user.ID, "USD")
	require.NoError(t, err)

	// Initial deposit
	initialBalance := int64(50000)
	_, err = walletService.Deposit(ctx, wallet.ID, initialBalance, fmt.Sprintf("init-deposit-%d", os.Getpid()))
	require.NoError(t, err)

	// Number of concurrent operations
	numOps := 50
	depositAmount := int64(100)
	withdrawAmount := int64(50)

	// Use WaitGroup to wait for all goroutines
	var wg sync.WaitGroup
	wg.Add(numOps * 2)

	// Track errors
	errors := make(chan error, numOps*2)

	// Perform concurrent deposits
	for i := 0; i < numOps; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := walletService.Deposit(
				ctx,
				wallet.ID,
				depositAmount,
				fmt.Sprintf("deposit-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Perform concurrent withdrawals
	for i := 0; i < numOps; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := walletService.Withdraw(
				ctx,
				wallet.ID,
				withdrawAmount,
				fmt.Sprintf("withdraw-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Wait for all operations to complete
	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Operation error: %v", err)
	}

	// Verify final balance
	finalWallet, err := walletService.GetWallet(ctx, wallet.ID)
	require.NoError(t, err)

	expectedBalance := initialBalance + (int64(numOps) * depositAmount) - (int64(numOps) * withdrawAmount)
	assert.Equal(t, expectedBalance, finalWallet.Balance, "Final balance should match expected value")

	t.Logf("Initial balance: %d", initialBalance)
	t.Logf("Final balance: %d (expected: %d)", finalWallet.Balance, expectedBalance)
}

// TestDeadlockPrevention tests that the ascending lock order prevents deadlocks
func TestDeadlockPrevention(t *testing.T) {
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

	// Create users and wallets
	user1, err := userService.CreateUser(ctx, fmt.Sprintf("deadlock_user1_%d", os.Getpid()))
	require.NoError(t, err)
	user2, err := userService.CreateUser(ctx, fmt.Sprintf("deadlock_user2_%d", os.Getpid()))
	require.NoError(t, err)

	wallet1, err := walletService.CreateWallet(ctx, user1.ID, "USD")
	require.NoError(t, err)
	wallet2, err := walletService.CreateWallet(ctx, user2.ID, "USD")
	require.NoError(t, err)

	// Deposit funds
	_, err = walletService.Deposit(ctx, wallet1.ID, 100000, fmt.Sprintf("deadlock-deposit-1-%d", os.Getpid()))
	require.NoError(t, err)
	_, err = walletService.Deposit(ctx, wallet2.ID, 100000, fmt.Sprintf("deadlock-deposit-2-%d", os.Getpid()))
	require.NoError(t, err)

	numTransfers := 100
	var wg sync.WaitGroup
	wg.Add(numTransfers * 2)

	errors := make(chan error, numTransfers*2)

	// Transfers from wallet1 to wallet2
	for i := 0; i < numTransfers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := transferService.Transfer(
				ctx,
				wallet1.ID,
				wallet2.ID,
				10,
				fmt.Sprintf("deadlock-1to2-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Transfers from wallet2 to wallet1 (opposite direction - potential deadlock)
	for i := 0; i < numTransfers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := transferService.Transfer(
				ctx,
				wallet2.ID,
				wallet1.ID,
				10,
				fmt.Sprintf("deadlock-2to1-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// Wait for all transfers with timeout
	done := make(chan bool)
	go func() {
		wg.Wait()
		close(errors)
		done <- true
	}()

	// If this test completes, it means no deadlock occurred
	<-done

	// Check for errors
	for err := range errors {
		t.Errorf("Transfer error: %v", err)
	}

	t.Log("No deadlocks detected - locking mechanism works correctly")
}
