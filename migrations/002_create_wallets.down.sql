-- Drop wallets table
DROP INDEX IF EXISTS idx_wallets_user_id;
DROP INDEX IF EXISTS idx_wallets_currency;
DROP TABLE IF EXISTS wallets;
