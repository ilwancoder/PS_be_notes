-- 004_fix_login_activity_columns.down.sql
-- Rollback column naming changes

-- Drop indexes
DROP INDEX IF EXISTS idx_login_activities_timestamp;
DROP INDEX IF EXISTS idx_login_activities_user_id;

-- Rename login_timestamp back to login_time
ALTER TABLE login_activities 
RENAME COLUMN login_timestamp TO login_time;
