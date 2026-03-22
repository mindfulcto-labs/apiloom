---
phase: v03-03-self-service
plan: 03
subsystem: api
tags: [postman, kong, importer, parser, cli, fgctl]

requires:
  - phase: v03-03-self-service
    provides: ImportResult type and OpenAPI parser (plan 01)
provides:
  - ParsePostman function for Postman Collection v2.1 import
  - ParseKong function for Kong declarative YAML import
  - fgctl import postman and fgctl import kong subcommands
  - Format-aware preview endpoint supporting all three formats
affects: [v03-03-self-service, portal-wizard]

tech-stack:
  added: []
  patterns: [shared handleImportResult for CLI commands, parseByFormat dispatch in handler]

key-files:
  created:
    - internal/importer/postman.go
    - internal/importer/postman_test.go
    - internal/importer/kong.go
    - internal/importer/kong_test.go
    - testdata/collection.json
    - testdata/kong.yaml
  modified:
    - cmd/fgctl/import.go
    - internal/controlplane/handler_import.go

key-decisions:
  - "Postman types defined locally (no external dependency) since v2.1 schema is straightforward"
  - "Kong parser uses gopkg.in/yaml.v3 already in go.mod for Lura config"
  - "Shared handleImportResult helper eliminates duplication across three import RunE functions"
  - "parseByFormat in handler_import.go dispatches by query parameter for wizard UI flexibility"

patterns-established:
  - "Import parser contract: func Parse*(filePath string) (*ImportResult, error)"
  - "CLI import commands share flags/flow via handleImportResult helper"

requirements-completed: [SS-3.2]

duration: 6min
completed: 2026-03-22
---

# Phase v03-03 Plan 03: Postman & Kong Import Parsers Summary

**Postman v2.1 and Kong declarative YAML parsers producing shared ImportResult, with fgctl subcommands and format-aware backend preview endpoint**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T08:46:21Z
- **Completed:** 2026-03-22T08:52:17Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- Postman parser flattens nested folders into route name prefixes, extracts baseUrl from collection variables, generates auth warnings
- Kong parser maps services to backends with protocol://host:port URLs, routes to RouteSpec, and generates plugin warnings
- Both parsers return the same ImportResult type as OpenAPI parser, making them interchangeable
- fgctl import postman/kong commands with --dry-run and --prefix flags
- Backend preview endpoint accepts format=postman|kong|openapi query parameter

## Task Commits

Each task was committed atomically:

1. **Task 1: Postman + Kong parsers (TDD RED)** - `b491bfd` (test)
2. **Task 1: Postman + Kong parsers (TDD GREEN)** - `446538c` (feat)
3. **Task 2: fgctl subcommands + backend endpoint** - `15e2e6a` (feat)

## Files Created/Modified
- `internal/importer/postman.go` - Postman Collection v2.1 parser with folder flattening and auth detection
- `internal/importer/postman_test.go` - Table-driven tests: valid collection, nested folders, auth warnings, v1.0 rejection
- `internal/importer/kong.go` - Kong declarative YAML parser with service-to-backend mapping
- `internal/importer/kong_test.go` - Table-driven tests: v3.0/v2.1 parsing, plugin warnings, default method
- `cmd/fgctl/import.go` - Added importPostmanCmd, importKongCmd, shared handleImportResult helper
- `internal/controlplane/handler_import.go` - Added parseByFormat for format=postman|kong support
- `testdata/collection.json` - Postman test fixture
- `testdata/kong.yaml` - Kong test fixture

## Decisions Made
- Postman v2.1 types defined locally rather than importing an external schema package -- the format is simple enough that local structs suffice
- Kong parser uses gopkg.in/yaml.v3 already present in go.mod
- Refactored runImportOpenAPI to use shared handleImportResult, reducing code duplication across three commands
- Backend preview endpoint uses query parameter dispatch rather than separate endpoints per format

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All three import formats (OpenAPI, Postman, Kong) share the same ImportResult contract
- Portal wizard can use the format query parameter to support file uploads in any format
- Test fixtures in testdata/ available for integration testing

---
*Phase: v03-03-self-service*
*Completed: 2026-03-22*
