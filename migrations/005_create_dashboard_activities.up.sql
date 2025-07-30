CREATE TABLE IF NOT EXISTS dashboard_activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    details JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_dashboard_activities_type ON dashboard_activities(type);
CREATE INDEX idx_dashboard_activities_timestamp ON dashboard_activities(timestamp);
CREATE INDEX idx_dashboard_activities_user_id ON dashboard_activities(user_id);

-- Insert some sample activities for testing
INSERT INTO dashboard_activities (type, description, user_id, timestamp) VALUES
('user_registration', 'New user registered', NULL, NOW() - INTERVAL '1 hour'),
('note_created', 'Note created', NULL, NOW() - INTERVAL '2 hours'),
('user_login', 'User logged in', NULL, NOW() - INTERVAL '30 minutes'),
('note_updated', 'Note updated', NULL, NOW() - INTERVAL '15 minutes'),
('user_registration', 'New user registered', NULL, NOW() - INTERVAL '3 hours');
