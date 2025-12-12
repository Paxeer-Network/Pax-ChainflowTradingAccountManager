-- =============================================================================
-- AccountManager: Users & Authentication
-- =============================================================================

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- User status enum
CREATE TYPE user_status_enum AS ENUM ('ACTIVE', 'SUSPENDED', 'DELETED');

-- User role enum  
CREATE TYPE user_role_enum AS ENUM ('TRADER', 'ADMIN', 'OPERATOR', 'AUDITOR');

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE,
    username VARCHAR(50) UNIQUE NOT NULL,
    status user_status_enum NOT NULL DEFAULT 'ACTIVE',
    role user_role_enum NOT NULL DEFAULT 'TRADER',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    last_login_at TIMESTAMPTZ
);

CREATE INDEX idx_users_email ON users(email) WHERE email IS NOT NULL;
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_status ON users(status);

-- Auth provider types
CREATE TYPE auth_provider_type_enum AS ENUM (
    'PASSWORD', 'OAUTH_GOOGLE', 'OAUTH_DISCORD', 
    'OAUTH_TWITTER', 'WALLET_SIGNATURE'
);

-- Auth providers table
CREATE TABLE auth_providers (
    id SERIAL PRIMARY KEY,
    provider_type auth_provider_type_enum NOT NULL UNIQUE,
    display_name VARCHAR(50) NOT NULL,
    is_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Seed default auth providers
INSERT INTO auth_providers (provider_type, display_name) VALUES
    ('PASSWORD', 'Email/Password'),
    ('OAUTH_GOOGLE', 'Google'),
    ('OAUTH_DISCORD', 'Discord'),
    ('OAUTH_TWITTER', 'Twitter/X'),
    ('WALLET_SIGNATURE', 'Web3 Wallet');

-- User auth providers (links users to auth methods)
CREATE TABLE user_auth_providers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    auth_provider_id INTEGER NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    credential_data JSONB,
    is_primary BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_used_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (auth_provider_id, external_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (auth_provider_id) REFERENCES auth_providers(id)
);

CREATE INDEX idx_user_auth_providers_user ON user_auth_providers(user_id);
CREATE INDEX idx_user_auth_providers_external ON user_auth_providers(auth_provider_id, external_id);

-- Updated at trigger
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE users IS 'Core user identity and authentication';
COMMENT ON COLUMN users.email IS 'Email address (nullable for wallet-only users)';
COMMENT ON COLUMN users.username IS 'Unique username for display';
COMMENT ON TABLE user_auth_providers IS 'Links users to authentication methods (Clerk, wallets, OAuth)';
COMMENT ON COLUMN user_auth_providers.external_id IS 'External provider ID (Clerk user ID, wallet address, OAuth sub)';
