-- =============================================================================
-- AccountManager: Promotion Requests & Risk Profiles
-- =============================================================================

-- Promotion status (EVAL→FUNDED state machine)
CREATE TYPE promotion_status_enum AS ENUM (
    'PENDING', 'APPROVED', 'REJECTED', 
    'WALLET_ISSUED', 'CAPITAL_ALLOCATED', 'COMPLETED', 'FAILED'
);

-- Promotion requests (EVAL→FUNDED transition)
CREATE TABLE promotion_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    from_enrollment_id UUID NOT NULL,
    from_trader_account_id UUID NOT NULL,
    to_program_id UUID NOT NULL,
    status promotion_status_enum NOT NULL DEFAULT 'PENDING',
    kyc_verified BOOLEAN DEFAULT FALSE,
    risk_approved BOOLEAN DEFAULT FALSE,
    smart_wallet_address VARCHAR(42),
    smart_wallet_tx_hash VARCHAR(66),
    capital_allocated_amount NUMERIC(24, 8),
    capital_allocated_tx_hash VARCHAR(66),
    approved_by_user_id UUID,
    approved_at TIMESTAMPTZ,
    rejected_reason TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (from_enrollment_id) REFERENCES user_program_enrollments(id),
    FOREIGN KEY (to_program_id) REFERENCES prop_programs(id),
    FOREIGN KEY (approved_by_user_id) REFERENCES users(id)
);

CREATE INDEX idx_promotion_requests_user ON promotion_requests(user_id);
CREATE INDEX idx_promotion_requests_status ON promotion_requests(status);
CREATE INDEX idx_promotion_requests_created ON promotion_requests(created_at DESC);
CREATE INDEX idx_promotion_requests_from_enrollment ON promotion_requests(from_enrollment_id);
CREATE INDEX idx_promotion_requests_approval ON promotion_requests(kyc_verified, risk_approved) WHERE status = 'PENDING';

-- Risk profiles (base risk settings per user)
CREATE TABLE risk_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL UNIQUE,
    base_risk_level kyc_risk_level_enum NOT NULL DEFAULT 'MEDIUM',
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_risk_profiles_level ON risk_profiles(base_risk_level);

-- Risk overrides (temporary risk adjustments)
CREATE TABLE risk_overrides (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    prop_program_id UUID,
    max_leverage NUMERIC(6, 2),
    max_concurrent_positions INTEGER,
    max_notional NUMERIC(24, 8),
    effective_from TIMESTAMPTZ DEFAULT NOW(),
    effective_to TIMESTAMPTZ,
    reason TEXT NOT NULL,
    created_by_user_id UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (prop_program_id) REFERENCES prop_programs(id),
    FOREIGN KEY (created_by_user_id) REFERENCES users(id)
);

CREATE INDEX idx_risk_overrides_user ON risk_overrides(user_id);
CREATE INDEX idx_risk_overrides_program ON risk_overrides(prop_program_id);
CREATE INDEX idx_risk_overrides_effective ON risk_overrides(effective_from, effective_to);
CREATE INDEX idx_risk_overrides_active_null ON risk_overrides(user_id) WHERE effective_to IS NULL;
CREATE INDEX idx_risk_overrides_active_future ON risk_overrides(user_id, effective_to) WHERE effective_to IS NOT NULL;

-- Updated at trigger
CREATE TRIGGER update_risk_profiles_updated_at
    BEFORE UPDATE ON risk_profiles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE promotion_requests IS 'EVAL→FUNDED promotion requests with state machine';
COMMENT ON COLUMN promotion_requests.status IS 'PENDING→APPROVED→WALLET_ISSUED→CAPITAL_ALLOCATED→COMPLETED';
COMMENT ON COLUMN promotion_requests.kyc_verified IS 'Auto-checked from external_kyc_profiles';
COMMENT ON COLUMN promotion_requests.risk_approved IS 'Manual approval by risk team';
COMMENT ON COLUMN promotion_requests.smart_wallet_address IS 'Restricted smart wallet issued by AccountManager';
COMMENT ON COLUMN promotion_requests.capital_allocated_amount IS 'Initial capital allocated to smart wallet';
COMMENT ON TABLE risk_profiles IS 'Base risk settings per user';
COMMENT ON TABLE risk_overrides IS 'Temporary risk limit adjustments (e.g., reduced leverage after violation)';
COMMENT ON COLUMN risk_overrides.effective_to IS 'NULL = permanent override';
