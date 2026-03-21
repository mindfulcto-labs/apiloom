---
phase: 04-ai-gateway
plan: 03
subsystem: ai
tags: [router, budget, crypto-rand, pessimistic-reservation, cost-ceiling, pgx]

requires:
  - phase: 04-ai-gateway-01
    provides: "AI types (ChatRequest, Model), token counter"
provides:
  - "Router interface with 5 routing strategies"
  - "BudgetStore interface with pessimistic reservation"
  - "Per-request cost ceiling enforcement"
affects: [04-ai-gateway-04, 04-ai-gateway-05]

tech-stack:
  added: []
  patterns: [pessimistic-reservation, atomic-round-robin, crypto-rand-weighted-selection]

key-files:
  created:
    - internal/ai/router/router.go
    - internal/ai/router/strategies.go
    - internal/ai/router/router_test.go
    - internal/ai/router/strategies_test.go
    - internal/ai/budget/budget.go
    - internal/ai/budget/reservation.go
    - internal/ai/budget/budget_test.go
    - internal/ai/budget/reservation_test.go
  modified:
    - internal/ai/types.go

key-decisions:
  - "MemoryBudgetStore for unit testing, PostgresBudgetStore for production"
  - "BudgetKey supports both ConsumerID and Team with String() canonical key"
  - "Refund clamps to zero to prevent negative token counts"
  - "LatencyTracker returns int64 milliseconds, not time.Duration, for simplicity"
  - "RequiredCapabilities added to ChatRequest with json:\"-\" (gateway-only field)"

patterns-established:
  - "Atomic counter for hot-path round-robin (no mutex per concurrency.md)"
  - "crypto/rand.Int with big.NewInt for weighted random selection"
  - "Pessimistic reservation: deduct before request, refund after response"
  - "Soft vs hard enforcement mode for budget violations"

requirements-completed: [REQ-4.3, REQ-4.7, REQ-4.8]

duration: 5min
completed: 2026-03-21
---

# Phase 04 Plan 03: Router and Budget Summary

**5 model routing strategies (round-robin, cost, latency, capability, weighted) with pessimistic token budget reservation and per-request cost ceiling enforcement**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T13:49:26Z
- **Completed:** 2026-03-21T13:54:26Z
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments
- Router interface with NewRouter factory supporting 5 strategy types
- RoundRobin uses atomic.Uint64 counter for lock-free distribution
- CostOptimized selects cheapest model by total per-token price
- LatencyOptimized uses pluggable LatencyTracker interface
- CapabilityBased filters by RequiredCapabilities tags on ChatRequest
- Weighted uses crypto/rand (never math/rand) for proportional selection
- BudgetStore with Reserve (pessimistic deduction), Refund (credit-back), CheckCeiling
- Hard enforcement returns ErrBudgetExceeded; soft enforcement allows with warning flag
- Per-request cost ceiling prevents denial-of-wallet attacks
- Concurrent reservation safety via mutex (memory) and SELECT FOR UPDATE (postgres)

## Task Commits

Each task was committed atomically:

1. **Task 1: Router interface and 5 routing strategies** - `6229556` (test) + `67adea7` (feat)
2. **Task 2: Budget store with pessimistic reservation** - `8288026` (test) + `9820b53` (feat)

_TDD tasks have separate test and implementation commits._

## Files Created/Modified
- `internal/ai/router/router.go` - Router interface, Strategy type, NewRouter factory, filterActive helper
- `internal/ai/router/strategies.go` - RoundRobin, CostOptimized, LatencyOptimized, CapabilityBased, Weighted implementations
- `internal/ai/router/router_test.go` - Router factory tests, edge cases (no models, all inactive)
- `internal/ai/router/strategies_test.go` - Table-driven tests for all 5 strategies including statistical distribution
- `internal/ai/budget/budget.go` - BudgetStore interface, BudgetKey, MemoryBudgetStore, enforcement modes
- `internal/ai/budget/reservation.go` - PostgresBudgetStore with SELECT FOR UPDATE, period auto-reset
- `internal/ai/budget/budget_test.go` - Reserve/Refund/CheckCeiling unit tests, soft vs hard enforcement
- `internal/ai/budget/reservation_test.go` - Concurrent reservation test, reserve-refund-reserve cycle
- `internal/ai/types.go` - Added RequiredCapabilities field to ChatRequest

## Decisions Made
- MemoryBudgetStore for unit testing, PostgresBudgetStore for production (both implement BudgetStore)
- BudgetKey supports both ConsumerID and Team with canonical String() for map keying
- Refund clamps current_tokens to 0 to prevent negative counts from over-refunding
- LatencyTracker returns int64 milliseconds rather than time.Duration for interface simplicity
- RequiredCapabilities added to ChatRequest with json:"-" tag (never sent to providers)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing Critical] Added RequiredCapabilities field to ChatRequest**
- **Found during:** Task 1 (Router strategies)
- **Issue:** CapabilityBased router needs to read required capabilities from request, but ChatRequest had no such field
- **Fix:** Added `RequiredCapabilities []string` with `json:"-"` tag to prevent serialization to providers
- **Files modified:** internal/ai/types.go
- **Verification:** All router tests pass, go build succeeds
- **Committed in:** 67adea7 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 missing critical)
**Impact on plan:** Necessary field addition for capability-based routing. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Router and BudgetStore interfaces ready for AI proxy handler (Plan 04)
- LatencyTracker interface ready for wiring to observability metrics
- PostgresBudgetStore ready for integration testing with testcontainers

## Self-Check: PASSED

All 9 files verified present. All 4 commit hashes verified in git log.

---
*Phase: 04-ai-gateway*
*Completed: 2026-03-21*
