-- =============================================================================
-- AccountManager: Rollback Promotion Requests & Risk Profiles
-- =============================================================================

DROP TRIGGER IF EXISTS update_risk_profiles_updated_at ON risk_profiles;
DROP TABLE IF EXISTS risk_overrides;
DROP TABLE IF EXISTS risk_profiles;
DROP TABLE IF EXISTS promotion_requests;
DROP TYPE IF EXISTS promotion_status_enum;
