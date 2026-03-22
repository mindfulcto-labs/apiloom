-- Nullable jsonb columns allow gradual migration of existing secrets.
-- NULL means plaintext value still used (read from original column).
-- Non-NULL means encrypted blob; original column value should be treated as stale.

ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS encrypted_key_blob JSONB;

ALTER TABLE ai_models
    ADD COLUMN IF NOT EXISTS encrypted_provider_key_blob JSONB;

COMMENT ON COLUMN api_keys.encrypted_key_blob IS
    'Envelope-encrypted API key. When non-NULL, supersedes the plaintext api_key_hash column for secret storage.';

COMMENT ON COLUMN ai_models.encrypted_provider_key_blob IS
    'Envelope-encrypted provider API key. When non-NULL, supersedes plaintext provider_api_key.';
