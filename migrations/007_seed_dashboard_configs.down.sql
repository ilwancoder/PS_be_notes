-- 006_seed_dashboard_configs.down.sql
-- Remove seeded dashboard configurations

DELETE FROM dashboard_configs WHERE user_id IN (
    SELECT id FROM users WHERE role IN ('admin', 'user')
);
