---
phase: v07-11-security-foundation
plan: "06"
subsystem: audit
tags: [audit, export, streaming, ndjson, csv, siem, security]
dependency_graph:
  requires:
    - internal/audit/immutable.go   # ImmutableAuditEntry, ImmutableAuditListParams
    - internal/audit/chain.go       # ChainVerifier.VerifyFromDB
  provides:
    - internal/audit/export.go      # Exporter.Stream (NDJSON + CSV)
    - internal/controlplane/handler_audit.go  # GET /audit, GET /audit/verify
  affects:
    - internal/controlplane/server.go         # AuditHandler wired into route group
tech_stack:
  added: []
  patterns:
    - cursor-based streaming pagination (500 rows/page)
    - http.Flusher for progressive streaming
    - NDJSON (newline-delimited JSON) per SIEM conventions
    - RFC 4180 CSV via encoding/csv stdlib
key_files:
  created:
    - internal/audit/export.go
    - internal/audit/export_test.go
    - internal/controlplane/handler_audit.go
    - internal/controlplane/handler_audit_test.go
  modified:
    - internal/controlplane/server.go
decisions:
  - "NewTestExporter exported (not test-only helper) to allow cross-package handler tests without testcontainers"
  - "nopAuditHandler uses NewTestExporter with empty response when pool is nil — avoids nil panic in test Server"
  - "verifyResponse.entries_checked returns -1 for valid chains, brokenAt for broken ones — matches spec intent"
metrics:
  duration_seconds: 330
  completed_date: "2026-03-22"
  tasks_completed: 2
  tasks_total: 2
  files_created: 4
  files_modified: 1
---

# Phase v07-11 Plan 06: Audit Log Export API Summary

Streaming audit export API (NDJSON + CSV) with chain integrity verification, wired into the control plane.

## What Was Built

### internal/audit/export.go

`Exporter` struct with `Stream(ctx, w, orgID, params)` method:
- Cursor-based pagination (500 rows/page via `ListImmutableAudit`)
- `FormatJSON`: marshals each `ImmutableAuditEntry` to one JSON line + `\n` (NDJSON)
- `FormatCSV`: RFC 4180 CSV via `encoding/csv`, header row + 10 columns (id, org_id, actor_type, actor_id, action, resource_type, resource_id, ip, created_at, prev_hash) — details column omitted for size
- `http.Flusher` flush after each page for progressive delivery to SIEM clients
- Context cancellation checked before each page; returns `ctx.Err()` on cancel
- `NewTestExporter(fn)` exported constructor for test injection without a DB pool

### internal/controlplane/handler_audit.go

`AuditHandler` with two endpoints:
- `GET /audit` — validates `format` (json|csv), `from`, `to` params; sets `Content-Type` and `Content-Disposition: attachment; filename="audit-{orgID}-{ts}.{ext}"`; calls `Exporter.Stream`; logs warning if stream errors after headers sent
- `GET /audit/verify` — validates required `from`/`to`; 5-second context timeout; calls `ChainVerifier.VerifyFromDB`; returns `{"valid": bool, "broken_at": int, "entries_checked": int}`; HTTP 200 for both valid and broken chains

### internal/controlplane/server.go

`Server.newAuditHandler()` wired into the `OrgContextMiddleware` route group alongside other handlers. Nop exporter used when pool is nil.

## Test Coverage

- `TestExporter_JSON_empty` — zero entries produces empty output
- `TestExporter_JSON_two_entries` — two NDJSON lines, each parseable as `ImmutableAuditEntry`
- `TestExporter_CSV_two_entries` — header row + 2 data rows, 10 columns each
- `TestExporter_CSV_special_chars` — commas/quotes in actor_id properly quoted by encoding/csv
- `TestExporter_context_cancellation` — returns `context.Canceled` after first page
- `TestExporter_pagination_cursor_loop` — verifies cursor threading across two pages, all entries in output
- `TestAuditHandler_HandleExport_JSON_content_type` — application/x-ndjson
- `TestAuditHandler_HandleExport_CSV_content_type` — text/csv; charset=utf-8
- `TestAuditHandler_HandleExport_default_format_is_json` — omitted format defaults to json
- `TestAuditHandler_HandleExport_invalid_format_returns_400` — non-json/csv returns 400
- `TestAuditHandler_HandleExport_invalid_from_returns_400` — malformed RFC3339 returns 400
- `TestAuditHandler_HandleExport_from_after_to_returns_400` — temporal ordering validated
- `TestAuditHandler_HandleExport_content_disposition_contains_org_id` — org ID embedded in filename
- `TestAuditHandler_HandleExport_passes_from_to_params_to_exporter` — time range forwarded correctly
- `TestAuditHandler_HandleVerify_missing_params_returns_400` — missing from/to/both return 400
- `TestAuditHandler_HandleVerify_valid_chain_returns_json` — valid=true, broken_at=-1
- `TestAuditHandler_HandleVerify_broken_chain_returns_json_with_valid_false` — valid=false, broken_at=N
- `TestAuditHandler_HandleVerify_from_after_to_returns_400` — temporal ordering validated

## Deviations from Plan

None - plan executed exactly as written.

## Self-Check

- [x] `internal/audit/export.go` created
- [x] `internal/audit/export_test.go` created
- [x] `internal/controlplane/handler_audit.go` created
- [x] `internal/controlplane/handler_audit_test.go` created
- [x] `internal/controlplane/server.go` modified
- [x] All exporter tests pass with -race
- [x] All handler tests pass with -race
- [x] `go build ./...` passes
