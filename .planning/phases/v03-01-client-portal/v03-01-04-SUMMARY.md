---
phase: v03-01-client-portal
plan: 04
subsystem: ui
tags: [sdk, code-generation, jszip, react, next.js, scope-selector]

requires:
  - phase: v03-01-02
    provides: "Permissions model (NULL = unrestricted, non-null array = restricted scopes)"
provides:
  - "SDK code generation for curl, Python, Go, TypeScript"
  - "ZIP download of SDK packages with README"
  - "Getting Started guide component with 4-step flow"
  - "Scope selector component for restricted API key creation"
  - "SDK and Getting Started tabs on API detail page"
affects: [v03-01-client-portal]

tech-stack:
  added: [jszip, shadcn-checkbox, shadcn-tabs]
  patterns: [template-based-code-generation, blob-download, scope-selector-pattern]

key-files:
  created:
    - web/lib/sdk/templates.ts
    - web/lib/sdk/generate.ts
    - web/components/client/sdk-viewer.tsx
    - web/components/client/getting-started-guide.tsx
    - web/components/client/scope-selector.tsx
  modified:
    - web/lib/api/types.ts
    - web/app/(client)/catalog/[id]/page.tsx
    - web/app/(client)/keys/page.tsx

key-decisions:
  - "Template functions generate idiomatic code per language rather than using a generic template engine"
  - "JSZip for client-side ZIP generation to avoid server round-trip"
  - "Scope format uses api:{id}:read/write pattern matching Go backend's HasScope implementation"

patterns-established:
  - "SDK template pattern: language-specific functions taking { baseUrl, apiKey, apiName } params"
  - "Blob download pattern: generateZip -> createObjectURL -> anchor click -> revokeObjectURL"

requirements-completed: [CP-1.3, CP-1.5, CP-1.6]

duration: 4min
completed: 2026-03-22
---

# Phase v03-01 Plan 04: SDK Code Generation & Scope Selector Summary

**SDK code snippets in 4 languages with ZIP download, getting started guides with user's key pre-filled, and scoped key creation via permission selector**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T07:58:01Z
- **Completed:** 2026-03-22T08:02:28Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- SDK templates generating idiomatic code for curl, Python, Go, and TypeScript pre-filled with user's API key and base URL
- ZIP download of SDK packages using JSZip with README included
- Getting Started guide with 4-step subscribe-key-install-call flow
- Scope selector with per-API read/write checkboxes for restricted key creation
- API detail page now has 4 tabs: Documentation, Overview, SDK, Getting Started

## Task Commits

Each task was committed atomically:

1. **Task 1: SDK generation engine + scope selector + types** - `57d9ed8` (feat)
2. **Task 2: SDK viewer + getting started guide + integrate into pages** - `5875a0c` (feat)

## Files Created/Modified
- `web/lib/sdk/templates.ts` - Code templates for curl, Python, Go, TypeScript with sanitized names
- `web/lib/sdk/generate.ts` - generateSDK and generateZip functions using JSZip
- `web/components/client/sdk-viewer.tsx` - Tabbed code viewer with copy and ZIP download
- `web/components/client/getting-started-guide.tsx` - 4-step guide with language tabs and key pre-fill
- `web/components/client/scope-selector.tsx` - Multi-select scope picker with read/write per API
- `web/lib/api/types.ts` - Added permissions field to ClientAPIKey
- `web/app/(client)/catalog/[id]/page.tsx` - Added SDK and Getting Started tabs
- `web/app/(client)/keys/page.tsx` - Added key creation dialog with scope selector

## Decisions Made
- Template functions generate idiomatic code per language (requests for Python, net/http for Go, fetch for TS) rather than a generic template engine -- produces more natural-looking SDK code
- JSZip for client-side ZIP creation avoids a server round-trip for downloads
- Scope format `api:{id}:read/write` matches the Go backend's `HasScope` wildcard matching implementation from v03-01-02

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All client portal UI features complete (catalog, keys, usage, webhooks, orgs, SDK, guides)
- Ready for any remaining client portal plans or billing phase

## Self-Check: PASSED

- All 5 created files exist on disk
- Commit 57d9ed8 (Task 1) verified
- Commit 5875a0c (Task 2) verified
- pnpm build passes

---
*Phase: v03-01-client-portal*
*Completed: 2026-03-22*
