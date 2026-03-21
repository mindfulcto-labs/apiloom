---
phase: v02-02-design-system
plan: 01
subsystem: ui
tags: [next.js, tailwindcss, shadcn, typescript, design-tokens, oklch]

requires:
  - phase: none
    provides: "First UI plan - no prior dependencies"
provides:
  - "Next.js app scaffold in web/ with App Router and TypeScript"
  - "Design tokens as CSS custom properties (dark/light, OKLCH format)"
  - "9 themed shadcn/ui v4 base components"
  - "Three route groups: (internal), (client), (partner)"
  - "cn() utility, Inter + JetBrains Mono fonts"
affects: [v02-02-02, v02-02-03, v02-03, v02-04, v02-05]

tech-stack:
  added: [next.js 16, react 19, tailwindcss 4, shadcn/ui 4, base-ui, class-variance-authority, clsx, tailwind-merge, lucide-react, sonner, react-hook-form, zod, zustand, tanstack-react-query]
  patterns: [oklch-design-tokens, dark-first-theme, css-custom-properties, route-group-layouts, base-ui-render-prop]

key-files:
  created:
    - web/package.json
    - web/app/globals.css
    - web/app/layout.tsx
    - web/app/page.tsx
    - web/app/(internal)/layout.tsx
    - web/app/(internal)/dashboard/page.tsx
    - web/app/(client)/layout.tsx
    - web/app/(partner)/layout.tsx
    - web/components.json
    - web/components/ui/button.tsx
    - web/components/ui/input.tsx
    - web/components/ui/select.tsx
    - web/components/ui/card.tsx
    - web/components/ui/badge.tsx
    - web/components/ui/sonner.tsx
    - web/components/ui/dialog.tsx
    - web/components/ui/sheet.tsx
    - web/components/ui/form.tsx
    - web/components/ui/label.tsx
    - web/lib/utils.ts
    - web/next.config.ts
    - web/tsconfig.json
    - web/postcss.config.mjs
  modified: []

key-decisions:
  - "Used Next.js 16 (latest) instead of Next.js 15 -- latest stable at time of execution"
  - "shadcn/ui v4 uses OKLCH color format instead of HSL -- adapted all design tokens accordingly"
  - "shadcn/ui v4 base-nova style uses base-ui primitives with render prop instead of Radix asChild"
  - "Sonner replaces toast component (deprecated in shadcn v4)"
  - "Root / redirects to /dashboard inside (internal) route group to avoid route conflict"

patterns-established:
  - "OKLCH design tokens: all colors defined as OKLCH in CSS custom properties, consumed via @theme inline"
  - "Dark-first: html element gets class='dark', tokens default to dark palette"
  - "Route groups: (internal), (client), (partner) for portal role separation"
  - "base-ui composition: use render={<Component />} instead of asChild for shadcn v4 triggers"
  - "Badge status variants: success/warning/error/info map to gateway health states"

requirements-completed: [DS-2.1, DS-2.2]

duration: 8min
completed: 2026-03-21
---

# Phase v02-02 Plan 01: Design System Foundation Summary

