-- 049_feature_flags.up.sql
-- Creates feature_flags and feature_flag_overrides tables for the FeatureFlagBlock.
-- Supports per-org, per-environment boolean flags with percentage rollout.
-- Migration 049 (sequential after 048_marketplace_products).

CREATE TABLE IF NOT EXISTS feature_flags (
    key         TEXT NOT NULL,
    org_id      TEXT,
    environment TEXT,
    enabled     BOOLEAN NOT NULL DEFAULT true,
    rollout     REAL NOT NULL DEFAULT 1.0 CHECK (rollout >= 0.0 AND rollout <= 1.0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (key, COALESCE(org_id, ''), COALESCE(environment, ''))
);

CREATE TABLE IF NOT EXISTS feature_flag_overrides (
    flag_key    TEXT NOT NULL,
    entity_id   TEXT NOT NULL, -- consumer_id or agent_id
    enabled     BOOLEAN NOT NULL,
    PRIMARY KEY (flag_key, entity_id)
);

-- Index for fast lookup by org/env context.
CREATE INDEX IF NOT EXISTS idx_feature_flags_org_env
    ON feature_flags (org_id, environment)
    WHERE org_id IS NOT NULL;

-- Index for override lookups by entity.
CREATE INDEX IF NOT EXISTS idx_feature_flag_overrides_entity
    ON feature_flag_overrides (entity_id);
