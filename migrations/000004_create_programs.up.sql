-- =============================================================================
-- AccountManager: Prop Programs & Enrollments
-- =============================================================================

-- Prop program status
CREATE TYPE prop_program_status_enum AS ENUM ('ACTIVE', 'PAUSED', 'ARCHIVED');

-- Prop programs (EVAL and FUNDED programs)
CREATE TABLE prop_programs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100) NOT NULL,
    description TEXT,
    program_mode VARCHAR(20) NOT NULL CHECK (program_mode IN ('EVAL', 'FUNDED')),
    status prop_program_status_enum NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Seed default programs
INSERT INTO prop_programs (code, display_name, program_mode, description) VALUES
    ('EVAL_CLASSIC', 'Classic Evaluation', 'EVAL', 'Standard 2-phase evaluation program'),
    ('EVAL_ACCELERATED', 'Accelerated Evaluation', 'EVAL', 'Fast-track 1-phase evaluation'),
    ('PROPDAO_FUNDED', 'PropDAO Funded Account', 'FUNDED', 'On-chain funded trading with real capital');

-- Program versions (versioned rules with effective dates)
CREATE TABLE prop_program_versions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    prop_program_id UUID NOT NULL,
    version VARCHAR(20) NOT NULL,
    rules_json JSONB NOT NULL,
    effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to TIMESTAMPTZ,
    created_by_user_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (prop_program_id, version),
    FOREIGN KEY (prop_program_id) REFERENCES prop_programs(id) ON DELETE CASCADE,
    FOREIGN KEY (created_by_user_id) REFERENCES users(id)
);

CREATE INDEX idx_program_versions_program ON prop_program_versions(prop_program_id);
CREATE INDEX idx_program_versions_effective ON prop_program_versions(effective_from, effective_to);
CREATE INDEX idx_program_versions_current ON prop_program_versions(prop_program_id, effective_to) WHERE effective_to IS NULL;

-- Enrollment status
CREATE TYPE enrollment_status_enum AS ENUM (
    'ACTIVE', 'COMPLETED', 'FAILED', 'CANCELLED', 'PROMOTED'
);

-- User program enrollments
CREATE TABLE user_program_enrollments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    prop_program_id UUID NOT NULL,
    prop_program_version_id UUID NOT NULL,
    trader_account_id UUID NOT NULL,
    status enrollment_status_enum NOT NULL DEFAULT 'ACTIVE',
    enrolled_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (prop_program_id) REFERENCES prop_programs(id),
    FOREIGN KEY (prop_program_version_id) REFERENCES prop_program_versions(id)
);

CREATE INDEX idx_enrollments_user ON user_program_enrollments(user_id);
CREATE INDEX idx_enrollments_program ON user_program_enrollments(prop_program_id);
CREATE INDEX idx_enrollments_trader ON user_program_enrollments(trader_account_id);
CREATE INDEX idx_enrollments_status ON user_program_enrollments(status);
CREATE INDEX idx_enrollments_enrolled ON user_program_enrollments(enrolled_at DESC);

-- Updated at triggers
CREATE TRIGGER update_prop_programs_updated_at
    BEFORE UPDATE ON prop_programs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_program_enrollments_updated_at
    BEFORE UPDATE ON user_program_enrollments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE prop_programs IS 'Available trading programs (EVAL for evaluation, FUNDED for real capital)';
COMMENT ON COLUMN prop_programs.program_mode IS 'EVAL=synthetic trading, FUNDED=on-chain real capital';
COMMENT ON TABLE prop_program_versions IS 'Versioned program rules (risk limits, targets, etc.)';
COMMENT ON COLUMN prop_program_versions.rules_json IS 'Program configuration: max_drawdown, profit_target, leverage, etc.';
COMMENT ON COLUMN prop_program_versions.effective_to IS 'NULL = current version';
COMMENT ON TABLE user_program_enrollments IS 'User enrollments in trading programs';
COMMENT ON COLUMN user_program_enrollments.trader_account_id IS 'FK to public_ledger.trader_accounts.id';
COMMENT ON COLUMN user_program_enrollments.status IS 'ACTIVE=trading, COMPLETED=passed, FAILED=violated rules, PROMOTED=moved to FUNDED';
