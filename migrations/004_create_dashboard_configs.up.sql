CREATE TABLE IF NOT EXISTS dashboard_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_interval INTEGER NOT NULL DEFAULT 30,
    widgets_enabled TEXT[] NOT NULL DEFAULT ARRAY['statistics', 'recent_activities', 'user_analytics'],
    theme VARCHAR(10) NOT NULL DEFAULT 'light',
    notifications_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(user_id)
);

CREATE INDEX idx_dashboard_configs_user_id ON dashboard_configs(user_id);
