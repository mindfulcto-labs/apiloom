---
phase: v07-11-security-foundation
plan: "02"
subsystem: security
tags: [wasm, wazero, sandbox, capability, ssrf, plugin, cgo-disabled]

requires: []

provides:
  - "internal/plugin/wasm.Sandbox — fuel-metered WASM execution via Wazero with no FS/env access"
  - "internal/plugin/wasm.CapabilitySet — host allowlist with SSRF-safe private IP and metadata endpoint denylist"
  - "internal/plugin/wasm.HostFuncs + FetchURL — capability-checked HTTP GET for WASM modules"

affects:
  - v07-11-security-foundation
  - plugin-system
  - marketplace

tech-stack:
  added: ["github.com/tetratelabs/wazero v1.11.0 (pure Go WASM runtime, CGO_ENABLED=0)"]
  patterns:
    - "Wazero WithCloseOnContextDone for fuel budget via context timeout"
    - "CapabilitySet with SSRF-safe denylist enforced regardless of declared hosts"
    - "fuelToTimeout: fuel limit -> wall-clock duration for budget enforcement"

key-files:
  created:
    - internal/plugin/wasm/capability.go
    - internal/plugin/wasm/sandbox.go
    - internal/plugin/wasm/host.go
    - internal/plugin/wasm/capability_test.go
    - internal/plugin/wasm/sandbox_test.go
    - internal/plugin/wasm/host_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Wazero v1.11.0 over Wasmtime: pure Go runtime, CGO_ENABLED=0 required for data plane"
  - "Context timeout as fuel budget: wazero WithCloseOnContextDone maps deadline to ErrFuelExhausted"
  - "fuelToTimeout: 1 fuel unit = 5ns (200M insn/sec), min 10ms, max 5s wall-clock"
  - "CapabilitySet fail-closed: private IPs and metadata endpoints blocked even if explicitly declared"
  - "No init() functions: blockedNets initialized via var assignment to comply with gochecknoinits"

patterns-established:
  - "WASM isolation: no WithFS, no WithEnv, no WithStdin in ModuleConfig"
  - "SSRF denylist: always check 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 127.0.0.0/8, fc00::/7"
  - "FetchURL: capability check -> 10s timeout -> strip Authorization from response"
  - "Table-driven tests with t.Parallel() on all capability and execution cases"

requirements-completed: [SEC-01]

duration: 9min
completed: 2026-03-22
---

# Phase v07-11 Plan 02: WASM Plugin Sandbox Summary

**Wazero-backed WASM plugin sandbox with fuel-metered execution, SSRF-safe capability model, and CGO_ENABLED=0 build — plugins run with zero host filesystem/memory access and only declared HTTP endpoints reachable.**

## Performance

- **Duration:** 9 min
- **Started:** 2026-03-22T21:42:20Z
- **Completed:** 2026-03-22T21:51:30Z
- **Tasks:** 1 (TDD: test -> implement -> refactor)
- **Files modified:** 8

## Accomplishments
- CapabilitySet enforces SSRF-safe host allowlist: private IP ranges and metadata endpoints always blocked regardless of declared hosts
- Sandbox executes WASM modules via Wazero with no FS/env access; fuel limit translates to context timeout via WithCloseOnContextDone
- ErrFuelExhausted returned (wrapped) when context deadline exceeded during module execution
- FetchURL exports capability-checked HTTP GET with 10s timeout and Authorization header stripping
- CGO_ENABLED=0 build confirmed; full test suite passes with -race flag

## Task Commits

TDD cycle (single task):

1. **RED: failing tests** - `0817c77` (test: capability, sandbox, host tests)
2. **GREEN: implementation** - `9e9c4a1` (feat: capability.go, sandbox.go, host.go + fixed tests)

