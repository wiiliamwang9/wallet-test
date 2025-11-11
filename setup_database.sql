-- ============================================================================
-- Web3 Wallet Service - Database Setup Script
-- ============================================================================
-- This script creates all necessary tables for the wallet service
-- Execute this script in your PostgreSQL database
-- ============================================================================

-- ============================================================================
-- 1. Create Users Table
-- ============================================================================
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create index on username for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

COMMENT ON TABLE users IS 'Stores user information';
COMMENT ON COLUMN users.id IS 'Unique user identifier';
COMMENT ON COLUMN users.username IS 'Unique username';
COMMENT ON COLUMN users.created_at IS 'Account creation timestamp';

-- ============================================================================
-- 2. Create Wallets Table
-- ============================================================================
CREATE TABLE IF NOT EXISTS wallets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    currency VARCHAR(10) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    version BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for faster lookups
CREATE INDEX IF NOT EXISTS idx_wallets_user_id ON wallets(user_id);
CREATE INDEX IF NOT EXISTS idx_wallets_currency ON wallets(currency);

COMMENT ON TABLE wallets IS 'Stores wallet information for users';
COMMENT ON COLUMN wallets.id IS 'Unique wallet identifier';
COMMENT ON COLUMN wallets.user_id IS 'Reference to the wallet owner';
COMMENT ON COLUMN wallets.currency IS 'Wallet currency code (e.g., USD, EUR, BTC)';
COMMENT ON COLUMN wallets.balance IS 'Wallet balance in smallest currency unit (e.g., cents)';
COMMENT ON COLUMN wallets.version IS 'Version number for optimistic locking';
COMMENT ON COLUMN wallets.created_at IS 'Wallet creation timestamp';
COMMENT ON COLUMN wallets.updated_at IS 'Last update timestamp';

-- ============================================================================
-- 3. Create Transaction Type and Status Enums
-- ============================================================================
DO $$ BEGIN
    CREATE TYPE transaction_type AS ENUM ('deposit', 'withdraw', 'transfer');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE transaction_status AS ENUM ('pending', 'completed', 'failed');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- ============================================================================
-- 4. Create Transactions Table
-- ============================================================================
CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    tx_type transaction_type NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    currency VARCHAR(10) NOT NULL,
    from_wallet_id BIGINT REFERENCES wallets(id) ON DELETE SET NULL,
    to_wallet_id BIGINT REFERENCES wallets(id) ON DELETE SET NULL,
    status transaction_status NOT NULL DEFAULT 'pending',
    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for faster lookups
CREATE INDEX IF NOT EXISTS idx_transactions_from_wallet_id ON transactions(from_wallet_id);
CREATE INDEX IF NOT EXISTS idx_transactions_to_wallet_id ON transactions(to_wallet_id);
CREATE INDEX IF NOT EXISTS idx_transactions_idempotency_key ON transactions(idempotency_key);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at DESC);

COMMENT ON TABLE transactions IS 'Immutable audit log of all wallet transactions';
COMMENT ON COLUMN transactions.id IS 'Unique transaction identifier';
COMMENT ON COLUMN transactions.tx_type IS 'Type of transaction (deposit, withdraw, transfer)';
COMMENT ON COLUMN transactions.amount IS 'Transaction amount in smallest currency unit';
COMMENT ON COLUMN transactions.currency IS 'Transaction currency code';
COMMENT ON COLUMN transactions.from_wallet_id IS 'Source wallet ID (null for deposits)';
COMMENT ON COLUMN transactions.to_wallet_id IS 'Destination wallet ID (null for withdrawals)';
COMMENT ON COLUMN transactions.status IS 'Transaction status (pending, completed, failed)';
COMMENT ON COLUMN transactions.idempotency_key IS 'Unique key to prevent duplicate transactions';
COMMENT ON COLUMN transactions.metadata IS 'Additional transaction metadata in JSON format';
COMMENT ON COLUMN transactions.created_at IS 'Transaction creation timestamp';

-- ============================================================================
-- Database Setup Complete
-- ============================================================================

-- Verify tables were created
SELECT
    'Users table created: ' || EXISTS (
        SELECT FROM information_schema.tables
        WHERE table_name = 'users'
    )::text as users_status;

SELECT
    'Wallets table created: ' || EXISTS (
        SELECT FROM information_schema.tables
        WHERE table_name = 'wallets'
    )::text as wallets_status;

SELECT
    'Transactions table created: ' || EXISTS (
        SELECT FROM information_schema.tables
        WHERE table_name = 'transactions'
    )::text as transactions_status;

-- Display table structure
SELECT
    table_name,
    column_name,
    data_type,
    is_nullable
FROM
    information_schema.columns
WHERE
    table_name IN ('users', 'wallets', 'transactions')
ORDER BY
    table_name,
    ordinal_position;
