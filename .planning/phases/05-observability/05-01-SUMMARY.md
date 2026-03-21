---
phase: 05-observability
plan: 01
subsystem: observability
tags: [opentelemetry, prometheus, slog, tracing, metrics, logging, w3c-traceparent]

requires:
  - phase: 01-gateway-core
    provides: "Chi router, Block interface, HTTP server"
provides:
  - "OTel TracerProvider with OTLP gRPC export and noop fallback"
  - "TracingMiddleware with W3C traceparent/tracestate propagation"
  - "Prometheus metrics registry with request, upstream, and config reload metrics"
  - "MetricsMiddleware with chi route pattern cardinality control"
  - "MetricsHandler for /metrics endpoint"
  - "LoggingMiddleware with structured JSON output and header redaction"
affects: [05-02, 05-03, server-wiring, main-integration]

tech-stack:
  added: [go.opentelemetry.io/otel v1.42.0, go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc, github.com/prometheus/client_golang v1.23.2]
  patterns: [statusWriter response wrapper, lazy tracer resolution from global provider, sensitive header redaction map]

key-files:
  created:
    - internal/observability/tracing.go
    - internal/observability/tracing_test.go
    - internal/observability/metrics.go
    - internal/observability/metrics_test.go
    - internal/observability/logging.go
    - internal/observability/logging_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Lazy tracer resolution (inside handler func, not at middleware creation) avoids global state races in tests"
  - "semconv v1.40.0 to match OTel SDK resource.Default() schema URL"
  - "Histogram buckets: 5ms to 10s covering p50/p95/p99 for typical API latency"
  - "Per-request logging at configurable slog.Level (debug default) to prevent log flood at high RPS"
  - "statusWriter shared between tracing and metrics middleware for response code capture"

patterns-established:
  - "statusWriter: wraps http.ResponseWriter to capture status code for observability"
  - "sensitiveHeaders map: canonical header names mapped to bool for O(1) redaction lookup"
  - "Noop fallback: InitTracer with empty OTLP endpoint sets noop provider, never panics"

requirements-completed: [REQ-5.1, REQ-5.2, REQ-5.3]

duration: 5min
completed: 2026-03-21
---

# Phase 5 Plan 1: Core Observability Summary

**OTel tracing with W3C propagation, Prometheus metrics with cardinality-controlled route labels, and structured JSON logging with sensitive header redaction**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T16:23:55Z
- **Completed:** 2026-03-21T16:29:31Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- OTel TracerProvider with OTLP gRPC exporter, configurable sampling, and noop fallback for missing endpoints
- Prometheus registry with 6 metric families: request total/duration, upstream total/duration, active connections, config reload counter
- Structured logging middleware emitting JSON with trace_id, request_id, method, path, status, latency_ms
- Sensitive header redaction (Authorization, Cookie, X-Api-Key) enforced in all log output
- W3C traceparent/tracestate propagation via OTel propagators

## Task Commits

Each task was committed atomically:

1. **Task 1: OTel tracing provider and Prometheus metrics registry** - `43ed047` (feat)
2. **Task 2: Structured request logging middleware** - `6012e79` (feat)

_Both tasks followed TDD: RED (failing tests) -> GREEN (implementation) -> verify_

## Files Created/Modified
- `internal/observability/tracing.go` - TracerProvider init, shutdown, TracingMiddleware with W3C propagation
- `internal/observability/tracing_test.go` - Tests for InitTracer noop/valid, middleware span creation, W3C propagation
- `internal/observability/metrics.go` - Prometheus registry, MetricsMiddleware, MetricsHandler
- `internal/observability/metrics_test.go` - Tests for metric registration, middleware recording, /metrics handler
- `internal/observability/logging.go` - LoggingMiddleware with header redaction and trace correlation
- `internal/observability/logging_test.go` - Tests for field emission, header redaction, trace ID extraction
- `go.mod` - Added OTel and Prometheus dependencies
- `go.sum` - Updated checksums

## Decisions Made
- Lazy tracer resolution (inside handler, not at middleware creation) to avoid global OTel state race conditions in parallel tests
- Used semconv v1.40.0 to match OTel SDK v1.42.0 resource.Default() schema URL (v1.26.0 caused schema conflict)
- statusWriter pattern shared between tracing and metrics middleware to capture HTTP response codes
- Per-request logging defaults to debug level to prevent log flood at production traffic levels

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] OTel semconv schema URL conflict**
- **Found during:** Task 1 (TracerProvider initialization)
- **Issue:** semconv v1.26.0 conflicted with OTel SDK v1.42.0 which uses schema URL v1.40.0 in resource.Default()
- **Fix:** Updated import to semconv v1.40.0
- **Files modified:** internal/observability/tracing.go
- **Verification:** InitTracer tests pass without schema conflict error
- **Committed in:** 43ed047 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary version alignment. No scope creep.

## Issues Encountered
None beyond the semconv version fix documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Observability package ready for wiring into server.go and main.go (Plan 05-02/05-03)
- All middleware functions follow standard func(http.Handler) http.Handler signature for chi router compatibility
- Prometheus registry ready for MetricsHandler registration on /metrics endpoint

---
*Phase: 05-observability*
*Completed: 2026-03-21*
