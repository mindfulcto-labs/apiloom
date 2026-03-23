-- Platform configuration key-value store.
-- Persists operator-level settings that live outside per-org configuration.
-- Examples: OTel export endpoint, backup settings, self-monitoring thresholds.
CREATE TABLE IF NOT EXISTS platform_config (
    key        TEXT PRIMARY KEY,
    value      JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
