---
phase: v03-02-billing
plan: 01
subsystem: billing
tags: [postgres, outbox, usage-metering, pgx, billing, domain]

requires:
  - phase: v03-01
    provides: "Block interface, BlockChain, auth context helpers, consumer/org domain types"
provides:
  - "UsageEvent, SubscriptionPlan, Subscription, BudgetAlert domain types"
  - "billing_outbox Postgres table with partial index on unsent events"
  - "subscription_plans, subscriptions, budget_alerts tables with seed data"
  - "Outbox store with Insert, BatchClaim (SKIP LOCKED), MarkSent, DeleteOlderThan"
  - "Emitter interface and OutboxEmitter (fire-and-forget wrapper)"
  - "UsageBlock gateway middleware for transparent request metering"
affects: [v03-02-02, v03-02-03, v03-02-04, drain-worker, billing-api]

tech-stack:
  added: []
  patterns: [transactional-outbox, skip-locked-claim, fire-and-forget-emit]

key-files:
  created:
    - internal/domain/billing.go
    - internal/domain/billing_test.go
    - internal/billing/outbox.go
    - internal/billing/outbox_test.go
    - internal/billing/emitter.go
    - internal/billing/emitter_test.go
    - internal/gateway/block_usage.go
    - internal/gateway/block_usage_test.go
    - internal/config/migrations/015_create_billing_outbox.up.sql
    - internal/config/migrations/015_create_billing_outbox.down.sql
    - internal/config/migrations/016_create_subscription_plans.up.sql
    - internal/config/migrations/016_create_subscription_plans.down.sql
  modified:
    - internal/domain/billing.go

key-decisions:
  - "UUID generation before pool-nil check in Outbox.Insert so callers always get a populated event ID"
  - "Fire-and-forget goroutine with detached 2s context in UsageBlock (metering never blocks requests)"
  - "NoopEmitter for testing and billing-disabled scenarios instead of nil checks everywhere"

patterns-established:
  - "Transactional outbox: durable event capture in Postgres before external delivery"
  - "SKIP LOCKED batch claim: concurrent drain workers without double-processing"
  - "Fire-and-forget emit: gateway middleware logs but never returns errors to request path"

requirements-completed: [BIL-2.1, BIL-2.2, BIL-2.3]

duration: 6min
completed: 2026-03-22
---

# Phase v03-02, Plan 01: Usage Event Pipeline Summary

**Durable usage event pipeline with Postgres outbox, SKIP LOCKED batch claim, and transparent gateway metering block**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T08:13:11Z
- **Completed:** 2026-03-22T08:19:38Z
- **Tasks:** 3
- **Files modified:** 12

## Accomplishments
- Billing domain types: UsageEvent, SubscriptionPlan, Subscription, BudgetAlert with validation
- Postgres outbox table with partial index on unsent events and SKIP LOCKED batch claim
- Subscription plans, subscriptions, and budget_alerts tables seeded with 4 tiers ($0/$99/$499/custom)
- UsageBlock gateway middleware captures every API call as a durable usage event transparently

## Task Commits

Each task was committed atomically:

1. **Task 1: Domain types and outbox migration** - `cb29566` (feat)
2. **Task 2: Outbox store and emitter** - `8230bc9` (feat)
3. **Task 3: UsageBlock gateway middleware** - `438f08f` (feat)

_All tasks followed TDD: RED (failing test) -> GREEN (implementation) -> verify_

## Files Created/Modified
- `internal/domain/billing.go` - UsageEvent, SubscriptionPlan, Subscription, BudgetAlert, PlanTier constants, Validate()
- `internal/domain/billing_test.go` - Table-driven tests for all domain types and validation
- `internal/billing/outbox.go` - Outbox store: Insert, BatchClaim (SKIP LOCKED), MarkSent, DeleteOlderThan, CountPending
- `internal/billing/outbox_test.go` - Unit tests for Outbox construction, insert validation, method signatures
- `internal/billing/emitter.go` - Emitter interface, OutboxEmitter (fire-and-forget), NoopEmitter
- `internal/billing/emitter_test.go` - Tests for NoopEmitter and OutboxEmitter error swallowing
- `internal/gateway/block_usage.go` - UsageBlock implementing Block interface for usage metering
- `internal/gateway/block_usage_test.go` - Tests for emit, nil emitter passthrough, no-consumer context, non-blocking
- `internal/config/migrations/015_create_billing_outbox.up.sql` - billing_outbox table with partial unsent index
- `internal/config/migrations/015_create_billing_outbox.down.sql` - Drop billing_outbox
- `internal/config/migrations/016_create_subscription_plans.up.sql` - Plans, subscriptions, budget_alerts tables with seed data
- `internal/config/migrations/016_create_subscription_plans.down.sql` - Drop subscription tables

## Decisions Made
- UUID generation runs before pool-nil check in Outbox.Insert so callers always get a populated event ID even on error
- UsageBlock uses fire-and-forget goroutine with detached 2s context rather than blocking the request path
- NoopEmitter provided for testing and billing-disabled mode instead of nil checks at every call site

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Moved UUID generation before nil-pool guard in Outbox.Insert**
- **Found during:** Task 2 (Outbox store)
- **Issue:** Insert returned early on nil pool before generating the event UUID, so tests expecting UUID to be populated after error failed
- **Fix:** Moved UUID and timestamp generation before the pool-nil check
- **Files modified:** internal/billing/outbox.go
- **Verification:** TestOutboxInsertValidation/Insert_generates_UUID_if_zero passes
- **Committed in:** 8230bc9 (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug fix)
**Impact on plan:** Minor ordering fix. No scope creep.

## Issues Encountered
- Pre-existing untracked files in internal/billing/ (plans.go, plans_test.go, stripe.go, stripe_test.go) from future plan scaffolding break `go build ./...` and `go test ./internal/billing/...`. These belong to plans v03-02-02/03 and will compile once those plans are executed. Verified our billing code independently via go vet and direct file test execution.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Outbox store ready for drain worker (Plan 02 will consume BatchClaim/MarkSent)
- Emitter interface ready for injection into gateway server startup
- Domain types ready for plan store and Stripe integration
- Pre-existing scaffolding files need their implementations (Plans 02-03) to restore `go build ./...`

## Self-Check: PASSED

All 12 files verified present. All 3 task commits verified in git log.

---
*Phase: v03-02-billing*
*Completed: 2026-03-22*