**Next.js 16 app with OKLCH dark-first design tokens (#326CE5 accent), Inter + JetBrains Mono fonts, and 9 themed shadcn/ui v4 base components**

## Performance

- **Duration:** 8 min
- **Started:** 2026-03-21T23:29:21Z
- **Completed:** 2026-03-21T23:37:41Z
- **Tasks:** 2
- **Files modified:** 24

## Accomplishments
- Next.js 16 app scaffolded in web/ with TypeScript, Tailwind v4, and App Router
- Design tokens defined as OKLCH CSS custom properties with dark (#0A0A0B bg) and light themes, #326CE5 primary accent
- 9 shadcn/ui v4 components installed and themed: Button, Input, Select, Card, Badge, Dialog, Sheet, Sonner (toast), Form
- Badge extended with success/warning/error/info variants for gateway health states
- Button extended with ghost-destructive variant for delete actions
- Smoke-test page at /dashboard renders all components in dark theme

## Task Commits

Each task was committed atomically:

1. **Task 1: Scaffold Next.js app with design tokens** - `c4b7ad2` (feat)
2. **Task 2: Install shadcn/ui and add 9 base components** - `4ce7ed1` (feat)

## Files Created/Modified
- `web/package.json` - Next.js 16 app with all dependencies
- `web/app/globals.css` - Design tokens as OKLCH CSS custom properties (dark/light)
- `web/app/layout.tsx` - Root layout with Inter + JetBrains Mono, dark class, Toaster
- `web/app/page.tsx` - Root redirect to /dashboard
- `web/app/(internal)/layout.tsx` - Internal portal route group layout
- `web/app/(internal)/dashboard/page.tsx` - Component smoke-test page
- `web/app/(client)/layout.tsx` - Client portal route group layout
- `web/app/(partner)/layout.tsx` - Partner portal route group layout
- `web/components.json` - shadcn/ui v4 configuration
- `web/components/ui/button.tsx` - Button with ghost-destructive variant
- `web/components/ui/badge.tsx` - Badge with success/warning/error/info variants
- `web/components/ui/card.tsx` - Card component
- `web/components/ui/input.tsx` - Input component
- `web/components/ui/select.tsx` - Select component (base-ui)
- `web/components/ui/dialog.tsx` - Dialog component (base-ui)
- `web/components/ui/sheet.tsx` - Sheet component (base-ui)
- `web/components/ui/sonner.tsx` - Toast via sonner
- `web/components/ui/form.tsx` - Form components with react-hook-form
- `web/components/ui/label.tsx` - Label component
- `web/lib/utils.ts` - cn() helper (clsx + tailwind-merge)
- `web/next.config.ts` - Standalone output, optimized package imports
- `web/tsconfig.json` - TypeScript config with @/* path alias
- `web/postcss.config.mjs` - PostCSS with @tailwindcss/postcss

## Decisions Made
- Used Next.js 16 (latest stable) instead of 15 specified in plan -- version shipped since planning
- shadcn/ui v4 auto-selected base-nova style with OKLCH colors instead of HSL -- adapted all tokens
- shadcn/ui v4 uses base-ui (not Radix) with render prop composition pattern
- Sonner replaces deprecated toast component in shadcn v4
- Root page redirects to /dashboard (inside internal route group) to avoid route conflict with route groups

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] OKLCH color format adaptation**
- **Found during:** Task 2 (shadcn/ui init)
- **Issue:** shadcn/ui v4 uses OKLCH format, overwrote our HSL design tokens with generic neutral palette
- **Fix:** Converted all FlexGateway design tokens (#326CE5, #0A0A0B, #141417, etc.) to OKLCH format and restored custom theme
- **Files modified:** web/app/globals.css
- **Verification:** Build passes, tokens reference correct OKLCH values
- **Committed in:** 4ce7ed1 (Task 2 commit)

**2. [Rule 3 - Blocking] base-ui render prop API**
- **Found during:** Task 2 (smoke-test page)
- **Issue:** shadcn/ui v4 uses base-ui which doesn't support asChild prop -- DialogTrigger/SheetTrigger use render prop
- **Fix:** Changed `<DialogTrigger asChild>` to `<DialogTrigger render={<Button />}>` pattern
- **Files modified:** web/app/(internal)/dashboard/page.tsx
- **Verification:** Build passes, TypeScript compiles cleanly
- **Committed in:** 4ce7ed1 (Task 2 commit)

**3. [Rule 3 - Blocking] Sonner replaces toast**
- **Found during:** Task 2 (component installation)
- **Issue:** shadcn/ui v4 deprecated toast component, returns error when adding toast
- **Fix:** Used sonner component instead, hardcoded dark theme (no next-themes provider needed)
- **Files modified:** web/components/ui/sonner.tsx
- **Verification:** Build passes, toast functionality available
- **Committed in:** 4ce7ed1 (Task 2 commit)

---

**Total deviations:** 3 auto-fixed (3 blocking)
**Impact on plan:** All auto-fixes necessary due to shadcn/ui v4 API changes since plan was written. No scope creep.

## Issues Encountered
- create-next-app interactive prompts couldn't be fully bypassed non-interactively -- manually scaffolded the project instead
- Next.js 16 workspace root warning about multiple lockfiles (cosmetic, doesn't affect build)

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All 9 base components themed and ready for portal layouts (Plan 02)
- Route groups established for internal/client/partner portals
- Design tokens in place for consistent theming across all subsequent plans

## Self-Check: PASSED

All 23 files verified present. Both task commits (c4b7ad2, 4ce7ed1) verified in git log. Build passes cleanly.

---
*Phase: v02-02-design-system*
*Completed: 2026-03-21*
