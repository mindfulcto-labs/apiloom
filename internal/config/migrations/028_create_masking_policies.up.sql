-- Migration 026: Per-consumer, per-field data masking policies.
-- Policies are loaded at runtime by the security block to apply field-level
-- masking strategies (redact, hash, synthetic, partial_mask) per consumer.

CREATE TABLE IF NOT EXISTS masking_policies (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        UUID NOT NULL,
    consumer_id   UUID NOT NULL,
    field_path    TEXT NOT NULL,
    strategy      VARCHAR(20) NOT NULL CHECK (strategy IN ('redact', 'hash', 'synthetic', 'partial_mask')),
    pii_type      VARCHAR(50) NOT NULL DEFAULT '',
    is_enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, consumer_id, field_path)
);

-- Partial index for the hot path: only active policies are queried at runtime.
CREATE INDEX IF NOT EXISTS idx_masking_policies_org
    ON masking_policies (org_id, consumer_id)
    WHERE is_enabled;
