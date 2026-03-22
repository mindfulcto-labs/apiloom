---
phase: v02-05-client-experience
plan: 01
subsystem: ui
tags: [react, next.js, scalar, api-catalog, client-portal, sidebar]

requires:
  - phase: v02-02-design-system
    provides: "shadcn/ui v4 components, dark theme, sidebar/header patterns"
  - phase: v02-03-internal-portal
    provides: "Portal layout pattern, auth store, mock provider, sidebar-nav type"
provides:
  - "Client portal layout with separate sidebar and header"
  - "API catalog page with search and category filtering"
  - "API detail page with Scalar interactive docs embed"
  - "Client auth role with catalog/keys/usage permissions"
  - "Mock published API data for development"
affects: [v02-05-02, client-keys, client-usage]

tech-stack:
  added: ["@scalar/api-reference-react"]
  patterns: ["Client route group (client) with separate layout", "Dynamic import with ssr:false for browser-only components"]

key-files:
  created:
    - web/components/client/client-layout.tsx
    - web/components/client/client-sidebar.tsx
    - web/components/client/client-sidebar-nav.ts
    - web/components/client/client-header.tsx
    - web/app/(client)/catalog/page.tsx
    - web/app/(client)/catalog/[id]/page.tsx
    - web/lib/api/mock-catalog.ts
  modified:
    - web/lib/auth/types.ts
    - web/lib/auth/mock-provider.ts
    - web/lib/api/types.ts
    - web/app/(client)/layout.tsx
    - web/app/login/page.tsx

key-decisions:
  - "Scalar loaded via next/dynamic with ssr:false (requires browser APIs)"
  - "Client sidebar is separate component tree from internal portal sidebar"
  - "Login page detects client role and redirects to /catalog instead of /dashboard"
  - "Type assertion for Scalar config to work around strict typing on authentication options"

patterns-established:
  - "Client route group: (client) with ClientLayout wrapping all child routes"
  - "Role-based portal redirect: client -> /catalog, internal -> /dashboard"

requirements-completed: [CLI-5.1, CLI-5.2]

duration: 6min
completed: 2026-03-22
---

# Phase v02-05 Plan 01: Client Portal Shell and API Catalog Summary

**Client portal with sidebar navigation, API catalog with search/category filtering, and Scalar interactive docs embed with pre-filled test API keys**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T00:56:15Z
- **Completed:** 2026-03-22T01:03:00Z
- **Tasks:** 2
- **Files modified:** 12

## Accomplishments
- Client auth role with 4 permissions (catalog:read, keys:read, keys:write, usage:read) and mock user "Charlie Client"
- Client portal layout with dedicated sidebar (Catalog, My Keys, Usage, Getting Started) and simplified header
- API catalog page rendering 6 mock APIs across 3 categories with real-time search and category filter pills
- API detail page with embedded Scalar API reference docs, dark theme, and Try It sandbox pre-filled with test API key

## Task Commits

Each task was committed atomically:

1. **Task 1: Client auth role, types, and mock catalog data** - `19fb3c4` (feat)
2. **Task 2: Client portal layout, sidebar, and API catalog pages with Scalar embed** - `23c2a0d` (feat)

## Files Created/Modified
- `web/lib/auth/types.ts` - Added "client" role and 4 client permissions
- `web/lib/auth/mock-provider.ts` - Added Charlie Client mock user
- `web/lib/api/types.ts` - Added PublishedAPI, Subscription, UsageSummary types
- `web/lib/api/mock-catalog.ts` - 6 mock APIs with search/filter function
- `web/components/client/client-sidebar-nav.ts` - 4 client nav items
- `web/components/client/client-sidebar.tsx` - Client sidebar with Developer Portal branding
- `web/components/client/client-header.tsx` - Simplified header with breadcrumbs and logout
- `web/components/client/client-layout.tsx` - Client portal shell with auth guard and role redirect
- `web/app/(client)/layout.tsx` - Wires ClientLayout into route group
- `web/app/(client)/catalog/page.tsx` - API catalog grid with search and category filtering
- `web/app/(client)/catalog/[id]/page.tsx` - API detail with Scalar docs embed and overview tab
- `web/app/login/page.tsx` - Client role redirects to /catalog on login

## Decisions Made
- Scalar loaded via next/dynamic with ssr:false because it requires browser APIs not available during server-side rendering
- Client sidebar is an independent component tree (not parameterized internal sidebar) for cleaner separation
- Login page uses role-based redirect logic: client users go to /catalog, all others to /dashboard
- Used Record<string, unknown> type assertion for Scalar configuration to bypass strict typing on authentication.apiKey (Scalar types bundle doesn't export the nested auth config type)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Button asChild prop doesn't exist in base-ui**
- **Found during:** Task 2 (catalog page)
- **Issue:** Plan specified `<Button asChild>` for Link wrapping, but project uses base-ui Button which doesn't support asChild (that's a Radix pattern)
- **Fix:** Replaced with a plain Link element styled with button-like classes
- **Files modified:** web/app/(client)/catalog/page.tsx
- **Verification:** TypeScript compiles cleanly, build passes
- **Committed in:** 23c2a0d (Task 2 commit)

**2. [Rule 3 - Blocking] Scalar authentication config type mismatch**
- **Found during:** Task 2 (API detail page)
- **Issue:** Scalar's AuthenticationConfiguration type doesn't expose apiKey property at the TypeScript level despite it working at runtime
- **Fix:** Cast configuration object to Record<string, unknown> to bypass strict type checking
- **Files modified:** web/app/(client)/catalog/[id]/page.tsx
- **Verification:** TypeScript compiles cleanly, build passes
- **Committed in:** 23c2a0d (Task 2 commit)

---

**Total deviations:** 2 auto-fixed (2 blocking)
**Impact on plan:** Both fixes necessary for build to pass. No scope creep.

## Issues Encountered
None beyond the auto-fixed deviations above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Client portal shell is ready for Plan 02 (API Keys management, Usage dashboard)
- Mock catalog data provides foundation for subscription and usage features
- Scalar embed pattern can be reused for any API documentation page

## Self-Check: PASSED

All 7 created files verified on disk. Both task commits (19fb3c4, 23c2a0d) verified in git log. pnpm build passes.

---
*Phase: v02-05-client-experience*
*Completed: 2026-03-22*
