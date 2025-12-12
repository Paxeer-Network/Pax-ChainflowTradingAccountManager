-- =============================================================================
-- AccountManager: Rollback Prop Programs & Enrollments
-- =============================================================================

DROP TRIGGER IF EXISTS update_user_program_enrollments_updated_at ON user_program_enrollments;
DROP TRIGGER IF EXISTS update_prop_programs_updated_at ON prop_programs;
DROP TABLE IF EXISTS user_program_enrollments;
DROP TABLE IF EXISTS prop_program_versions;
DROP TABLE IF EXISTS prop_programs;
DROP TYPE IF EXISTS enrollment_status_enum;
DROP TYPE IF EXISTS prop_program_status_enum;
