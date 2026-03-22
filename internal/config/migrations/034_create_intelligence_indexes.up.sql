-- 034_create_intelligence_indexes.up.sql
-- Performance indexes for intelligence API endpoints (< 2s SLA requirement INT-12).

-- Primary lookup index for baselines (org + entity type + entity ID).
-- Already created in 033, but adding IF NOT EXISTS for idempotency.
CREATE INDEX IF NOT EXISTS idx_baselines_entity ON baselines(org_id, entity_type, entity_id);

-- Sorted index for time-based queries on baselines.
CREATE INDEX IF NOT EXISTS idx_baselines_computed_at_sorted ON baselines(org_id, computed_at DESC);

-- Config versions timestamp index for correlation queries.
CREATE INDEX IF NOT EXISTS idx_config_versions_created_at ON config_versions(organization_id, created_at DESC);

-- Conditional anomalies index (only if the table exists).
DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'anomalies'
  ) THEN
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_anomalies_detected_at ON anomalies(detected_at DESC, org_id)';
  END IF;
END $$;
