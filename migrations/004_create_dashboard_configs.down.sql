-- 004_create_dashboard_configs.down.sql
-- Drop dashboard_configs table and related indexes

DROP INDEX IF EXISTS idx_dashboard_configs_theme;
DROP INDEX IF EXISTS idx_dashboard_configs_updated_at;
DROP INDEX IF EXISTS idx_dashboard_configs_user_id;
DROP TABLE IF EXISTS dashboard_configs;
