-- 033_create_baselines.down.sql
DROP INDEX IF EXISTS idx_baselines_computed_at;
DROP INDEX IF EXISTS idx_baselines_lookup;
DROP TABLE IF EXISTS baselines;
