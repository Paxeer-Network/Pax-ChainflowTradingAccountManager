-- =============================================================================
-- AccountManager: Rollback KYC Providers & Profiles
-- =============================================================================

DROP TRIGGER IF EXISTS update_external_kyc_profiles_updated_at ON external_kyc_profiles;
DROP TABLE IF EXISTS external_kyc_profiles;
DROP TABLE IF EXISTS kyc_providers;
DROP TYPE IF EXISTS kyc_risk_level_enum;
DROP TYPE IF EXISTS kyc_status_enum;
