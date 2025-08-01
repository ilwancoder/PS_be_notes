/* ——————————————————— EXTENSION & ENUMS ——————————————————— */
CREATE EXTENSION IF NOT EXISTS pgcrypto;          -- gen_random_uuid()

DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'user_role') THEN
        CREATE TYPE user_role AS ENUM ('admin','user');
    END IF;
END $$;

DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'activity_type') THEN
        CREATE TYPE activity_type AS ENUM (
            'user_login',
            'user_logout', 
            'user_register',
            'user_created',
            'user_updated',
            'user_deleted',
            'user_role_changed',
            'note_created',
            'note_updated',
            'note_deleted',
            'dashboard_config_updated',
            'system_health_check',
            'admin_action'
        );
    END IF;
END $$;

/* ——————————————————— USERS ——————————————————— */
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  role user_role DEFAULT 'user',
  status VARCHAR(20) NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— NOTES ——————————————————— */
CREATE TABLE IF NOT EXISTS notes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title VARCHAR(200) NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— LOGIN ACTIVITIES ——————————————————— */
CREATE TABLE IF NOT EXISTS login_activities (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  login_timestamp TIMESTAMPTZ DEFAULT NOW(),
  user_agent TEXT NOT NULL,
  ip INET,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— DASHBOARD CONFIGURATIONS ——————————————————— */
CREATE TABLE IF NOT EXISTS dashboard_configs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  theme VARCHAR(20) NOT NULL DEFAULT 'dark' CHECK (theme IN ('light', 'dark')),
  refresh_interval INTEGER NOT NULL DEFAULT 30 CHECK (refresh_interval >= 10 AND refresh_interval <= 300),
  widgets JSONB NOT NULL DEFAULT '["statistics", "user_analytics", "notes_analytics", "system_health"]'::jsonb,
  layout VARCHAR(20) NOT NULL DEFAULT 'grid' CHECK (layout IN ('grid', 'list')),
  notifications_enabled BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— DASHBOARD ACTIVITIES ——————————————————— */
CREATE TABLE IF NOT EXISTS dashboard_activities (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  type VARCHAR(50) NOT NULL,
  description TEXT NOT NULL,
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  timestamp TIMESTAMPTZ DEFAULT NOW(),
  details JSONB DEFAULT '{}',
  created_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— ACTIVITY LOGS ——————————————————— */
CREATE TABLE IF NOT EXISTS activity_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  user_email VARCHAR(255),
  activity_type activity_type NOT NULL,
  description TEXT NOT NULL,
  ip_address INET,
  user_agent TEXT,
  details JSONB DEFAULT '{}',
  created_at TIMESTAMPTZ DEFAULT NOW()
);

/* ——————————————————— INDEXES ——————————————————— */
-- Notes indexes
CREATE INDEX IF NOT EXISTS idx_notes_user ON notes(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at DESC);

-- Login activities indexes
CREATE INDEX IF NOT EXISTS idx_login_activities_user ON login_activities(user_id, login_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_login_activities_timestamp ON login_activities(login_timestamp DESC);

-- Dashboard configs indexes
CREATE INDEX IF NOT EXISTS idx_dashboard_configs_user_id ON dashboard_configs(user_id);
CREATE INDEX IF NOT EXISTS idx_dashboard_configs_updated_at ON dashboard_configs(updated_at);
CREATE INDEX IF NOT EXISTS idx_dashboard_configs_theme ON dashboard_configs(theme);

-- Dashboard activities indexes
CREATE INDEX IF NOT EXISTS idx_dashboard_activities_type ON dashboard_activities(type);
CREATE INDEX IF NOT EXISTS idx_dashboard_activities_timestamp ON dashboard_activities(timestamp);
CREATE INDEX IF NOT EXISTS idx_dashboard_activities_user_id ON dashboard_activities(user_id);

-- Activity logs indexes
CREATE INDEX IF NOT EXISTS idx_activity_logs_user ON activity_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_type ON activity_logs(activity_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at ON activity_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_email ON activity_logs(user_email);
CREATE INDEX IF NOT EXISTS idx_activity_logs_details ON activity_logs USING GIN (details);

/* ——————————————————— UNIQUE CONSTRAINTS ——————————————————— */
-- Ensure one dashboard config per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_dashboard_configs_user_unique ON dashboard_configs(user_id);

/* ——————————————————— SAMPLE DATA ——————————————————— */
-- Insert sample dashboard activities for testing
INSERT INTO dashboard_activities (type, description, user_id, timestamp) VALUES
('user_registration', 'New user registered', NULL, NOW() - INTERVAL '1 hour'),
('note_created', 'Note created', NULL, NOW() - INTERVAL '2 hours'),
('user_login', 'User logged in', NULL, NOW() - INTERVAL '30 minutes'),
('note_updated', 'Note updated', NULL, NOW() - INTERVAL '15 minutes'),
('user_registration', 'New user registered', NULL, NOW() - INTERVAL '3 hours')
ON CONFLICT DO NOTHING;
