-- 033_create_baselines.up.sql
-- Statistical baselines for per-route and per-consumer anomaly detection.
-- Pre-computed by a background job every 30 minutes using 24-hour windows.

CREATE TABLE IF NOT EXISTS baselines (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    entity_type     TEXT NOT NULL CHECK (entity_type IN ('route', 'consumer')),
    entity_id       UUID NOT NULL,
    metric          TEXT NOT NULL,
    p50             DOUBLE PRECISION,
    p95             DOUBLE PRECISION,
    p99             DOUBLE PRECISION,
    mean            DOUBLE PRECISION NOT NULL,
    std_dev         DOUBLE PRECISION NOT NULL,
    sample_count    INTEGER NOT NULL,
    window_hours    INTEGER NOT NULL DEFAULT 24,
    computed_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, entity_type, entity_id, metric, window_hours)
);

CREATE INDEX IF NOT EXISTS idx_baselines_lookup ON baselines(org_id, entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_baselines_computed_at ON baselines(computed_at DESC);
