-- =============================================================================
-- AccountManager: Rollback Wallets & Trader Accounts
-- =============================================================================

DROP TABLE IF EXISTS user_trader_accounts;
DROP TABLE IF EXISTS user_wallets;
DROP TYPE IF EXISTS trader_account_relationship_enum;
