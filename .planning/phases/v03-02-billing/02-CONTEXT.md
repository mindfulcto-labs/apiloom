# Phase 2: OpenMeter Billing - Context (v0.3.0)

<domain>
## Phase Boundary
Usage metering with OpenMeter (Apache 2.0), Stripe payment processing, subscription plans, durable event outbox, billing dashboard in client portal. This enables revenue — first paying customer at $99/month.

**What ships:** OpenMeter integration config, usage event emission from gateway, durable outbox, subscription plan management, Stripe checkout, billing dashboard page.
</domain>

<decisions>
- OpenMeter (Apache 2.0) for usage metering — NOT Lago (AGPL)
- Durable event outbox: Postgres-backed queue, drains to OpenMeter (never lose events)
- Stripe Checkout for payment, Stripe Customer for invoicing
- Plans: Community (free), Pro ($99), Business ($499), Enterprise (custom)
- Usage events: per-API-call with consumer_id, api_id, method, status
- Budget alerts at 80%, 90%, 100% thresholds
- Billing dashboard: current usage, plan details, invoice history, cost forecast
</decisions>

---
*Phase: v03-02-billing*
