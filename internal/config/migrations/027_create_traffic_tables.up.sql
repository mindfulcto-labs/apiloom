-- 027_create_traffic_tables.up.sql
-- Traffic observation tables for Phase 2: auto-population from traffic patterns.

-- request_traces: every proxied request, written async off the hot path.
-- id is BIGSERIAL for efficient watermark-based batch reads.
CREATE TABLE IF NOT EXISTS request_traces (
    id              BIGSERIAL PRIMARY KEY,
    org_id          UUID        NOT NULL,
    consumer_id     UUID,                          -- NULL if unauthenticated
    route_id        UUID        NOT NULL,
    method          TEXT        NOT NULL,
    path            TEXT        NOT NULL,
    status          INT         NOT NULL,
    latency_ms      FLOAT       NOT NULL,
    backend_id      UUID,                          -- NULL if no backend mapping
    traced_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed       BOOLEAN     NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_request_traces_pending
    ON request_traces (org_id, processed, traced_at)
    WHERE processed = FALSE;

-- schema_fingerprints: SHA-256 of sorted JSON key paths per (org, method, path).
-- Detects structural drift (field additions/removals) without storing values.
CREATE TABLE IF NOT EXISTS schema_fingerprints (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id            UUID        NOT NULL,
    method            TEXT        NOT NULL,
    path              TEXT        NOT NULL,
    fingerprint       TEXT        NOT NULL,   -- SHA-256 hex
    key_paths         TEXT[]      NOT NULL,   -- sorted JSON key paths
    first_seen        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    observation_count BIGINT      NOT NULL DEFAULT 1,
    CONSTRAINT uq_fingerprint_endpoint UNIQUE (org_id, method, path)
);

-- consumer_profiles: behavioral profile per (org, consumer, route).
-- hourly_buckets: 24-element INT array, index = hour of day (0-23 UTC).
CREATE TABLE IF NOT EXISTS consumer_profiles (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID        NOT NULL,
    consumer_id     UUID        NOT NULL,
    route_id        UUID        NOT NULL,
    request_count   BIGINT      NOT NULL DEFAULT 0,
    error_count     BIGINT      NOT NULL DEFAULT 0,
    avg_latency_ms  FLOAT       NOT NULL DEFAULT 0,
    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    hourly_buckets  INT[]       NOT NULL DEFAULT ARRAY_FILL(0, ARRAY[24]),
    window_start    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_consumer_profile UNIQUE (org_id, consumer_id, route_id)
);

CREATE INDEX IF NOT EXISTS idx_consumer_profiles_lookup
    ON consumer_profiles (org_id, consumer_id);

-- relationships: source->destination observations from traffic.
-- Used by TrafficPopulator (Phase 1) to feed the AGE graph.
-- metadata JSONB carries: observation_count, avg_latency_ms, error_rate, call_count.
-- CREATE TABLE IF NOT EXISTS: Phase 1 may have created a stub version.
CREATE TABLE IF NOT EXISTS relationships (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID        NOT NULL,       -- matches populator query column name
    source_type     TEXT        NOT NULL,
    source_id       UUID        NOT NULL,
    relationship    TEXT        NOT NULL,
    target_type     TEXT        NOT NULL,
    target_id       UUID        NOT NULL,
    metadata        JSONB       NOT NULL DEFAULT '{}',
    first_seen      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_relationship UNIQUE (organization_id, source_id, relationship, target_id)
);

CREATE INDEX IF NOT EXISTS idx_relationships_lookup
    ON relationships (organization_id, source_type, source_id);
