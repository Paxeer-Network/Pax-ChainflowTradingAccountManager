-- =============================================================================
-- AccountManager: KYC Providers & Profiles
-- =============================================================================

-- KYC providers (external identity verification services)
CREATE TABLE kyc_providers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(20) NOT NULL UNIQUE,
    api_base_url TEXT,
    is_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Seed default KYC provider
INSERT INTO kyc_providers (name, code, api_base_url) VALUES
    ('ChainFlow Advanced User Protection', 'CF_AUP', 'https://kyc.chainflow.com/api');

-- KYC status enum
CREATE TYPE kyc_status_enum AS ENUM (
    'NOT_STARTED', 'PENDING', 'APPROVED', 
    'REJECTED', 'EXPIRED', 'MANUAL_REVIEW'
);

-- KYC risk level enum
CREATE TYPE kyc_risk_level_enum AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'BANNED');

-- External KYC profiles (stores only status, not PII)
CREATE TABLE external_kyc_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    kyc_provider_id INTEGER NOT NULL,
    external_ref VARCHAR(255) NOT NULL,
    status kyc_status_enum NOT NULL DEFAULT 'NOT_STARTED',
    risk_level kyc_risk_level_enum DEFAULT 'MEDIUM',
    verification_level INTEGER DEFAULT 0,
    submitted_at TIMESTAMPTZ,
    approved_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    last_checked_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (user_id, kyc_provider_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (kyc_provider_id) REFERENCES kyc_providers(id)
);

CREATE INDEX idx_external_kyc_user ON external_kyc_profiles(user_id);
CREATE INDEX idx_external_kyc_status ON external_kyc_profiles(status);
CREATE INDEX idx_external_kyc_risk ON external_kyc_profiles(risk_level);
CREATE INDEX idx_external_kyc_provider ON external_kyc_profiles(kyc_provider_id);
CREATE INDEX idx_external_kyc_expires ON external_kyc_profiles(expires_at) WHERE expires_at IS NOT NULL;

-- Updated at trigger
CREATE TRIGGER update_external_kyc_profiles_updated_at
    BEFORE UPDATE ON external_kyc_profiles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE kyc_providers IS 'External KYC/AML service providers';
COMMENT ON TABLE external_kyc_profiles IS 'User KYC verification status (PII stored at provider)';
COMMENT ON COLUMN external_kyc_profiles.external_ref IS 'Opaque reference ID at KYC provider';
COMMENT ON COLUMN external_kyc_profiles.verification_level IS '0=none, 1=basic, 2=enhanced';
COMMENT ON COLUMN external_kyc_profiles.status IS 'Current verification status from provider';
COMMENT ON COLUMN external_kyc_profiles.risk_level IS 'Risk assessment from provider';
