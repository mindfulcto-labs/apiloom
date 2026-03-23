-- obs_metrics_agg: pre-aggregated 1-minute buckets written by controlplane background worker
CREATE TABLE IF NOT EXISTS obs_metrics_agg (
    id               BIGSERIAL   PRIMARY KEY,
    org_id           UUID        NOT NULL,
    bucket_time      TIMESTAMPTZ NOT NULL,
    route_id         UUID,
    consumer_id      UUID,
    method           TEXT,
    status_code      INTEGER,
    request_count    BIGINT      NOT NULL DEFAULT 0,
    error_count      BIGINT      NOT NULL DEFAULT 0,
    latency_p50_ms   FLOAT8,
    latency_p95_ms   FLOAT8,
    latency_p99_ms   FLOAT8,
    total_latency_ms FLOAT8      NOT NULL DEFAULT 0,
    ai_provider      TEXT,
    ai_model         TEXT,
    ai_cost_usd      FLOAT8      DEFAULT 0,
    ai_tokens_in     BIGINT      DEFAULT 0,
    ai_tokens_out    BIGINT      DEFAULT 0
);

CREATE INDEX obs_metrics_agg_org_bucket ON obs_metrics_agg(org_id, bucket_time DESC);
CREATE INDEX obs_metrics_agg_route      ON obs_metrics_agg(route_id, bucket_time DESC) WHERE route_id IS NOT NULL;
CREATE INDEX obs_metrics_agg_consumer   ON obs_metrics_agg(consumer_id, bucket_time DESC) WHERE consumer_id IS NOT NULL;

-- obs_alert_rules: threshold-based alert definitions
CREATE TABLE IF NOT EXISTS obs_alert_rules (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id               UUID        NOT NULL,
    name                 TEXT        NOT NULL,
    metric               TEXT        NOT NULL,
    condition            TEXT        NOT NULL,
    threshold            FLOAT8      NOT NULL,
    window_seconds       INT         NOT NULL DEFAULT 300,
    severity             TEXT        NOT NULL DEFAULT 'warning',
    enabled              BOOLEAN     NOT NULL DEFAULT true,
    notification_channel TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX obs_alert_rules_org ON obs_alert_rules(org_id) WHERE enabled = true;
CREATE UNIQUE INDEX obs_alert_rules_org_name ON obs_alert_rules(org_id, name);

-- obs_alert_state: current firing state per rule
CREATE TABLE IF NOT EXISTS obs_alert_state (
    rule_id     UUID        REFERENCES obs_alert_rules(id) ON DELETE CASCADE,
    firing      BOOLEAN     NOT NULL DEFAULT false,
    last_value  FLOAT8,
    fired_at    TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    PRIMARY KEY (rule_id)
);

-- obs_dashboards: custom dashboard configurations
CREATE TABLE IF NOT EXISTS obs_dashboards (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id     UUID        NOT NULL,
    name       TEXT        NOT NULL,
    is_default BOOLEAN     NOT NULL DEFAULT false,
    layout     JSONB       NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX obs_dashboards_org ON obs_dashboards(org_id);
CREATE UNIQUE INDEX obs_dashboards_org_name ON obs_dashboards(org_id, name);

-- obs_traces: one row per trace (root span summary)
CREATE TABLE IF NOT EXISTS obs_traces (
    trace_id     TEXT        PRIMARY KEY,
    root_span_id TEXT        NOT NULL,
    service      TEXT        NOT NULL DEFAULT 'apiloom-gateway',
    root_name    TEXT        NOT NULL,
    status       TEXT        NOT NULL DEFAULT 'ok',
    duration_ms  FLOAT8      NOT NULL,
    start_time   TIMESTAMPTZ NOT NULL,
    end_time     TIMESTAMPTZ NOT NULL,
    org_id       UUID,
    route_id     UUID,
    consumer_id  UUID,
    request_id   TEXT,
    attributes   JSONB       NOT NULL DEFAULT '{}'
);

CREATE INDEX obs_traces_start_time ON obs_traces(start_time DESC);
CREATE INDEX obs_traces_request_id ON obs_traces(request_id) WHERE request_id IS NOT NULL;
CREATE INDEX obs_traces_org_status ON obs_traces(org_id, status, start_time DESC);

-- obs_spans: all spans belonging to a trace
CREATE TABLE IF NOT EXISTS obs_spans (
    span_id     TEXT        NOT NULL,
    trace_id    TEXT        NOT NULL REFERENCES obs_traces(trace_id) ON DELETE CASCADE,
    parent_id   TEXT,
    name        TEXT        NOT NULL,
    kind        TEXT        NOT NULL DEFAULT 'internal',
    status      TEXT        NOT NULL DEFAULT 'ok',
    start_time  TIMESTAMPTZ NOT NULL,
    duration_ms FLOAT8      NOT NULL,
    attributes  JSONB       NOT NULL DEFAULT '{}',
    events      JSONB       NOT NULL DEFAULT '[]',
    PRIMARY KEY (span_id, trace_id)
);

CREATE INDEX obs_spans_trace ON obs_spans(trace_id);
