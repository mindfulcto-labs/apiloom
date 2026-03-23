CREATE TABLE golden_path_templates (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       UUID NOT NULL,
    name         TEXT NOT NULL,
    slug         TEXT NOT NULL,              -- e.g., 'rest-api-standard'
    description  TEXT NOT NULL DEFAULT '',
    blocks       JSONB NOT NULL DEFAULT '[]', -- [{name, config_override}]
    defaults     JSONB NOT NULL DEFAULT '{}', -- {timeout_ms, rate_limit_rpm, ...}
    is_builtin   BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, slug)
);

CREATE INDEX ON golden_path_templates (org_id);

-- Seed three built-in templates (org_id = 00000000-... means system/global)
INSERT INTO golden_path_templates (id, org_id, name, slug, description, blocks, defaults, is_builtin)
VALUES
  (gen_random_uuid(),
   '00000000-0000-0000-0000-000000000000'::uuid,
   'Standard REST API',
   'rest-api-standard',
   'Auth + rate limit + CORS + size limit. Suitable for public-facing REST APIs.',
   '[{"name":"auth-jwt","config":{}},{"name":"ratelimit","config":{"requests_per_minute":1000}},{"name":"cors","config":{}},{"name":"sizelimit","config":{"max_body_bytes":10485760}}]',
   '{"timeout_ms":30000,"strip_auth_header":true}',
   true),
  (gen_random_uuid(),
   '00000000-0000-0000-0000-000000000000'::uuid,
   'AI Agent API',
   'ai-agent-api',
   'Auth + rate limit + AI proxy + size limit. Suitable for LLM-backed agent endpoints.',
   '[{"name":"auth-jwt","config":{}},{"name":"ratelimit","config":{"requests_per_minute":100}},{"name":"aiproxy","config":{"enforce_budget":true}},{"name":"sizelimit","config":{"max_body_bytes":1048576}}]',
   '{"timeout_ms":120000,"strip_auth_header":true}',
   true),
  (gen_random_uuid(),
   '00000000-0000-0000-0000-000000000000'::uuid,
   'Internal Service',
   'internal-service',
   'mTLS + rate limit. No CORS. Internal service-to-service only.',
   '[{"name":"mtls","config":{}},{"name":"ratelimit","config":{"requests_per_minute":5000}}]',
   '{"timeout_ms":10000,"strip_auth_header":false}',
   true);
