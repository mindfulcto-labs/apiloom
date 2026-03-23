CREATE TYPE healing_risk_level AS ENUM ('low', 'medium', 'high', 'critical');
CREATE TYPE healing_state AS ENUM ('proposed', 'approved', 'executing', 'completed', 'failed', 'escalated');

CREATE TABLE healing_pipeline_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         UUID NOT NULL,
    anomaly_id     UUID NOT NULL,              -- references anomaly being healed
    action_type    TEXT NOT NULL,              -- e.g., 'cert_rotation', 'config_revert_minor'
    risk_level     healing_risk_level NOT NULL,
    state          healing_state NOT NULL DEFAULT 'proposed',
    evidence       JSONB NOT NULL DEFAULT '{}', -- root cause chain, metrics snapshot
    proposed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at    TIMESTAMPTZ,
    approved_by    UUID,                       -- user ID if manually approved
    executed_at    TIMESTAMPTZ,
    completed_at   TIMESTAMPTZ,
    error_message  TEXT,
    learned_at     TIMESTAMPTZ                -- when baselines were updated post-execution
);

CREATE INDEX ON healing_pipeline_events (org_id);
CREATE INDEX ON healing_pipeline_events (state) WHERE state IN ('proposed', 'approved', 'executing');
