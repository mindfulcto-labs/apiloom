---
phase: v02-02-design-system
plan: 03
subsystem: ui
tags: [next.js, zustand, cmdk, auth, sidebar, command-palette, portal-shell]

requires:
  - phase: v02-02-01
    provides: "shadcn/ui components, dark theme tokens, Tailwind config"
provides:
  - "Mock auth middleware with cookie-based sessions"
  - "Role-based sidebar navigation (owner/admin/developer/viewer)"
  - "Portal shell layout (sidebar + header + content)"
  - "Cmd+K command palette with navigation and actions"
  - "Zustand stores for auth, sidebar, and theme state"
  - "Login page with mock user selector"
affects: [v02-03-portal-pages, v02-04-api-integration]

tech-stack:
  added: [cmdk, dropdown-menu]
  patterns: [zustand-persist-stores, cookie-based-mock-auth, role-filtered-nav, portal-shell-composition]

key-files:
  created:
    - web/lib/auth/types.ts
    - web/lib/auth/mock-provider.ts
    - web/lib/auth/middleware.ts
    - web/lib/stores/auth-store.ts
    - web/lib/stores/sidebar-store.ts
    - web/lib/stores/theme-store.ts
    - web/middleware.ts
    - web/app/login/page.tsx
    - web/components/portal/sidebar-nav.ts
    - web/components/portal/sidebar.tsx
    - web/components/portal/header.tsx
    - web/components/portal/command-palette.tsx
    - web/components/portal/user-menu.tsx
    - web/components/portal/org-switcher.tsx
    - web/components/portal/portal-layout.tsx
  modified:
    - web/app/(internal)/layout.tsx
    - web/package.json

key-decisions:
  - "Cookie-based mock sessions (fg-session) for dev, replacing with Zitadel OIDC in production"
  - "4 roles: owner > admin > developer > viewer with explicit permission map"
  - "Command palette uses plain cmdk with custom dialog overlay (not Radix Dialog wrapper) for base-ui compatibility"
  - "Sidebar collapsed state persisted to localStorage via Zustand persist middleware"
  - "TanStack Query provider initialized in portal-layout for future API integration"

patterns-established:
  - "Portal shell pattern: Sidebar + Header + Content composed in portal-layout.tsx"
  - "Role-based filtering: nav items declare allowed roles, filtered at render time"
  - "Auth hydration: useEffect in portal-layout calls auth-store.hydrate() on mount"
  - "Theme sync: useEffect watches theme store and toggles html class"

requirements-completed: [DS-2.2, DS-2.3]

duration: 5min
completed: 2026-03-21
---

# Phase v02-02 Plan 03: Portal Shell Summary

**Mock auth with cookie sessions, role-based sidebar navigation, Cmd+K command palette, and portal layout wrapping all internal routes**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T23:40:54Z
- **Completed:** 2026-03-21T23:46:15Z
- **Tasks:** 2
- **Files modified:** 17

## Accomplishments
- Auth types with 4-role permission system and mock provider with 3 test users
- Next.js middleware protecting all routes, redirecting unauthenticated users to /login
- Collapsible sidebar with role-filtered navigation (9 nav items, filtered per role)
- Cmd+K command palette with navigation search and action shortcuts
- Header with search trigger, notification bell, org switcher, and user menu with theme toggle
- Portal layout composing sidebar + header + scrollable content, with TanStack Query provider

## Task Commits

Each task was committed atomically:

1. **Task 1: Auth types, mock provider, middleware, Zustand stores** - `46b9797` (feat)
2. **Task 2: Portal shell -- Sidebar, Header, CommandPalette, layout** - `f56fe5f` (feat)

## Files Created/Modified
- `web/lib/auth/types.ts` - Role, User, Session, Org, Permission types and ROLE_PERMISSIONS map
- `web/lib/auth/mock-provider.ts` - Mock login/logout/session via fg-session cookie
- `web/lib/auth/middleware.ts` - withAuth() for Next.js middleware session validation
- `web/middleware.ts` - Route protection redirecting to /login
- `web/app/login/page.tsx` - Dev login page with mock user dropdown
- `web/lib/stores/auth-store.ts` - Zustand auth store wrapping mock provider
- `web/lib/stores/sidebar-store.ts` - Persisted sidebar collapse state
- `web/lib/stores/theme-store.ts` - Persisted dark/light theme toggle
- `web/components/portal/sidebar-nav.ts` - Nav item config with role declarations
- `web/components/portal/sidebar.tsx` - Collapsible sidebar + mobile Sheet drawer
- `web/components/portal/header.tsx` - Header bar with search, notifications, org, user
- `web/components/portal/command-palette.tsx` - Cmd+K palette using cmdk library
- `web/components/portal/user-menu.tsx` - User dropdown with theme toggle and logout
- `web/components/portal/org-switcher.tsx` - Organization switcher dropdown
- `web/components/portal/portal-layout.tsx` - Main shell composing sidebar + header + content
- `web/app/(internal)/layout.tsx` - Updated to wrap with PortalLayout
- `web/components/ui/dropdown-menu.tsx` - Added shadcn dropdown-menu component

## Decisions Made
- Used cookie-based mock sessions (fg-session) that will be replaced with Zitadel OIDC. Clear comments mark all mock code.
- 4 roles (owner/admin/developer/viewer) with explicit ROLE_PERMISSIONS map for fine-grained control.
- Command palette uses cmdk with a custom overlay instead of wrapping in Radix Dialog, since the project uses base-ui (not Radix) for all primitives.
- Sidebar and theme state persisted to localStorage via Zustand persist middleware for cross-session continuity.
- TanStack Query client initialized in portal-layout with 30s stale time, ready for API integration.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed Select onValueChange type mismatch**
- **Found during:** Task 1 (Login page)
- **Issue:** base-ui Select's onValueChange can pass null, but useState<string> setter doesn't accept null
- **Fix:** Wrapped with `(v) => setSelectedEmail(v ?? "")` to coerce null to empty string
- **Files modified:** web/app/login/page.tsx
- **Verification:** Build passes
- **Committed in:** 46b9797

**2. [Rule 1 - Bug] Added Suspense boundary for useSearchParams**
- **Found during:** Task 1 (Login page)
- **Issue:** useSearchParams requires Suspense boundary for static page generation in Next.js 16
- **Fix:** Split LoginPage into LoginForm (inner) + LoginPage (wraps in Suspense)
- **Files modified:** web/app/login/page.tsx
- **Verification:** Build passes, static generation succeeds
- **Committed in:** 46b9797

---

**Total deviations:** 2 auto-fixed (2 bugs)
**Impact on plan:** Both fixes necessary for build to pass. No scope creep.

## Issues Encountered
None beyond the auto-fixed deviations above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Portal shell complete, ready for page implementations (dashboard, routes, consumers, etc.)
- Auth mock in place for development; Zitadel integration deferred to future phase
- All portal pages will render inside the sidebar + header chrome automatically

---
*Phase: v02-02-design-system*
*Completed: 2026-03-21*
