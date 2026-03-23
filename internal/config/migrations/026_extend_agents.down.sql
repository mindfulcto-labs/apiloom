-- Rollback AGT-01 agent governance fields.
ALTER TABLE agents
    DROP COLUMN IF EXISTS autonomy_level,
    DROP COLUMN IF EXISTS max_call_depth,
    DROP COLUMN IF EXISTS allowed_tools;
