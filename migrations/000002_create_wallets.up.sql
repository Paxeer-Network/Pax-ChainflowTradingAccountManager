-- =============================================================================
-- AccountManager: Wallets & Trader Accounts
-- =============================================================================

-- User wallets (links users to on-chain wallet addresses)
CREATE TABLE user_wallets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    chain_id INTEGER NOT NULL,
    wallet_address VARCHAR(42) NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE,
    label VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (user_id, chain_id, wallet_address),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_user_wallets_user ON user_wallets(user_id);
CREATE INDEX idx_user_wallets_address ON user_wallets(chain_id, wallet_address);
CREATE INDEX idx_user_wallets_primary ON user_wallets(user_id, is_primary) WHERE is_primary = TRUE;

-- Trader account relationship types
CREATE TYPE trader_account_relationship_enum AS ENUM ('OWNER', 'DELEGATE', 'VIEW_ONLY');

-- User trader accounts (links private users to public ledger trader accounts)
CREATE TABLE user_trader_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    trader_account_id UUID NOT NULL,
    relationship_type trader_account_relationship_enum NOT NULL DEFAULT 'OWNER',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (user_id, trader_account_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_user_trader_accounts_user ON user_trader_accounts(user_id);
CREATE INDEX idx_user_trader_accounts_trader ON user_trader_accounts(trader_account_id);
CREATE INDEX idx_user_trader_accounts_relationship ON user_trader_accounts(relationship_type);

-- Comments
COMMENT ON TABLE user_wallets IS 'Links users to their on-chain wallet addresses across multiple chains';
COMMENT ON COLUMN user_wallets.chain_id IS 'Chain ID (e.g., 1=Ethereum, 229=Paxeer)';
COMMENT ON COLUMN user_wallets.wallet_address IS 'Checksummed wallet address (0x...)';
COMMENT ON COLUMN user_wallets.is_primary IS 'Primary wallet receives payouts';
COMMENT ON TABLE user_trader_accounts IS 'Links private users to public ledger trader accounts';
COMMENT ON COLUMN user_trader_accounts.trader_account_id IS 'FK to public_ledger.trader_accounts.id';
COMMENT ON COLUMN user_trader_accounts.relationship_type IS 'OWNER=full control, DELEGATE=can trade, VIEW_ONLY=read access';
