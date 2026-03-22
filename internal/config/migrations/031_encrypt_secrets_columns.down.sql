ALTER TABLE api_keys DROP COLUMN IF EXISTS encrypted_key_blob;
ALTER TABLE ai_models DROP COLUMN IF EXISTS encrypted_provider_key_blob;
