-- 034_create_intelligence_indexes.down.sql
DROP INDEX IF EXISTS idx_baselines_entity;
DROP INDEX IF EXISTS idx_baselines_computed_at_sorted;
DROP INDEX IF EXISTS idx_config_versions_created_at;
DROP INDEX IF EXISTS idx_anomalies_detected_at;
