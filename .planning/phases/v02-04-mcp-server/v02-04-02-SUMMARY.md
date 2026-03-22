---
phase: v02-04-mcp-server
plan: 02
subsystem: api
tags: [webhook, hmac-sha256, event-driven, crypto/rand, chi, pgx]

# Dependency graph
requires:
  - phase: v02-04-mcp-server
    provides: control plane server structure, org context middleware, RLS patterns
provides:
  - webhook_endpoints and webhook_deliveries tables with RLS
  - Delivery engine with HMAC-SHA256 signing and retry
  - Event emitter interface with buffered async channel
  - REST API for webhook endpoint CRUD
affects: [v02-04-mcp-server, control-plane-handlers]

# Tech tracking
tech-stack:
  added: []
  patterns: [async event delivery via buffered channel, HMAC-SHA256 webhook signing, SSRF prevention]

key-files:
  created:
    - internal/config/migrations/013_create_webhooks.up.sql
    - internal/config/migrations/013_create_webhooks.down.sql
    - internal/webhook/types.go
    - internal/webhook/store.go
    - internal/webhook/store_test.go
    - internal/webhook/delivery.go
    - internal/webhook/delivery_test.go
    - internal/webhook/emitter.go
    - internal/webhook/emitter_test.go
    - internal/controlplane/handler_webhooks.go
    - internal/controlplane/handler_webhooks_test.go
  modified:
    - internal/controlplane/server.go
    - internal/controlplane/server_nop.go

key-decisions:
  - "Signing secrets generated server-side with crypto/rand (whsec_ prefix), shown once on creation"
  - "SSRF prevention blocks private IPs, localhost, and cloud metadata endpoints at validation time"
  - "Emitter uses buffered channel (256) with non-blocking send -- drops events rather than blocking request handlers"

patterns-established:
  - "Webhook signing: HMAC-SHA256 hex digest of body using endpoint secret"
  - "Async event delivery: buffered channel decouples emission from HTTP handling"
  - "Secret masking: json:\"-\" tag on Secret field, only shown in creation response"

requirements-completed: [MCP-4.2]

# Metrics
duration: 7min
completed: 2026-03-22
---

# Phase v02-04 Plan 02: Webhook Event System Summary

**Webhook event system with HMAC-SHA256 signed delivery, 3-attempt exponential backoff retry, async emitter via buffered channel, and REST CRUD API with SSRF prevention**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-22T00:28:37Z
- **Completed:** 2026-03-22T00:36:07Z
- **Tasks:** 2
- **Files modified:** 13

## Accomplishments
- webhook_endpoints and webhook_deliveries tables with RLS and org isolation
- Delivery engine: HMAC-SHA256 signing, 3 retries with exponential backoff (1s, 4s, 16s), io.LimitReader on response bodies
- 10 event type constants covering route, consumer, plugin, and config mutations
- Async emitter with 256-capacity buffered channel, errgroup-tracked worker goroutines
- REST API with secret masking, SSRF validation, and crypto/rand secret generation

## Task Commits

Each task was committed atomically:

1. **Task 1: Webhook schema, store, and delivery engine** - `babdf40` (feat)
2. **Task 2: Event emitter and webhook management API** - `49a92e6` (feat)

## Files Created/Modified
- `internal/config/migrations/013_create_webhooks.up.sql` - webhook_endpoints + webhook_deliveries tables with RLS
- `internal/config/migrations/013_create_webhooks.down.sql` - migration rollback
- `internal/webhook/types.go` - 10 event constants, WebhookEndpoint/Delivery/Payload domain types
- `internal/webhook/store.go` - CRUD for endpoints + delivery logging with org-scoped RLS
- `internal/webhook/store_test.go` - Event constant and type validation tests
- `internal/webhook/delivery.go` - HTTP delivery with HMAC-SHA256 and retry logic
- `internal/webhook/delivery_test.go` - Signature verification, retry/no-retry, max attempts, cancellation tests
- `internal/webhook/emitter.go` - Async event emitter with buffered channel and errgroup worker
- `internal/webhook/emitter_test.go` - Channel send, channel-full drop, stop tests
- `internal/controlplane/handler_webhooks.go` - REST CRUD with SSRF prevention and secret masking
- `internal/controlplane/handler_webhooks_test.go` - Create, list, get, delete, SSRF blocking, delivery listing tests
- `internal/controlplane/server.go` - Wired webhook routes into /api/v1/webhooks
- `internal/controlplane/server_nop.go` - Nop webhook store for testing without DB

## Decisions Made
- Signing secrets generated server-side with crypto/rand (whsec_ prefix), shown once on creation only -- follows standard webhook secret patterns
- SSRF prevention implemented at URL validation time, blocking private IPs, localhost, and cloud metadata endpoints
- Emitter uses non-blocking channel send -- drops events rather than blocking HTTP request handlers when channel is full
- Delivery records use ON CONFLICT DO UPDATE to upsert retry attempts under the same delivery ID

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Webhook infrastructure ready for integration with config mutation handlers
- Emitter can be wired into route/consumer/plugin CRUD handlers to emit events on mutations
- Store queries use RLS for multi-tenant isolation

---
*Phase: v02-04-mcp-server*
*Completed: 2026-03-22*
