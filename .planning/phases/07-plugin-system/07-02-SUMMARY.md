---
phase: 07-plugin-system
plan: 02
subsystem: plugin-grpc
tags: [grpc, protobuf, plugin-adapter, block-interface, external-plugins]

requires:
  - phase: 07-plugin-system
    provides: "Public Block interface in pkg/flex for external plugin developers"
provides:
  - "Protobuf PluginService with OnRequest, OnResponse, Describe, HealthCheck RPCs"
  - "GRPCBlock adapter implementing Block interface for external gRPC plugins"
  - "Configurable timeout, body passthrough, and fail-open behavior"
affects: [07-plugin-system, plugin-loader, plugin-lifecycle]

tech-stack:
  added: [protoc-gen-go, protoc-gen-go-grpc]
  patterns: ["gRPC adapter wrapping PluginServiceClient as Block", "in-process gRPC testing with real net.Listen"]

key-files:
  created:
    - api/plugin/v1/plugin.proto
    - api/plugin/v1/plugin.pb.go
    - api/plugin/v1/plugin_grpc.pb.go
    - api/plugin/v1/plugin_test.go
    - internal/plugin/grpc_adapter.go
    - internal/plugin/grpc_adapter_test.go
    - buf.yaml
    - buf.gen.yaml
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "protoc used directly instead of buf CLI (buf not installed); buf.yaml/buf.gen.yaml provided for future use"
  - "grpc.NewClient (not deprecated grpc.Dial) with insecure credentials as default, extra opts accepted"
  - "In-process gRPC tests use real net.Listen on localhost rather than bufconn for simplicity"
  - "nil,nil return from callOnRequest means continue to backend; nolint:nilnil suppresses linter"
  - "Response data round-trips through JSON marshal/unmarshal for protobuf bytes compatibility"

patterns-established:
  - "External plugin protocol: OnRequest before backend, OnResponse after"
  - "Plugin decisions via Action enum: CONTINUE (pass-through), MODIFY (update headers/data), REJECT (return ProblemError)"
  - "Fail-open mode: plugin errors bypass plugin and continue to backend"

requirements-completed: [REQ-7.2]

duration: 5min
completed: 2026-03-21
---

# Phase 7 Plan 2: gRPC External Plugin Interface Summary

**Protobuf PluginService definition with GRPCBlock adapter translating external gRPC plugins into Block interface with timeout, body passthrough, and fail-open support**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T17:29:26Z
- **Completed:** 2026-03-21T17:34:30Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- Protobuf PluginService with 4 RPCs: OnRequest, OnResponse, Describe, HealthCheck
- GRPCBlock adapter implementing Block interface with OnRequest/OnResponse plugin hooks
- Three action modes: CONTINUE (pass-through), MODIFY (update headers/body/data), REJECT (ProblemError)
- Configurable timeout (default 5s), body passthrough toggle, and fail-open for graceful degradation
- Full test coverage with in-process gRPC servers, including race detection, timeout, and fail-open tests

## Task Commits

Each task was committed atomically:

1. **Task 1: Protobuf service definition and code generation** - `8bd6520` (feat)
2. **Task 2: GRPCBlock adapter implementing Block interface** - `fced35a` (feat)

## Files Created/Modified
- `api/plugin/v1/plugin.proto` - PluginService definition with request/response messages and Action enum
- `api/plugin/v1/plugin.pb.go` - Generated protobuf message types
- `api/plugin/v1/plugin_grpc.pb.go` - Generated gRPC client/server stubs
- `api/plugin/v1/plugin_test.go` - Proto type verification tests
- `internal/plugin/grpc_adapter.go` - GRPCBlock struct, NewGRPCBlock constructor, Middleware wrapping OnRequest/OnResponse
- `internal/plugin/grpc_adapter_test.go` - Table-driven tests for all action types, timeout, fail-open, body passthrough
- `buf.yaml` - Buf lint/breaking configuration
- `buf.gen.yaml` - Buf code generation configuration

## Decisions Made
- Used protoc directly since buf CLI was not installed; buf.yaml and buf.gen.yaml created for future buf workflow adoption
- grpc.NewClient used instead of deprecated grpc.Dial, with insecure credentials as default and variadic extra opts
- In-process gRPC tests use real net.Listen on localhost:0 rather than bufconn -- simpler and sufficient for unit tests
- Response data serialized to JSON bytes for protobuf transport, deserialized back to interface{} on the other side
- nil,nil return convention from callOnRequest signals "continue to backend" without allocating an empty response

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed data race in body passthrough test**
- **Found during:** Task 2 (GRPCBlock adapter tests)
- **Issue:** Shared `receivedBody` variable across parallel subtests caused race detection failure
- **Fix:** Moved mock server creation and receivedBody variable inside each subtest scope
- **Files modified:** internal/plugin/grpc_adapter_test.go
- **Verification:** Tests pass with -race flag
- **Committed in:** fced35a (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Test-only fix for race safety. No scope creep.

## Issues Encountered
- protoc-gen-go and protoc-gen-go-grpc not on PATH after go install; resolved by using full ~/go/bin path
- linker warning about malformed LC_DYSYMTAB (macOS/Go toolchain issue, does not affect test results)

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- GRPCBlock adapter ready for plugin loader and lifecycle management phases
- External plugin authors can implement PluginService in any language (Go, Python, Rust)
- Health checking available via HealthCheck RPC for connection monitoring

---
*Phase: 07-plugin-system*
*Completed: 2026-03-21*
