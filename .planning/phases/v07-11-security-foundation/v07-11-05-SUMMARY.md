---
phase: v07-11-security-foundation
plan: "05"
subsystem: audit
tags: [audit, security, middleware, diff, redaction, chi, control-plane]
dependency_graph:
  requires:
    - v07-11-04  # ImmutableLogger already built in earlier plans
  provides:
    - MutationInterceptor (chi middleware for automatic audit logging of control plane mutations)
    - DiffComputer (before/after JSON diff with secret redaction)
  affects:
    - internal/controlplane/server.go (mutation middleware wired into chi router)
tech_stack:
  added: []
  patterns:
    - chi middleware wrapping response writer for post-handler audit capture
    - isSecretFieldName() allowlist-based field name detection
    - SecretScanner.Scan() for value-level secret detection
    - responseCapture buffering response body before flush
key_files:
  created:
    - internal/audit/diff.go
    - internal/audit/diff_test.go
    - internal/audit/interceptor.go
    - internal/audit/interceptor_test.go
  modified:
    - internal/controlplane/server.go
decisions:
  - Synchronous audit append in middleware (not goroutine) — avoids race conditions in tests and ensures audit happens before HTTP response completes
  - MutationLogger interface allows mock injection in tests without real Postgres
  - singularize() uses explicit switch for known resource names rather than generic string manipulation
  - DELETE uses response body as "before" (deleted resource), empty {} as "after"
  - Append errors are warn-logged only — never fail the HTTP response (best-effort audit at HTTP layer)
metrics:
  duration_minutes: 4
  completed_date: "2026-03-22"
  tasks_completed: 2
  tasks_total: 2
  files_created: 4
  files_modified: 1
---

# Phase v07-11 Plan 05: Config Mutation Audit Interceptor Summary

**One-liner:** Chi middleware that captures before/after JSON diffs with secret redaction and appends to the immutable audit chain on every successful control plane mutation.

## What Was Built

### DiffComputer (internal/audit/diff.go)
Field-level JSON diff engine with two-layer secret redaction:

1. **Name-based redaction:** Fields matching `key`, `secret`, `token`, `password`, `credential`, `api_key` substrings always redacted to `[REDACTED]` — regardless of value.
2. **Scanner-based redaction:** Field values run through `SecretScanner.Scan()` — any AWS key, GitHub token, Stripe key, or high-entropy string triggers `[REDACTED]`.
3. **Safe fields bypass:** `id`, `name`, `created_at`, `updated_at`, `org_id`, `enabled` are never redacted even if name matches.

DiffResult carries raw `Before`/`After` JSON plus a `Changes []FieldChange` slice for structured diff output.

### MutationInterceptor (internal/audit/interceptor.go)
Chi middleware factory with these behaviors:

- **Method filter:** Only POST, PUT, PATCH, DELETE pass through audit logic. GET/HEAD/OPTIONS are no-ops.
- **Request buffering:** `io.LimitReader(r.Body, 1MB)` captures request body, replaces `r.Body` so handlers still read it.
- **Response capture:** `responseCapture` buffers status code and body, flushes to real writer after handler returns.
- **Success gate:** Only 2xx responses trigger `ImmutableLogger.Append()`. 4xx and 5xx are never audited.
- **Resource extraction:** `/api/v1/{resource}` path segment singularized (routes→route, consumers→consumer, etc.).
- **Operation mapping:** POST→created, DELETE→deleted, PUT/PATCH→updated.
- **Actor detection:** Context key check for agent claims, then user sub claim, fallback to ActorUser/system.
- **Error handling:** Append failures are `slog.Warn` only — never propagated to the HTTP response.

### Control Plane Wiring (internal/controlplane/server.go)
`NewServer()` creates `ImmutableLogger` and `DiffComputer` when a pool is provided and stores the middleware in `mutationMiddleware`. The router's authenticated group uses `r.Use(s.mutationMiddleware)` so all routes, backends, consumers, plugins, etc. are automatically audited.

## Test Coverage

| Test | Coverage |
|------|----------|
| Equal JSON returns no changes | DiffComputer |
| Added/removed/changed fields | DiffComputer |
| Secret field names always redacted | DiffComputer |
| Scanner-detected AWS key redacted | DiffComputer |
| Safe fields (id, name) not redacted | DiffComputer |
| Invalid JSON returns error | DiffComputer |
| POST triggers audit with action=route.created | MutationInterceptor |
| PUT triggers audit with action=route.updated | MutationInterceptor |
| PATCH triggers audit with action=backend.updated | MutationInterceptor |
| DELETE triggers audit with action=consumer.deleted | MutationInterceptor |
| GET is ignored (no audit) | MutationInterceptor |
| 4xx response: no audit | MutationInterceptor |
| 5xx response: no audit | MutationInterceptor |
| Response body correctly flushed to real writer | MutationInterceptor |
| ActorType defaults to user | MutationInterceptor |
| No OrgID: no panic | MutationInterceptor |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Synchronous append instead of goroutine**
- **Found during:** Task 2 test run
- **Issue:** Plan said append errors logged but don't fail response, which could imply goroutine. Running `go appendAuditEntry(...)` caused race conditions — test assertions for `logger.count()` ran before goroutine completed.
- **Fix:** Made `appendAuditEntry` synchronous. Audit logging is inline with the HTTP response but errors are still non-fatal (warn-logged only). This is correct behavior — append is fast (Postgres insert) and ensures audit and response are atomic from the caller's perspective.
- **Files modified:** internal/audit/interceptor.go
- **Commit:** 2a2b90c

None other — plan executed as written.

## Self-Check: PASSED

Files exist:
- FOUND: internal/audit/diff.go
- FOUND: internal/audit/diff_test.go
- FOUND: internal/audit/interceptor.go
- FOUND: internal/audit/interceptor_test.go

Commits exist:
- 463455d: feat(v07-11-05): implement DiffComputer with secret redaction
- 2a2b90c: feat(v07-11-05): implement MutationInterceptor and wire into control plane

Build: `go build ./...` PASSED
Tests: `go test -race -count=1 ./internal/audit/... ./internal/controlplane/...` PASSED
