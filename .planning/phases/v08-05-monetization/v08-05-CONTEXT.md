# Phase 5: Monetization Engine — Context

**Phase ID:** v08-05-monetization
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-04-client-portal (for consumer signup + API keys)

## Problem Statement

The platform can meter usage (request_traces contains every call) but cannot bill for it.
AI token usage is tracked but not priced. There is no plan management, no self-service checkout,
and no Stripe integration. Revenue data from the existing platform dashboard is a stub. Consumers
cannot upgrade their plan or see their invoice without contacting the team.

Phase 5 builds the complete metering-to-billing pipeline: OpenMeter for event aggregation →
Stripe for invoicing → flexible pricing engine → self-service checkout → revenue intelligence dashboard.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Stripe webhook handler | Receives events, stub processing | `internal/webhook/` |
| Token budget tracking | Per-agent, per-consumer token budgets | `internal/ai/` |
| Request traces | Every request recorded with method, path, status, tokens | `internal/obs/` |
| Billing stub handlers | `/api/v1/billing/*` endpoints return stub data | `internal/controlplane/` |
| Consumer management | Consumer CRUD, API key management | `internal/controlplane/` |
| Revenue dashboard stub | Platform revenue page with hardcoded data | `web/app/(internal)/revenue/` |

## Gaps (What This Phase Must Close)

### MON-01: OpenMeter Integration (Real-Time Metering)
- OpenMeter is mentioned in MEMORY.md but not integrated
- No event outbox for durable metering (WAL-backed, never lose events)
- `POST /api/v1/metering/ingest` does not exist
- Metering events not emitted from TraceCollector block

### MON-02: Stripe Integration (Invoicing)
- Stripe webhook handler exists but is a stub (no invoice creation)
- No Stripe customer creation on consumer signup
- No subscription management (create, upgrade, downgrade, cancel)
- Billing handlers return stub data

### MON-03: Flexible Pricing Engine
- No plan definitions (Free / Pro / Business / Enterprise) in Postgres
- No usage-based pricing calculator (calls × rate + token × rate)
- No AI-native pricing: input/output token differentiation per model
- Plan management UI does not exist

### MON-04: Self-Service Checkout
- No Stripe Checkout session creation
- Consumers cannot upgrade their plan without contacting the team
- Plan selection UI at /portal/billing does not exist

### MON-05: Revenue Intelligence Dashboard
- Revenue dashboard shows hardcoded data
- No real revenue-per-endpoint, revenue-per-consumer metrics
- No churn prediction (consumer activity drops below baseline)
- No upsell signals (consumer approaching plan limits)

## Key Design Decisions

- **OpenMeter as metering aggregation layer** — gateway emits events to OpenMeter via HTTP POST. OpenMeter aggregates and provides usage data per consumer per window. This decouples metering from Stripe billing frequency.
- **Event outbox pattern** — metering events written to `metering_events` table first (durable), then a background worker reads and forwards to OpenMeter. Never lose a billing event even if OpenMeter is temporarily unavailable.
- **Stripe customer created at signup** — when a consumer signs up, create a Stripe Customer object synchronously. Store `stripe_customer_id` in the consumers table. This makes billing instantaneous later.
- **Plans in Postgres, not Stripe** — plan definitions (limits, prices, features) stored in `subscription_plans` table. Stripe products/prices are created from plan definitions. Plans in Postgres are the source of truth.
- **AI token pricing**: input tokens and output tokens priced differently per model. A model pricing table stores `{model_name, input_price_per_1k, output_price_per_1k}`. Token budget already tracked — pricing applies that rate.
- **Revenue intelligence reuses existing obs data** — revenue per endpoint = sum(metering_events.amount) grouped by route_id. No new data collection needed — existing traces already have consumer and route info.

## Phase Requirements (IDs to Reference)

- MON-01: OpenMeter integration for real-time metering with event outbox
- MON-02: Stripe integration for subscriptions and invoicing
- MON-03: Flexible pricing engine (tiered, usage, AI-native)
- MON-04: Self-service checkout and subscription management
- MON-05: Revenue intelligence dashboard

## Success Criteria

1. Every gateway request emits a metering event that durably reaches OpenMeter within 30 seconds
2. Consumer signup creates a Stripe Customer record
3. Self-service plan upgrade via Stripe Checkout Session completes in < 60 seconds
4. AI token billing correctly differentiates input/output tokens per model
5. Revenue dashboard shows real revenue-per-endpoint and revenue-per-consumer from metering data
6. First $99/month payment processed via Stripe (E2E manual verification)
