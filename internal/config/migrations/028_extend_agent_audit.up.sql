-- AGT-09: Add tool_name and token_cost columns to agent_audit_log for decision chain audit.
ALTER TABLE agent_audit_log
    ADD COLUMN IF NOT EXISTS tool_name  TEXT,
    ADD COLUMN IF NOT EXISTS token_cost DOUBLE PRECISION;

-- Index for fast audit queries by tool name.
CREATE INDEX IF NOT EXISTS idx_agent_audit_log_tool_name
    ON agent_audit_log(tool_name)
    WHERE tool_name IS NOT NULL;
