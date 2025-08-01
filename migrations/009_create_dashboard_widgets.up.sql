-- 008_create_dashboard_widgets.up.sql
-- Create dashboard_widgets table for storing available widget configurations

CREATE TABLE IF NOT EXISTS dashboard_widgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    component_type VARCHAR(50) NOT NULL,
    default_config JSONB DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    min_refresh_interval INTEGER NOT NULL DEFAULT 30,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_dashboard_widgets_name ON dashboard_widgets(name);
CREATE INDEX IF NOT EXISTS idx_dashboard_widgets_active ON dashboard_widgets(is_active);
CREATE INDEX IF NOT EXISTS idx_dashboard_widgets_type ON dashboard_widgets(component_type);

-- Insert default widget configurations
INSERT INTO dashboard_widgets (name, display_name, description, component_type, default_config, min_refresh_interval) VALUES
('statistics', 'System Statistics', 'Display overall system statistics and metrics', 'chart', '{"chartType": "bar", "showLegend": true}', 30),
('user-analytics', 'User Analytics', 'User registration and activity analytics', 'analytics', '{"timeRange": "7d", "showTrends": true}', 60),
('notes-analytics', 'Notes Analytics', 'Notes creation and modification statistics', 'analytics', '{"timeRange": "30d", "groupBy": "day"}', 60),
('system-health', 'System Health', 'Monitor system health and performance', 'status', '{"showUptime": true, "showMemory": true}', 15),
('recent-activities', 'Recent Activities', 'Display recent system activities', 'list', '{"maxItems": 10, "showTimestamp": true}', 30);
