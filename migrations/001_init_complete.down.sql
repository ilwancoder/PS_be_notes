/* ——————————————————— DROP INDEXES ——————————————————— */
-- Activity logs indexes
DROP INDEX IF EXISTS idx_activity_logs_details;
DROP INDEX IF EXISTS idx_activity_logs_email;
DROP INDEX IF EXISTS idx_activity_logs_created_at;
DROP INDEX IF EXISTS idx_activity_logs_type;
DROP INDEX IF EXISTS idx_activity_logs_user;

-- Dashboard activities indexes
DROP INDEX IF EXISTS idx_dashboard_activities_user_id;
DROP INDEX IF EXISTS idx_dashboard_activities_timestamp;
DROP INDEX IF EXISTS idx_dashboard_activities_type;

-- Dashboard configs indexes
DROP INDEX IF EXISTS idx_dashboard_configs_user_unique;
DROP INDEX IF EXISTS idx_dashboard_configs_theme;
DROP INDEX IF EXISTS idx_dashboard_configs_updated_at;
DROP INDEX IF EXISTS idx_dashboard_configs_user_id;

-- Login activities indexes
DROP INDEX IF EXISTS idx_login_activities_timestamp;
DROP INDEX IF EXISTS idx_login_activities_user;

-- Notes indexes
DROP INDEX IF EXISTS idx_notes_created_at;
DROP INDEX IF EXISTS idx_notes_user;

/* ——————————————————— DROP TABLES ——————————————————— */
-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS activity_logs;
DROP TABLE IF EXISTS dashboard_activities;
DROP TABLE IF EXISTS dashboard_configs;
DROP TABLE IF EXISTS login_activities;
DROP TABLE IF EXISTS notes;
DROP TABLE IF EXISTS users;

/* ——————————————————— DROP ENUMS ——————————————————— */
DROP TYPE IF EXISTS activity_type;
DROP TYPE IF EXISTS user_role;

/* ——————————————————— DROP EXTENSIONS ——————————————————— */
-- Note: We don't drop pgcrypto as it might be used by other applications
-- DROP EXTENSION IF EXISTS pgcrypto;
