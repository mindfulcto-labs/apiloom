---
phase: 01-gateway-core
plan: 02
subsystem: database
tags: [postgres, pgx, listen-notify, atomic-pointer, hot-reload, debounce, exponential-backoff]

# Dependency graph
requires:
  - phase: 01-gateway-core plan 01
    provides: ConfigStore.LoadGatewayConfig, domain.GatewayConfig types, testcontainer infra
provides:
  - Loader with atomic.Pointer swap for zero-drop config reload
  - ConfigLoader interface for dependency injection
  - Watcher with LISTEN/NOTIFY on dedicated pgx.Conn
  - Debouncer for coalescing rapid NOTIFY events
  - Exponential backoff with crypto/rand jitter for reconnection
affects: [01-gateway-core, 06-control-plane]

# Tech tracking
tech-stack:
  added: []
  patterns: [atomic.Pointer for lock-free config swap, dedicated pgx.Conn for LISTEN/NOTIFY, debounce pattern for event coalescing, exponential backoff with crypto/rand jitter]

key-files:
  created:
    - internal/config/loader.go
    - internal/config/loader_test.go
    - internal/config/watcher.go
    - internal/config/watcher_test.go
    - internal/config/watcher_integration_test.go
  modified: []

key-decisions:
  - "ConfigLoader interface defined in consumer (config package) for testability and decoupling"
  - "configUnchanged compares version, route count, checksums, and backend names to avoid unnecessary swaps"
  - "Debounce interval defaults to 100ms, configurable via WithDebounceInterval option"
  - "Watcher uses background context for Reload after notification to avoid cancellation race"

patterns-established:
  - "Atomic pointer swap: atomic.Pointer[T] for concurrent read/write of shared config"
  - "Consumer-defined interface: ConfigLoader defined in config package, ConfigStore satisfies it implicitly"
  - "Functional options: WithOnReload, WithLogger, WithDebounceInterval for constructor configuration"
  - "Dedicated connection pattern: pgx.Connect for LISTEN, never pool.Acquire"
  - "Debounce pattern: time.AfterFunc with mutex-protected timer reset"

requirements-completed: [REQ-1.3]

# Metrics
duration: 4min
completed: 2026-03-21
---

# Phase 1 Plan 2: Hot Reload Summary

**Atomic config reload via Postgres LISTEN/NOTIFY with dedicated connection, debounce coalescing, and exponential backoff reconnection**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-21T08:52:31Z
- **Completed:** 2026-03-21T08:56:43Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Config Loader with atomic.Pointer swap providing lock-free Get() that never returns nil after InitialLoad
- LISTEN/NOTIFY Watcher on dedicated pgx.Conn with debounce and exponential backoff reconnection
- ConfigLoader interface enabling unit tests with stub implementations (no Postgres required)
- Full TDD: failing tests committed first, then implementation, all passing with race detector

## Task Commits

Each task was committed atomically (TDD: test then implementation):

1. **Task 1: Config Loader with atomic pointer swap**
   - `d7cc9a7` (test) - failing loader tests
   - `1aad0ec` (feat) - loader implementation
2. **Task 2: LISTEN/NOTIFY Watcher on dedicated connection**
   - `4b5396e` (test) - failing watcher tests
   - `efbe803` (feat) - watcher implementation

## Files Created/Modified
- `internal/config/loader.go` - Loader with atomic.Pointer, ConfigLoader interface, change detection
- `internal/config/loader_test.go` - Unit tests: Get, Reload, concurrent access, callback, unchanged skip
- `internal/config/watcher.go` - Watcher with LISTEN/NOTIFY loop, debouncer, exponential backoff
- `internal/config/watcher_test.go` - Unit tests: backoff durations, jitter variation, debounce coalescing
- `internal/config/watcher_integration_test.go` - Integration test: DB write triggers NOTIFY triggers reload

## Decisions Made
- Defined ConfigLoader interface in the config package (consumer-side) rather than making ConfigStore implement an explicit interface. This follows Go convention and allows simple stub injection in tests.
- Used composite key (name + checksum) for route change detection rather than just checksums, avoiding false negatives when routes are renamed.
- Watcher.Run creates a new Reload context from context.Background() rather than the parent ctx, preventing cancellation of in-progress reloads when the watcher shuts down.
- Debounce uses time.AfterFunc with mutex-guarded timer rather than a channel-based approach, keeping the implementation straightforward.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed race condition in test stub**
- **Found during:** Task 1 (loader tests)
- **Issue:** stubConfigLoader.config field was written by multiple goroutines without synchronization in the concurrent Get/Reload test, triggering the race detector.
- **Fix:** Added sync.Mutex to stubConfigLoader with setConfig/setErr methods for thread-safe field access.
- **Files modified:** internal/config/loader_test.go
- **Verification:** go test -race passes with 50 concurrent readers and 10 concurrent reloaders
- **Committed in:** 1aad0ec (Task 1 GREEN commit)

**2. [Rule 1 - Bug] Fixed race condition in debounce test counters**
- **Found during:** Task 2 (watcher tests)
- **Issue:** Plain int callCount variable was read by require.Eventually (test goroutine) and written by debouncer callback (timer goroutine), triggering race detector.
- **Fix:** Changed callCount from int to atomic.Int32 with Load/Add methods.
- **Files modified:** internal/config/watcher_test.go
- **Verification:** go test -race passes for all debounce tests
- **Committed in:** efbe803 (Task 2 GREEN commit)

---

**Total deviations:** 2 auto-fixed (2 bugs, both race conditions in tests)
**Impact on plan:** Both fixes were necessary for race detector compliance. No scope creep.

## Issues Encountered
None - both tasks implemented cleanly following TDD cycle.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Loader ready for use by gateway server (Plan 03) via loader.Get() in request hot path
- Watcher ready to be started in gateway server's main goroutine group
- ConfigLoader interface available for any component needing config access
- Integration test pattern established for LISTEN/NOTIFY testing

---
*Phase: 01-gateway-core*
*Completed: 2026-03-21*
