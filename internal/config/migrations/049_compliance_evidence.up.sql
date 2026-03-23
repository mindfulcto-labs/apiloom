-- Compliance evidence table: stores each control evaluation result as evidence.
CREATE TABLE IF NOT EXISTS compliance_evidence (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    control_id    TEXT NOT NULL,
    framework     TEXT NOT NULL,
    status        TEXT NOT NULL CHECK (status IN ('passing', 'failing', 'error', 'not_applicable')),
    score         REAL NOT NULL,
    evidence_json JSONB NOT NULL DEFAULT '[]',
    evaluated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS compliance_evidence_framework_evaluated_at
    ON compliance_evidence (framework, evaluated_at DESC);

-- Compliance scores table: latest readiness score per framework (upserted after each run).
CREATE TABLE IF NOT EXISTS compliance_scores (
    framework  TEXT PRIMARY KEY,
    score      REAL NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
