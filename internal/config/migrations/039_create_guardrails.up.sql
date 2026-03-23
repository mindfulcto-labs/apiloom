CREATE TYPE guardrail_rule_type AS ENUM ('required_block', 'forbidden_block', 'required_tag', 'max_timeout_ms');

CREATE TABLE guardrails (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      UUID NOT NULL,
    name        TEXT NOT NULL,
    rule_type   guardrail_rule_type NOT NULL,
    rule_value  TEXT NOT NULL,   -- e.g., block name, tag value, integer as text
    is_enabled  BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON guardrails (org_id, is_enabled);

-- Seed default guardrails for system org (inherited by all orgs)
INSERT INTO guardrails (org_id, name, rule_type, rule_value)
VALUES
  ('00000000-0000-0000-0000-000000000000'::uuid, 'Require JWT auth', 'required_block', 'auth-jwt'),
  ('00000000-0000-0000-0000-000000000000'::uuid, 'Require rate limit', 'required_block', 'ratelimit');
