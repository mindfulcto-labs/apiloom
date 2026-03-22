-- Per-organization Key Encryption Keys for envelope encryption of secrets at rest.
-- wrapped_kek stores the org master key encrypted with the platform root key.
-- key_id is a hex prefix of the wrapped key for identification without exposing the key.
-- Never log or expose wrapped_kek values.
CREATE TABLE org_kek (
    org_id      UUID        NOT NULL,
    wrapped_kek BYTEA       NOT NULL,
    key_id      TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    rotated_at  TIMESTAMPTZ,
    PRIMARY KEY (org_id)
);

CREATE INDEX idx_org_kek_org_id ON org_kek (org_id);

COMMENT ON TABLE org_kek IS
    'Per-organization Key Encryption Keys for envelope encryption of secrets at rest.
     wrapped_kek stores the org master key encrypted with the platform root key.
     Never log or expose wrapped_kek values.';
