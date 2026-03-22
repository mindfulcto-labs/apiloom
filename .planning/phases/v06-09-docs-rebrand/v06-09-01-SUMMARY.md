---
phase: v06-09-docs-rebrand
plan: 01
subsystem: ui
tags: [rebrand, next.js, react, metadata, sidebar]

requires:
  - phase: v06-08
    provides: "Existing UI with FlexGateway branding"
provides:
  - "Complete Apiloom branding across all portal UI, docs, login, sidebar, metadata"
  - "Apiloom-branded README.md"
affects: [v06-09-02, all-future-ui-plans]

tech-stack:
  added: []
  patterns: ["Apiloom branding convention: AL logo initials, apiloom.io domain"]

key-files:
  created: []
  modified:
    - web/app/layout.tsx
    - web/app/docs/layout.tsx
    - web/app/login/page.tsx
    - web/components/portal/sidebar.tsx
    - web/components/client/client-sidebar.tsx
    - web/components/portal/first-run-wizard.tsx
    - web/app/(internal)/ai-gateway/page.tsx
    - web/app/(internal)/plugins/page.tsx
    - web/app/(client)/getting-started/page.tsx
    - web/app/(client)/billing/plans-section.tsx
    - web/e2e/smoke.spec.ts
    - web/lib/api/mock-catalog.ts
    - web/lib/stores/settings-store.ts
    - web/scripts/seed-demo-data.ts
    - README.md

key-decisions:
  - "Logo initials changed from FG to AL for Apiloom"
  - "All flexgateway.io URLs replaced with apiloom.io"
  - "Repo name (flex-gateway) and CLI (fgctl) kept unchanged per requirements"

patterns-established:
  - "Brand name: Apiloom (not FlexGateway) in all user-facing text"
  - "Domain: apiloom.io for all URLs (api, auth, docs, app subdomains)"

requirements-completed: [REBRAND-01]

duration: 2min
completed: 2026-03-22
---

# Phase v06-09 Plan 01: UI Rebrand Summary

**Complete FlexGateway-to-Apiloom rebrand across 15 files: metadata, sidebars, login, docs, mock data URLs, settings defaults, code examples, E2E tests, and README**

## Performance

- **Duration:** 2 min
- **Started:** 2026-03-22T17:18:21Z
- **Completed:** 2026-03-22T17:20:45Z
- **Tasks:** 1
- **Files modified:** 15

## Accomplishments
- Zero instances of "FlexGateway" or "Flex Gateway" remain in any .tsx/.ts file under web/
- All page titles, sidebar logos, and metadata now show "Apiloom"
- All mock data URLs updated from flexgateway.io to apiloom.io
- README.md fully rebranded
- TypeScript compiles cleanly after all changes
- E2E smoke test updated to expect Apiloom title

## Task Commits

Each task was committed atomically:

1. **Task 1: Replace all FlexGateway references with Apiloom** - `8f72246` (feat)

## Files Created/Modified
- `web/app/layout.tsx` - Root metadata title and description
- `web/app/docs/layout.tsx` - Docs nav title
- `web/app/login/page.tsx` - Login heading and logo initials
- `web/components/portal/sidebar.tsx` - Internal sidebar logo and text
- `web/components/client/client-sidebar.tsx` - Client sidebar logo and text
- `web/components/portal/first-run-wizard.tsx` - Welcome dialog title
- `web/app/(internal)/ai-gateway/page.tsx` - Docs link URL
- `web/app/(internal)/plugins/page.tsx` - Auth config URLs, audience, X-Powered-By header
- `web/app/(client)/getting-started/page.tsx` - All code example URLs and page subtitle
- `web/app/(client)/billing/plans-section.tsx` - Sales email address
- `web/e2e/smoke.spec.ts` - Title regex assertion
- `web/lib/api/mock-catalog.ts` - All mock API base_url fields
- `web/lib/stores/settings-store.ts` - Gateway name, URL, CORS origins, alert email
- `web/scripts/seed-demo-data.ts` - Seeder banner text
- `README.md` - Project name, description, helm commands, chart path

## Decisions Made
- Logo initials changed from "FG" to "AL" to match Apiloom brand
- All flexgateway.io domain references updated to apiloom.io across subdomains (api, auth, docs, app)
- Repo name flex-gateway and CLI fgctl left unchanged per explicit requirements
- Also caught and updated references in settings-store.ts and seed-demo-data.ts that were not in the original plan file list (Rule 2 -- missing critical for brand consistency)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing Critical] Updated settings-store.ts defaults**
- **Found during:** Task 1 (comprehensive grep)
- **Issue:** settings-store.ts contained FlexGateway references in gateway_name, gateway_url, CORS origins, and alert email
- **Fix:** Replaced all with Apiloom equivalents
- **Files modified:** web/lib/stores/settings-store.ts
- **Verification:** grep returns zero matches
- **Committed in:** 8f72246

**2. [Rule 2 - Missing Critical] Updated seed-demo-data.ts banner**
- **Found during:** Task 1 (comprehensive grep)
- **Issue:** Seed script console output still said "FlexGateway Demo Data Seeder"
- **Fix:** Changed to "Apiloom Demo Data Seeder"
- **Files modified:** web/scripts/seed-demo-data.ts
- **Verification:** grep returns zero matches
- **Committed in:** 8f72246

---

**Total deviations:** 2 auto-fixed (2 missing critical)
**Impact on plan:** Both fixes necessary for complete rebrand. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All UI branding is Apiloom -- ready for client demo
- v06-09-02 (if exists) can proceed with docs content updates

---
*Phase: v06-09-docs-rebrand*
*Completed: 2026-03-22*
