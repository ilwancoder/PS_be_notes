-- 008_create_dashboard_widgets.down.sql
-- Drop dashboard_widgets table and related indexes

DROP INDEX IF EXISTS idx_dashboard_widgets_type;
DROP INDEX IF EXISTS idx_dashboard_widgets_active;
DROP INDEX IF EXISTS idx_dashboard_widgets_name;
DROP TABLE IF EXISTS dashboard_widgets;
