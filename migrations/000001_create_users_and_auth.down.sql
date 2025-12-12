-- =============================================================================
-- AccountManager: Rollback Users & Authentication
-- =============================================================================

DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS user_auth_providers;
DROP TABLE IF EXISTS auth_providers;
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS auth_provider_type_enum;
DROP TYPE IF EXISTS user_role_enum;
DROP TYPE IF EXISTS user_status_enum;
