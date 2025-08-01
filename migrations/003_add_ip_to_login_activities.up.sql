-- 003_add_ip_to_login_activities.up.sql

ALTER TABLE login_activities
ADD COLUMN IF NOT EXISTS ip TEXT;

UPDATE login_activities
SET ip = '0.0.0.0'
WHERE ip IS NULL;

ALTER TABLE login_activities
ALTER COLUMN ip SET NOT NULL;
