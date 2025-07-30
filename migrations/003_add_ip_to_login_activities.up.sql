-- 003_add_ip_to_login_activities.up.sql

ALTER TABLE login_activities
ADD COLUMN IF NOT EXISTS ip TEXT NOT NULL;
