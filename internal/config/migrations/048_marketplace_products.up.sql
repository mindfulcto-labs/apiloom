-- 048_marketplace_products.up.sql
-- Creates partner_accounts, api_products, and marketplace_subscriptions tables
-- for the API product marketplace. Partners submit API products; when approved,
-- a proxy route is auto-created. Consumers subscribe to partner API products.

CREATE TABLE IF NOT EXISTS partner_accounts (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_name     TEXT NOT NULL,
    contact_email    TEXT NOT NULL UNIQUE,
    tier             TEXT NOT NULL DEFAULT 'community',
    stripe_connect_id TEXT,
    status           TEXT NOT NULL DEFAULT 'pending',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_partner_accounts_status ON partner_accounts (status);
CREATE INDEX IF NOT EXISTS idx_partner_accounts_email ON partner_accounts (contact_email);

CREATE TABLE IF NOT EXISTS api_products (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    partner_id       UUID NOT NULL REFERENCES partner_accounts(id) ON DELETE CASCADE,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    spec_yaml        TEXT,
    price_monthly_usd INT NOT NULL DEFAULT 0,
    sla_uptime_pct   FLOAT8 NOT NULL DEFAULT 99.9,
    category_tags    JSONB NOT NULL DEFAULT '[]',
    backend_url      TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'pending_review',
    published_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_api_products_partner_id ON api_products (partner_id);
CREATE INDEX IF NOT EXISTS idx_api_products_status ON api_products (status);

CREATE TABLE IF NOT EXISTS marketplace_subscriptions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id   UUID NOT NULL,
    product_id    UUID NOT NULL REFERENCES api_products(id) ON DELETE CASCADE,
    route_id      UUID REFERENCES routes(id) ON DELETE SET NULL,
    status        TEXT NOT NULL DEFAULT 'active',
    subscribed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_marketplace_subscriptions_consumer_id ON marketplace_subscriptions (consumer_id);
CREATE INDEX IF NOT EXISTS idx_marketplace_subscriptions_product_id ON marketplace_subscriptions (product_id);
CREATE INDEX IF NOT EXISTS idx_marketplace_subscriptions_status ON marketplace_subscriptions (status);
