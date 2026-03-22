---
phase: v03-03-self-service
plan: 01
subsystem: api, ui
tags: [openapi, import, multipart-upload, wizard, react, chi]

requires:
  - phase: v02-06-docs-polish
    provides: portal foundation with routes page
provides:
  - POST /api/v1/import/preview endpoint for OpenAPI spec parsing
  - POST /api/v1/import/apply endpoint for selective route/backend creation
  - Import wizard UI component (upload, preview, confirm)
  - Import button on routes page
affects: [v03-03-03-postman-kong, v03-05-polish]

tech-stack:
  added: []
  patterns: [multipart file upload handler, temp file pattern for parser, 3-step wizard dialog]

key-files:
  created:
    - internal/controlplane/handler_import.go
    - internal/controlplane/handler_import_test.go
    - web/app/(internal)/routes/import-wizard.tsx
  modified:
    - internal/controlplane/server.go
    - web/lib/api/types.ts
    - web/lib/api/hooks.ts
    - web/lib/api/client.ts
    - web/app/(internal)/routes/page.tsx

key-decisions:
  - "Multipart file upload to temp file for ParseOpenAPI (reuses existing file-based parser without refactoring)"
  - "Apply endpoint uses existing SaveRoute/SaveBackend store methods, 409 conflicts counted as skipped"
  - "Frontend prefix is applied on preview, not stored; re-sent on apply for consistency"

patterns-established:
  - "Import handler pattern: preview mutation returns data, apply mutation sends selected subset"
  - "3-step wizard dialog pattern: upload -> preview with checkboxes -> confirm with summary"

requirements-completed: [SS-3.1]

duration: 13min
completed: 2026-03-22
---

# Phase v03-03 Plan 01: API Onboarding Wizard Summary

**OpenAPI import with multipart preview endpoint, selective apply endpoint, and 3-step portal wizard (upload, checkbox preview, confirm)**

## Performance

- **Duration:** 13 min
- **Started:** 2026-03-22T08:47:20Z
- **Completed:** 2026-03-22T09:00:09Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- Backend import-preview endpoint accepts multipart OpenAPI file upload and returns parsed routes/backends
- Backend import-apply endpoint creates selected routes/backends via existing store, counting 409 conflicts as skipped
- Portal wizard with drag-and-drop upload, route/backend preview with checkboxes, and import confirmation
- Import button added to routes page alongside Create Route

## Task Commits

Each task was committed atomically:

1. **Task 1: Import preview/apply API endpoints** - `5d61d0a` (feat, TDD)
2. **Task 2: Import wizard UI component** - `e416428` (feat)

## Files Created/Modified
- `internal/controlplane/handler_import.go` - Preview and apply HTTP handlers
- `internal/controlplane/handler_import_test.go` - Table-driven tests for both endpoints
- `internal/controlplane/server.go` - Register import routes under /api/v1/import
- `web/lib/api/types.ts` - ImportPreviewResponse, ImportApplyRequest, ImportApplyResponse types
- `web/lib/api/hooks.ts` - useImportPreview and useImportApply mutation hooks
- `web/lib/api/client.ts` - apiClient.import.preview (FormData) and apiClient.import.apply methods
- `web/app/(internal)/routes/import-wizard.tsx` - 3-step import dialog component
- `web/app/(internal)/routes/page.tsx` - Import OpenAPI button and wizard dialog integration

## Decisions Made
- Multipart file upload to temp file for ParseOpenAPI: reuses the existing file-path-based parser without needing to refactor it to accept io.Reader
- Apply endpoint uses existing SaveRoute/SaveBackend store methods rather than creating a batch insert; 409 conflicts counted as skipped (matching fgctl behavior)
- Frontend applies prefix on both preview and apply for consistency

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- Concurrent agent commits (v03-03-02, v03-03-03) modified shared files (server.go, types.ts, hooks.ts, client.ts) during execution, requiring careful staging of only this plan's changes

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Import endpoints ready for extension with Postman/Kong parsers (v03-03-03)
- Wizard pattern can be extended with format selector dropdown when additional parsers land
- Routes page now has both manual creation and bulk import paths

## Self-Check: PASSED

All created files verified present. All commit hashes verified in git log.

---
*Phase: v03-03-self-service*
*Completed: 2026-03-22*