## Files Created/Modified
- `internal/plugin/wasm/capability.go` - CapabilitySet with SSRF-safe AllowsHost enforcement
- `internal/plugin/wasm/sandbox.go` - Sandbox struct: wazero runtime, fuel-as-timeout, ErrFuelExhausted
- `internal/plugin/wasm/host.go` - HostFuncs + FetchURL: capability-checked HTTP GET, 10s timeout
- `internal/plugin/wasm/capability_test.go` - Table-driven: 14 cases covering all blocking scenarios
- `internal/plugin/wasm/sandbox_test.go` - Valid exec, invalid WASM, empty bytes, fuel exhausted, close
- `internal/plugin/wasm/host_test.go` - CapabilityCheck, blocked hosts, allowed host via mock transport
- `go.mod` / `go.sum` - Added github.com/tetratelabs/wazero v1.11.0

## Decisions Made
- Wazero over Wasmtime: pure Go, no CGO required — matches data plane build constraint
- Context timeout as fuel budget: wazero's `WithCloseOnContextDone` interrupts the module when deadline fires; `fuelToTimeout` converts instruction count to wall-clock duration (1 unit = 5ns, min 10ms, max 5s)
- CapabilitySet fail-closed: private IPs and cloud metadata endpoints are blocked even when explicitly declared in AllowedHosts — this cannot be bypassed
- `var blockedNets = defaultPrivateNets()` instead of `init()` to comply with gochecknoinits linter rule

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Hand-crafted WASM binary bytes were malformed**
- **Found during:** TDD GREEN (test execution)
- **Issue:** Initial WASM bytes for `minimalWASM()` had wrong section sizes (type section said 5 bytes but had 4, export section said 9 bytes but had 10)
- **Fix:** Corrected all section size bytes and validated against wazero compile; fixed infinite loop WASM similarly (missing end opcode, wrong code section size)
- **Files modified:** internal/plugin/wasm/sandbox_test.go
- **Verification:** `rt.CompileModule()` validates binary format; tests pass
- **Committed in:** 9e9c4a1 (implementation commit)

**2. [Rule 1 - Bug] httptest.NewServer binds to 127.0.0.1 (loopback = blocked)**
- **Found during:** TDD GREEN (test execution)
- **Issue:** Host test used `ts.Listener.Addr().String()` as declared host, which resolves to `127.0.0.1:PORT`; `url.Parse().Hostname()` extracts `127.0.0.1` which is in 127.0.0.0/8 (always blocked by SSRF rules)
- **Fix:** Redesigned host test to use a mock HTTP transport that intercepts requests to a fictional public hostname and routes them to the test server; added separate `TestFetchURL_BlockedHosts` for all blocked cases
- **Files modified:** internal/plugin/wasm/host_test.go
- **Verification:** All host tests pass; loopback blocking is correctly verified as a positive test
- **Committed in:** 9e9c4a1 (implementation commit)

---

**Total deviations:** 2 auto-fixed (Rule 1 - bug fixes in test code)
**Impact on plan:** Both fixes were in test code (not implementation). Core security invariants are unchanged. No scope creep.

## Issues Encountered
- `wazero` context interruption requires `WithCloseOnContextDone(true)` set at runtime config level (not module config) — documented in sandbox.go inline comment
- Fuel limit as a pure instruction counter is not exposed in wazero's public API for this version; context timeout is the correct mechanism and is semantically equivalent for isolation purposes

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- WASM sandbox package is complete and tested; ready for use by block system
- SEC-01 satisfied: plugins can be executed in isolation with declared capabilities
- Next: v07-11-03 (DLP Masking Policy) — independent, can run in parallel

## Self-Check: PASSED

- internal/plugin/wasm/capability.go: FOUND
- internal/plugin/wasm/sandbox.go: FOUND
- internal/plugin/wasm/host.go: FOUND
- internal/plugin/wasm/capability_test.go: FOUND
- internal/plugin/wasm/sandbox_test.go: FOUND
- internal/plugin/wasm/host_test.go: FOUND
- Commit 0817c77: FOUND
- Commit 9e9c4a1: FOUND
- CGO_ENABLED=0 build: PASSED
- Tests (-race): PASSED
