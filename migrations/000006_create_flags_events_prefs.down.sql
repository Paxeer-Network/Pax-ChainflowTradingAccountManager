-- =============================================================================
-- AccountManager: Rollback User Flags, Events, & Preferences
-- =============================================================================

DROP TRIGGER IF EXISTS update_user_preferences_updated_at ON user_preferences;
DROP TABLE IF EXISTS user_preferences;
DROP TABLE IF EXISTS internal_events;
DROP TABLE IF EXISTS user_flags;
DROP TYPE IF EXISTS internal_event_type_enum;
DROP TYPE IF EXISTS user_flag_status_enum;
DROP TYPE IF EXISTS user_flag_severity_enum;
DROP TYPE IF EXISTS user_flag_type_enum;
