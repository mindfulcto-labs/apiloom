-- AGT-06: MCP per-agent-per-tool sliding window rate limit counters.
-- UNLOGGED: rate limit counters. Acceptable data loss on crash (they reset anyway).
CREATE UNLOGGED TABLE IF NOT EXISTS mcp_rate_limits (
    id         BIGSERIAL    PRIMARY KEY,
    agent_id   UUID         NOT NULL,
    tool_name  TEXT         NOT NULL,
    org_id     UUID         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Fast lookup for sliding window count by agent+tool in time range.
CREATE INDEX idx_mcp_rate_limits_agent_tool_time
    ON mcp_rate_limits(agent_id, tool_name, created_at);
