---
gsd_state_version: 1.0
milestone: v0.1
milestone_name: milestone
status: unknown
stopped_at: Completed v03-05-03-PLAN.md
last_updated: "2026-03-22T09:49:20.265Z"
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 20
  completed_plans: 20
---

# Project State — FlexGateway

## Current Milestone
v0.3.0 — Client Portal & Billing

## Current Phase
Phase 5: Polish & Ship (Plan 3/3 complete)

## Completed Milestones
- v0.1.0 — Gateway Core (8 phases, 32 plans)
- v0.2.0 — Unified Control Plane (6 phases, 21 plans)

## Key Decisions
- Interface-based BillingPlanStore and BillingStripeClient for handler testability
- Webhook endpoint mounted outside OrgContextMiddleware group (Stripe calls directly)
- In-memory PlanStore fallback for nil pool enables unit tests without DB
- stripe-go v82 new Client API pattern (not deprecated per-resource clients)
- UUID generation before pool-nil check in Outbox.Insert for consistent event IDs
- Fire-and-forget goroutine with detached context in UsageBlock (metering never blocks requests)
- NoopEmitter for testing/billing-disabled mode instead of nil checks at every call site
- OpenMeter for usage metering (Apache 2.0, replaces Lago)
- Stripe for payment processing + Stripe Connect for partner payouts
- Terraform provider auto-generated from OpenAPI spec
- GitOps via ArgoCD/Flux with declarative config
- Environment management: dev/staging/prod with promotion workflow
- Reused one-time secret display pattern from keys page for webhook signing secrets
- Native checkboxes for webhook event type selection (no extra component dependency)
- React context for per-org branding with CSS variable injection
- Zustand store pattern for org/team/member mock data
- NULL permissions = unrestricted API keys (backward compatible), non-null array = restricted
- Key cache added alongside consumer cache for scope checks on cache hits
- Template functions generate idiomatic code per language rather than using a generic template engine
- JSZip for client-side ZIP generation to avoid server round-trip
- Scope format api:{id}:read/write matches Go backend HasScope wildcard matching
- OutboxStore interface defined in drain.go (consumer package) for testability
- CloudEvents batch format for OpenMeter ingest with retry on 5xx only
- Pure function CostForecast for easy testing without DB
- CheckWithValues + FilterNewAlerts as pure functions for unit-testable threshold logic
- SetUsageQuerier/SetAlertChecker setter pattern keeps NewBillingHandler backward compatible
- Mock billing API module follows same pattern as mock-catalog.ts for frontend dev
- EnvironmentStore interface in controlplane package (consumer-side per convention)
- Promotion as transactional upsert: match routes/backends by name in target env
- Production environments cannot be deleted (enforced at store + handler level)
- Max 10 environments per org limit checked in CreateEnvironment
- Postman types defined locally (no external dependency) since v2.1 schema is straightforward
- Shared handleImportResult helper eliminates duplication across three fgctl import commands
- parseByFormat dispatch in handler_import.go for format-aware preview endpoint
- Multipart file upload to temp file for ParseOpenAPI (reuses existing file-based parser)
- Apply endpoint uses existing SaveRoute/SaveBackend, 409 conflicts counted as skipped
- 3-step wizard dialog pattern: upload -> preview with checkboxes -> confirm
- Renamed Store methods to ListAPIVersions/CreateAPIVersion/GetAPIVersion to avoid ConfigVersionStore collision
- CanaryBlock fails open (non-security feature) -- routes to primary on errors
- crypto/rand for canary weight selection per security rules
- Version create endpoint accepts config in request body for handler testability
- DriftReport wraps DiffResult with timestamp rather than duplicating diff logic
- Injectable planConfirmFn variable for testing interactive prompts without stdin
- Drift categories mapped from DiffActions: create=missing, delete=extra, update=modified
- Moved WEBHOOK_EVENT_TYPES constant from mock-webhooks.ts to types.ts for clean separation
- Disabled Send Test Event button (backend endpoint not yet available)
- Used mutation onSuccess/onError callbacks with toast for billing/webhook CRUD
- Extract chart sections into separate files for dynamic import pattern with skeleton loading

## Last Session
- **Stopped at:** Completed v03-05-03-PLAN.md
- **Timestamp:** 2026-03-22T09:41:23Z

## Blockers
None
