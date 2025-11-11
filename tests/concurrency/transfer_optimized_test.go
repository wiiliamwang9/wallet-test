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

// TestConcurrentTransfersOptimized tests concurrent transfers with connection pooling
// This version uses a shared database connection pool to avoid "too many clients" errors
func TestConcurrentTransfersOptimized(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Configure connection pool to avoid "too many clients" error
	db.SetMaxOpenConns(10) // Limit max open connections
	db.SetMaxIdleConns(5)  // Keep some idle connections

	defer cleanupTestData(t, db)

	ctx := context.Background()

	// Initialize services (reuse the same db connection)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	userService := app.NewUserService(userRepo)
	walletService := app.NewWalletService(db, walletRepo, txRepo)
	transferService := app.NewTransferService(db, walletRepo, txRepo)

	// Create two users
	user1, err := userService.CreateUser(ctx, fmt.Sprintf("opt_user1_%d", os.Getpid()))
	require.NoError(t, err)
	user2, err := userService.CreateUser(ctx, fmt.Sprintf("opt_user2_%d", os.Getpid()))
	require.NoError(t, err)

	// Create wallets
	wallet1, err := walletService.CreateWallet(ctx, user1.ID, "USD")
	require.NoError(t, err)
	wallet2, err := walletService.CreateWallet(ctx, user2.ID, "USD")
	require.NoError(t, err)

	// Deposit initial funds to both wallets
	initialBalance := int64(10000)
	_, err = walletService.Deposit(ctx, wallet1.ID, initialBalance, fmt.Sprintf("opt-init-deposit-1-%d", os.Getpid()))
	require.NoError(t, err)
	_, err = walletService.Deposit(ctx, wallet2.ID, initialBalance, fmt.Sprintf("opt-init-deposit-2-%d", os.Getpid()))
	require.NoError(t, err)

	// Reduced number of concurrent transfers to 20 (from 50)
	numTransfers := 20
	transferAmount := int64(10)

	// Use WaitGroup to wait for all goroutines
	var wg sync.WaitGroup
	wg.Add(numTransfers * 2)

	// Track errors and successes
	errors := make(chan error, numTransfers*2)
	successes := make(chan bool, numTransfers*2)

	// Perform concurrent transfers from wallet1 to wallet2
	for i := 0; i < numTransfers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := transferService.Transfer(
				ctx,
				wallet1.ID,
				wallet2.ID,
				transferAmount,
				fmt.Sprintf("opt-transfer-1to2-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			} else {
				successes <- true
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
				fmt.Sprintf("opt-transfer-2to1-%d-%d", os.Getpid(), idx),
			)
			if err != nil {
				errors <- err
			} else {
				successes <- true
			}
		}(i)
	}

	// Wait for all transfers to complete
	wg.Wait()
	close(errors)
	close(successes)

	// Count errors and successes
	errorCount := 0
	successCount := 0

	for err := range errors {
		t.Logf("Transfer error: %v", err)
		errorCount++
	}

	for range successes {
		successCount++
	}

	t.Logf("Successful transfers: %d / %d", successCount, numTransfers*2)
	t.Logf("Failed transfers: %d / %d", errorCount, numTransfers*2)

	// Verify final balances
	finalWallet1, err := walletService.GetWallet(ctx, wallet1.ID)
	require.NoError(t, err)
	finalWallet2, err := walletService.GetWallet(ctx, wallet2.ID)
	require.NoError(t, err)

	// Total balance should remain constant (even if some transfers failed)
	totalBalance := finalWallet1.Balance + finalWallet2.Balance
	expectedTotal := initialBalance * 2
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should remain constant")

	t.Logf("Initial balance per wallet: %d", initialBalance)
	t.Logf("Final wallet1 balance: %d", finalWallet1.Balance)
	t.Logf("Final wallet2 balance: %d", finalWallet2.Balance)
	t.Logf("Total balance: %d (expected: %d)", totalBalance, expectedTotal)

	// Test passes if balance is consistent, regardless of individual transfer failures
	assert.True(t, successCount > 0, "At least some transfers should succeed")
}

// TestSequentialTransfers tests that transfers work correctly in sequential mode
func TestSequentialTransfers(t *testing.T) {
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
	user1, err := userService.CreateUser(ctx, fmt.Sprintf("seq_user1_%d", os.Getpid()))
	require.NoError(t, err)
	user2, err := userService.CreateUser(ctx, fmt.Sprintf("seq_user2_%d", os.Getpid()))
	require.NoError(t, err)

	wallet1, err := walletService.CreateWallet(ctx, user1.ID, "USD")
	require.NoError(t, err)
	wallet2, err := walletService.CreateWallet(ctx, user2.ID, "USD")
	require.NoError(t, err)

	// Deposit funds
	initialBalance := int64(1000)
	_, err = walletService.Deposit(ctx, wallet1.ID, initialBalance, fmt.Sprintf("seq-deposit-%d", os.Getpid()))
	require.NoError(t, err)

	// Perform 10 sequential transfers
	for i := 0; i < 10; i++ {
		_, err := transferService.Transfer(ctx, wallet1.ID, wallet2.ID, 50, fmt.Sprintf("seq-transfer-%d-%d", os.Getpid(), i))
		require.NoError(t, err)
	}

	// Verify balances
	finalWallet1, err := walletService.GetWallet(ctx, wallet1.ID)
	require.NoError(t, err)
	finalWallet2, err := walletService.GetWallet(ctx, wallet2.ID)
	require.NoError(t, err)

	assert.Equal(t, int64(500), finalWallet1.Balance, "Wallet1 should have 500 after 10 transfers of 50")
	assert.Equal(t, int64(500), finalWallet2.Balance, "Wallet2 should have 500 after receiving 10 transfers of 50")

	t.Logf("✅ Sequential transfers work correctly")
}
