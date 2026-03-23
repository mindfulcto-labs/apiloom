CREATE TABLE compliance_violations (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       UUID NOT NULL,
    route_id     UUID NOT NULL,
    guardrail_id UUID NOT NULL REFERENCES guardrails(id) ON DELETE CASCADE,
    detected_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at  TIMESTAMPTZ,
    details      JSONB NOT NULL DEFAULT '{}'  -- snapshot of the violating config
);

CREATE INDEX ON compliance_violations (org_id, resolved_at) WHERE resolved_at IS NULL;
CREATE INDEX ON compliance_violations (route_id);
