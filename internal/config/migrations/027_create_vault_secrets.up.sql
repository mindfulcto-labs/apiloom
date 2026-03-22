-- 027_create_vault_secrets.up.sql
-- Credential vault: stores AES-256-GCM encrypted secrets per org.
-- The plaintext is never stored; only ciphertext and the per-encryption nonce are persisted.

CREATE TABLE vault_secrets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    name            TEXT NOT NULL,
    encrypted_value TEXT NOT NULL,  -- hex-encoded AES-256-GCM ciphertext
    nonce           TEXT NOT NULL,  -- hex-encoded 12-byte GCM nonce
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, name)
);

CREATE INDEX idx_vault_secrets_org ON vault_secrets (org_id, name);
