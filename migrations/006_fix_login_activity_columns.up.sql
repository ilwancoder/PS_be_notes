-- 004_fix_login_activity_columns.up.sql
-- Fix column naming inconsistency in login_activities table

-- Rename login_time to timestamp for consistency
ALTER TABLE login_activities 
RENAME COLUMN login_time TO timestamp;

-- Add index for better query performance
CREATE INDEX IF NOT EXISTS idx_login_activities_user_id ON login_activities(user_id);
CREATE INDEX IF NOT EXISTS idx_login_activities_timestamp ON login_activities(timestamp);
