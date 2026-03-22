---
phase: v03-02-billing
plan: 02
subsystem: payments
tags: [stripe, billing, subscriptions, checkout, webhooks, go]

# Dependency graph
requires:
  - phase: v03-02-billing
    provides: domain billing types (SubscriptionPlan, Subscription, PlanTier)
provides:
  - PlanStore for subscription plan CRUD and org subscription management
  - StripeClient wrapper for Checkout sessions, webhook parsing, portal sessions
  - REST API endpoints for billing operations (plans, subscribe, webhooks, portal)
affects: [v03-02-billing, v03-03-dashboard]

# Tech tracking
tech-stack:
  added: [stripe-go/v82]
  patterns: [interface-based handler dependencies for testability, in-memory store fallback for nil pool]

key-files:
  created:
    - internal/billing/plans.go
    - internal/billing/plans_test.go
    - internal/billing/stripe.go
    - internal/billing/stripe_test.go
    - internal/controlplane/handler_billing.go
    - internal/controlplane/handler_billing_test.go
  modified:
    - internal/controlplane/server.go
    - internal/domain/billing.go

key-decisions:
  - "Interface-based BillingPlanStore and BillingStripeClient for handler testability"
  - "Webhook endpoint mounted outside OrgContextMiddleware group (Stripe calls directly)"
  - "In-memory PlanStore fallback for nil pool enables unit tests without DB"
  - "stripe-go v82 new Client API (not deprecated per-resource clients)"

patterns-established:
  - "Billing handler interface pattern: define store/client interfaces in handler file, implement in billing package"
  - "Webhook route isolation: mount in separate chi.Group without auth middleware"

requirements-completed: [BIL-2.4, BIL-2.5]

# Metrics
duration: 10min
completed: 2026-03-22
---

# Phase v03-02 Plan 02: Stripe Billing Integration Summary

**PlanStore + StripeClient wrapper with checkout sessions, webhook lifecycle, and 5 REST endpoints for subscription management**

## Performance

- **Duration:** 10 min
- **Started:** 2026-03-22T08:13:17Z
- **Completed:** 2026-03-22T08:23:04Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- PlanStore with ListPlans, GetPlan, GetPlanBySlug, GetOrgSubscription, UpsertSubscription, UpdateSubscriptionStatus
- StripeClient with CreateCheckoutSession, ConstructWebhookEvent, CreatePortalSession, HandleCheckoutCompleted, HandleSubscriptionUpdated
- 5 billing REST endpoints: GET /plans, GET /subscription, POST /subscribe, POST /webhooks/stripe, GET /portal
- Community plan creates subscription directly without Stripe; paid plans redirect to Stripe Checkout
- Webhook handler processes checkout.session.completed, subscription.updated, subscription.deleted, invoice.payment_failed

## Task Commits

Each task was committed atomically:

1. **Task 1: PlanStore and Stripe client** - `e2007ed` (feat)
2. **Task 2: Billing REST API endpoints** - `14b613e` (feat)

_Note: TDD tasks — tests written first (RED), then implementation (GREEN)._

## Files Created/Modified
- `internal/billing/plans.go` - PlanStore with DB queries and in-memory fallback
- `internal/billing/plans_test.go` - Unit tests for PlanStore operations
- `internal/billing/stripe.go` - StripeClient wrapping stripe-go/v82
- `internal/billing/stripe_test.go` - Tests for webhook parsing, signature validation, event handling
- `internal/controlplane/handler_billing.go` - BillingHandler with 5 REST endpoints and interfaces
- `internal/controlplane/handler_billing_test.go` - 8 handler tests with mock stores
- `internal/controlplane/server.go` - Wired billing routes, webhook outside org middleware
- `internal/domain/billing.go` - SubscriptionPlan, Subscription, PlanTier domain types

## Decisions Made
- Used interface-based dependencies (BillingPlanStore, BillingStripeClient) for handler testability with mocks
- Webhook endpoint mounted in separate chi.Group without OrgContextMiddleware since Stripe calls it directly
- In-memory PlanStore fallback (nil pool) enables fast unit tests without database
- Used stripe-go v82 new Client API pattern (stripe.NewClient) instead of deprecated per-resource clients
- ConstructWebhookEvent uses IgnoreAPIVersionMismatch to handle version skew between SDK and webhook events

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Created domain billing types**
- **Found during:** Task 1 (PlanStore implementation)
- **Issue:** internal/domain/billing.go did not exist yet; plan assumed it would exist from Plan 01
- **Fix:** Created domain types (PlanTier, SubscriptionPlan, Subscription) in billing.go
- **Files modified:** internal/domain/billing.go
- **Verification:** go build passes, types used throughout billing package
- **Committed in:** e2007ed (Task 1 commit)

**2. [Rule 3 - Blocking] Added stripe-go/v82 dependency**
- **Found during:** Task 1 (StripeClient implementation)
- **Issue:** stripe-go not in go.mod
- **Fix:** Ran go get github.com/stripe/stripe-go/v82
- **Files modified:** go.mod, go.sum
- **Verification:** go build passes
- **Committed in:** e2007ed (Task 1 commit)

**3. [Rule 3 - Blocking] Restructured server.go routing for webhook isolation**
- **Found during:** Task 2 (handler wiring)
- **Issue:** OrgContextMiddleware was applied globally via r.Use(); webhook endpoint needs to skip it
- **Fix:** Moved OrgContextMiddleware into a chi.Group, mounted webhook and public plans endpoints in separate groups
- **Files modified:** internal/controlplane/server.go
- **Verification:** Webhook tests pass without org header; authenticated endpoints still require it
- **Committed in:** 14b613e (Task 2 commit)

---

**Total deviations:** 3 auto-fixed (3 blocking)
**Impact on plan:** All auto-fixes necessary for the code to compile and function. No scope creep.

## Issues Encountered
None beyond the blocking issues resolved above.

## User Setup Required

**External services require manual configuration.** Stripe API keys and webhook endpoint must be configured before billing works in production:
- `STRIPE_SECRET_KEY` - from Stripe Dashboard -> Developers -> API keys
- `STRIPE_WEBHOOK_SECRET` - from Stripe Dashboard -> Developers -> Webhooks -> Signing secret
- `STRIPE_PRICE_PRO` - Price ID for Pro plan product
- `STRIPE_PRICE_BUSINESS` - Price ID for Business plan product
- Create webhook endpoint at `{base_url}/api/v1/billing/webhooks/stripe` for events: checkout.session.completed, customer.subscription.updated, customer.subscription.deleted, invoice.payment_failed

## Next Phase Readiness
- Billing API complete; ready for dashboard integration
- Database migration for subscription_plans and subscriptions tables needed (separate infra plan)
- Stripe env vars required for production wiring

---
*Phase: v03-02-billing*
*Completed: 2026-03-22*
