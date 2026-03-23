-- Rollback AGT-09 audit trail extension.
DROP INDEX IF EXISTS idx_agent_audit_log_tool_name;
ALTER TABLE agent_audit_log
    DROP COLUMN IF EXISTS tool_name,
    DROP COLUMN IF EXISTS token_cost;
