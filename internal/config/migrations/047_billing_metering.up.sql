-- UNLOGGED: acceptable data loss on crash — events are a best-effort billing input.
-- Postgres WAL skipped for performance. Metering data recoverable from
-- request_traces if needed.
CREATE UNLOGGED TABLE IF NOT EXISTS metering_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID NOT NULL,
    org_id      UUID NOT NULL,
    route_id    UUID NOT NULL,
    method      TEXT NOT NULL,
    status_code INT  NOT NULL DEFAULT 0,
    tokens_in   BIGINT NOT NULL DEFAULT 0,
    tokens_out  BIGINT NOT NULL DEFAULT 0,
    cost_usd    FLOAT8 NOT NULL DEFAULT 0,
    model_name  TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at     TIMESTAMPTZ
);

-- Partial index for efficient pending query (sent_at IS NULL filter).
CREATE INDEX IF NOT EXISTS idx_metering_events_pending
    ON metering_events (created_at)
    WHERE sent_at IS NULL;

-- Model pricing: input/output token rates per model for AI cost calculation.
CREATE TABLE IF NOT EXISTS model_pricing (
    model_name           TEXT PRIMARY KEY,
    input_price_per_1k   FLOAT8 NOT NULL DEFAULT 0,
    output_price_per_1k  FLOAT8 NOT NULL DEFAULT 0,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed common OpenAI model pricing (USD per 1K tokens, as of 2026-03-23).
INSERT INTO model_pricing (model_name, input_price_per_1k, output_price_per_1k) VALUES
    ('gpt-4o',            0.005,  0.015),
    ('gpt-4o-mini',       0.00015, 0.0006),
    ('gpt-4-turbo',       0.01,   0.03),
    ('gpt-3.5-turbo',     0.0005, 0.0015),
    ('claude-3-5-sonnet', 0.003,  0.015),
    ('claude-3-haiku',    0.00025, 0.00125)
ON CONFLICT (model_name) DO NOTHING;
