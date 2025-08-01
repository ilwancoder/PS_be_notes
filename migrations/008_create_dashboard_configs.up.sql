-- 005_create_dashboard_configs.up.sql
-- Create dashboard_configs table for storing user dashboard preferences

CREATE TABLE IF NOT EXISTS dashboard_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    theme VARCHAR(20) NOT NULL DEFAULT 'light' CHECK (theme IN ('light', 'dark')),
    refresh_interval INTEGER NOT NULL DEFAULT 30 CHECK (refresh_interval >= 10 AND refresh_interval <= 300),
    widgets JSONB NOT NULL DEFAULT '["statistics", "user-analytics", "notes-analytics", "system-health"]'::jsonb,
    layout VARCHAR(20) NOT NULL DEFAULT 'grid' CHECK (layout IN ('grid', 'list')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Ensure one config per user
    UNIQUE(user_id)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_dashboard_configs_user_id ON dashboard_configs(user_id);
CREATE INDEX IF NOT EXISTS idx_dashboard_configs_updated_at ON dashboard_configs(updated_at);

-- Insert default config for existing admin users
INSERT INTO dashboard_configs (user_id, theme, refresh_interval, widgets, layout)
SELECT 
    id,
    'light',
    30,
    '["statistics", "user-analytics", "notes-analytics", "system-health"]'::jsonb,
    'grid'
FROM users 
WHERE role = 'admin'
ON CONFLICT (user_id) DO NOTHING;
