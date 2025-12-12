-- =============================================================================
-- AccountManager: User Flags, Events, & Preferences
-- =============================================================================

-- User flag types (moderation & abuse)
CREATE TYPE user_flag_type_enum AS ENUM (
    'ABUSE_REPORT', 'SUSPICIOUS_ACTIVITY', 'MANUAL_BAN', 
    'RULE_VIOLATION', 'CHARGEBACK', 'OTHER'
);

CREATE TYPE user_flag_severity_enum AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');
CREATE TYPE user_flag_status_enum AS ENUM ('OPEN', 'INVESTIGATING', 'RESOLVED', 'DISMISSED');

-- User flags (moderation & compliance)
CREATE TABLE user_flags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    flag_type user_flag_type_enum NOT NULL,
    severity user_flag_severity_enum NOT NULL DEFAULT 'MEDIUM',
    status user_flag_status_enum NOT NULL DEFAULT 'OPEN',
    description TEXT NOT NULL,
    resolution_notes TEXT,
    created_by_user_id UUID,
    resolved_by_user_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (created_by_user_id) REFERENCES users(id),
    FOREIGN KEY (resolved_by_user_id) REFERENCES users(id)
);

CREATE INDEX idx_user_flags_user ON user_flags(user_id);
CREATE INDEX idx_user_flags_status ON user_flags(status);
CREATE INDEX idx_user_flags_severity ON user_flags(severity);
CREATE INDEX idx_user_flags_type ON user_flags(flag_type);
CREATE INDEX idx_user_flags_created ON user_flags(created_at DESC);

-- Internal event types (audit log)
CREATE TYPE internal_event_type_enum AS ENUM (
    'USER_CREATED', 'USER_UPDATED', 'USER_DELETED',
    'WALLET_LINKED', 'WALLET_UNLINKED',
    'TRADER_ACCOUNT_CREATED', 'TRADER_ACCOUNT_LINKED',
    'PROGRAM_ENROLLMENT_CREATED', 'PROGRAM_ENROLLMENT_UPDATED',
    'PROMOTION_REQUEST_CREATED', 'PROMOTION_REQUEST_APPROVED', 'PROMOTION_REQUEST_REJECTED',
    'KYC_STATUS_UPDATED', 'RISK_OVERRIDE_CREATED',
    'USER_FLAG_CREATED', 'USER_FLAG_RESOLVED',
    'ADMIN_ACTION', 'SYSTEM_EVENT'
);

-- Internal events (audit log for all user actions)
CREATE TABLE internal_events (
    id BIGSERIAL PRIMARY KEY,
    event_type internal_event_type_enum NOT NULL,
    user_id UUID,
    actor_user_id UUID,
    aggregate_type VARCHAR(50),
    aggregate_id VARCHAR(100),
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (actor_user_id) REFERENCES users(id)
);

CREATE INDEX idx_internal_events_type ON internal_events(event_type);
CREATE INDEX idx_internal_events_user ON internal_events(user_id);
CREATE INDEX idx_internal_events_actor ON internal_events(actor_user_id);
CREATE INDEX idx_internal_events_created ON internal_events(created_at DESC);
CREATE INDEX idx_internal_events_aggregate ON internal_events(aggregate_type, aggregate_id);

-- User preferences
CREATE TABLE user_preferences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL UNIQUE,
    notification_email BOOLEAN DEFAULT TRUE,
    notification_push BOOLEAN DEFAULT TRUE,
    notification_sms BOOLEAN DEFAULT FALSE,
    theme VARCHAR(20) DEFAULT 'dark',
    language VARCHAR(10) DEFAULT 'en',
    timezone VARCHAR(50) DEFAULT 'UTC',
    preferences_json JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_user_preferences_user ON user_preferences(user_id);

-- Updated at trigger
CREATE TRIGGER update_user_preferences_updated_at
    BEFORE UPDATE ON user_preferences
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE user_flags IS 'Moderation flags for abuse reports, suspicious activity, etc.';
COMMENT ON COLUMN user_flags.created_by_user_id IS 'Admin/operator who created the flag (NULL for automated)';
COMMENT ON TABLE internal_events IS 'Audit log for all user actions and system events';
COMMENT ON COLUMN internal_events.user_id IS 'Subject user (who the event is about)';
COMMENT ON COLUMN internal_events.actor_user_id IS 'Actor (who triggered the event)';
COMMENT ON COLUMN internal_events.aggregate_type IS 'Entity type: user, wallet, enrollment, etc.';
COMMENT ON COLUMN internal_events.aggregate_id IS 'Entity UUID';
COMMENT ON TABLE user_preferences IS 'User settings and preferences';
COMMENT ON COLUMN user_preferences.preferences_json IS 'Flexible JSON for additional preferences';
