-- 006_seed_dashboard_configs.up.sql
-- Insert default dashboard configurations for existing admin users

INSERT INTO dashboard_configs (user_id, theme, refresh_interval, widgets, layout, notifications_enabled)
SELECT 
    id,
    'light',
    30,
    '["statistics", "user-analytics", "notes-analytics", "system-health"]'::jsonb,
    'grid',
    true
FROM users 
WHERE role = 'admin'
ON CONFLICT (user_id) DO NOTHING;

-- Insert default config for regular users if any exist
INSERT INTO dashboard_configs (user_id, theme, refresh_interval, widgets, layout, notifications_enabled)
SELECT 
    id,
    'light',
    60,
    '["statistics", "notes-analytics"]'::jsonb,
    'grid',
    true
FROM users 
WHERE role = 'user'
ON CONFLICT (user_id) DO NOTHING;
