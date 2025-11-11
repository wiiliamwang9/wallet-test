-- Drop transactions table
DROP INDEX IF EXISTS idx_transactions_from_wallet_id;
DROP INDEX IF EXISTS idx_transactions_to_wallet_id;
DROP INDEX IF EXISTS idx_transactions_idempotency_key;
DROP INDEX IF EXISTS idx_transactions_created_at;
DROP TABLE IF EXISTS transactions;

-- Drop enums
DROP TYPE IF EXISTS transaction_type;
DROP TYPE IF EXISTS transaction_status;
