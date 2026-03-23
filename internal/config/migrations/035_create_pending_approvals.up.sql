-- 035_create_pending_approvals.up.sql
-- Creates the pending_approvals table for high-risk agent action queuing.
-- High-risk agent actions are queued here for human review before execution.
-- Approvals expire after 24 hours by default.

CREATE TABLE IF NOT EXISTS pending_approvals (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       UUID NOT NULL,
    agent_id     UUID REFERENCES agents(id) ON DELETE SET NULL,
    action_type  TEXT NOT NULL,
    resource_id  TEXT NOT NULL DEFAULT '',
    risk_level   TEXT NOT NULL CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
    requested_by TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    reason       TEXT NOT NULL DEFAULT '',
    decided_by   TEXT,
    decided_at   TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pending_approvals_org_id ON pending_approvals(org_id);
CREATE INDEX IF NOT EXISTS idx_pending_approvals_agent_id ON pending_approvals(agent_id);
CREATE INDEX IF NOT EXISTS idx_pending_approvals_status ON pending_approvals(status)
    WHERE status = 'pending';
