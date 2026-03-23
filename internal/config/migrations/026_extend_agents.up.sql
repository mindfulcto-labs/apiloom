-- AGT-01: Add behavioral governance fields to agents table.
-- These fields are required for MCP gateway enforcement (autonomy level, call depth, tool allow-list).
ALTER TABLE agents
    ADD COLUMN IF NOT EXISTS autonomy_level TEXT NOT NULL DEFAULT 'low'
        CHECK (autonomy_level IN ('low', 'medium', 'high')),
    ADD COLUMN IF NOT EXISTS max_call_depth  INT  NOT NULL DEFAULT 10
        CHECK (max_call_depth > 0 AND max_call_depth <= 100),
    ADD COLUMN IF NOT EXISTS allowed_tools   TEXT[] NOT NULL DEFAULT '{}';
