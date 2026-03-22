---
phase: v03-02-billing
plan: 03
subsystem: billing
tags: [openmeter, cloudevents, outbox, drain, docker-compose, kafka]

requires:
  - phase: v03-02-billing-01
    provides: "Outbox with BatchClaim, MarkSent, DeleteOlderThan; domain.UsageEvent"
provides:
  - "OpenMeterClient: CloudEvents HTTP POST to OpenMeter with retry"
  - "MeterSink interface for testable metering backends"
  - "DrainWorker: background loop draining outbox to MeterSink"
  - "OutboxStore interface for drain worker dependency injection"
  - "Docker Compose billing stack (OpenMeter + Kafka + Postgres)"
  - "OpenMeter meter definitions (requests, tokens, bytes)"
affects: [v03-02-billing-04, gateway-startup, observability]

tech-stack:
  added: [openmeter, cloudevents, bitnami-kafka]
  patterns: [outbox-drain, cloudevents-batch-ingest, errgroup-background-loops]

key-files:
  created:
    - internal/billing/openmeter.go
    - internal/billing/openmeter_test.go
    - internal/billing/drain.go
    - internal/billing/drain_test.go
    - deploy/docker-compose.billing.yml
    - deploy/openmeter-config.yaml
  modified: []

key-decisions:
  - "OutboxStore interface defined in drain.go (consumer package) for testability"
  - "CloudEvents batch format (application/cloudevents-batch+json) for OpenMeter ingest"
  - "Retry only on 5xx/network errors, immediate fail on 4xx (bad data)"
  - "Separate cleanup loop in errgroup alongside drain loop"

patterns-established:
  - "OutboxStore interface: consumer-defined interface for outbox operations"
  - "MeterSink interface: pluggable metering backend for drain worker"
  - "errgroup dual-loop: drain + cleanup as tracked goroutines"

requirements-completed: [BIL-2.1, BIL-2.3]

duration: 5min
completed: 2026-03-22
---

# Phase v03-02 Plan 03: Outbox Drain & OpenMeter Client Summary

**OpenMeter HTTP client with CloudEvents batch ingest, drain worker shipping outbox events with retry/cleanup, and local docker-compose billing stack**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-22T08:25:54Z
- **Completed:** 2026-03-22T08:30:55Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- OpenMeter client sends CloudEvents 1.0 batches with exponential backoff retry on 5xx
- Drain worker claims outbox batches, ships to OpenMeter, marks sent only on success
- Cleanup loop deletes sent events past 7-day retention
- Docker Compose with OpenMeter, Kafka (KRaft mode), and Postgres for local dev
- 3 OpenMeter meters defined: api-requests (COUNT), api-tokens (SUM), api-bytes (SUM)

## Task Commits

Each task was committed atomically:

1. **Task 1: OpenMeter HTTP client** - `5c6bc1e` (test) -> `7147744` (feat)
2. **Task 2: Drain worker and docker-compose** - `35fe7ac` (test) -> `d0a87e3` (feat)

_TDD: each task has separate test and implementation commits._

## Files Created/Modified
- `internal/billing/openmeter.go` - OpenMeterClient, MeterSink interface, CloudEvent struct, retry logic
- `internal/billing/openmeter_test.go` - 8 tests: CloudEvent conversion, ingest success/retry/4xx/empty
- `internal/billing/drain.go` - DrainWorker, OutboxStore interface, DrainConfig, drain+cleanup loops
- `internal/billing/drain_test.go` - 5 tests: drainOnce success/failure/empty, Run cancel, cleanup
- `deploy/docker-compose.billing.yml` - OpenMeter + Kafka + Postgres services
- `deploy/openmeter-config.yaml` - 3 meter definitions (requests, tokens, bytes)

## Decisions Made
- OutboxStore interface in consumer package (drain.go) rather than in outbox.go, following project convention of interfaces defined where consumed
- CloudEvents batch format (`application/cloudevents-batch+json`) as required by OpenMeter API
- Retry backoffs at 100ms, 500ms, 2s -- fast enough for drain loop cadence, not too aggressive
- Separate cleanup goroutine in errgroup rather than inline check in drain loop -- cleaner separation

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- Pre-existing `go build ./...` failure in `internal/controlplane/handler_billing.go` (references HandleGetUsage/HandleGetAlerts methods not yet implemented). Out of scope for this plan; `go build ./internal/billing/...` passes cleanly.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Drain worker ready to be wired into gateway startup (needs errgroup slot)
- OpenMeterClient needs OPENMETER_URL and OPENMETER_API_KEY env vars at startup
- Docker Compose provides local OpenMeter for integration testing

---
*Phase: v03-02-billing*
*Completed: 2026-03-22*
