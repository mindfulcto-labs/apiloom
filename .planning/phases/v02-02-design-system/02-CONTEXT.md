# Phase 2: Design System & Portal Shell - Context

**Gathered:** 2026-03-22
**Status:** Ready for planning
**Source:** PRD-PLATFORM.md (revised)

<domain>
## Phase Boundary

Phase 2 scaffolds the Next.js 15 frontend application with the FlexGateway design system (shadcn/ui + Radix + Tailwind), portal shell with authentication (Zitadel), authorization (OpenFGA), command palette (Cmd+K), and role-based navigation. This is the foundation that Phase 3-5 portal views build on.

**What ships:** Next.js 15 app in `web/` directory, 15 production-ready components, dark-first theme with blue accent (#326CE5), portal shell with authenticated layout, Cmd+K search, role-based sidebar. Zitadel and OpenFGA integration stubs (actual deployment of these services is infrastructure — the code integrates via OIDC and REST APIs).

**What does NOT ship:** Actual portal pages with data (Phase 3), client portal views (Phase 5).
</domain>

<decisions>
## Implementation Decisions

### Next.js Setup
- Next.js 15 with App Router
- TypeScript strict mode
- Route groups: (internal), (client), (partner)
- Tailwind CSS 4
- Directory: web/ at project root (separate from Go code)

### Design System (DS-2.1, DS-2.2)
- shadcn/ui components (copy-paste, not npm)
- Radix primitives for accessibility
- Dark-first theme, blue accent color (#326CE5, CNCF/FluxCD style)
- Inter + JetBrains Mono fonts
- 4px spacing grid
- CSS custom properties for runtime theming
- 15 components: Sidebar, DataTable, Chart, CommandPalette, Badge, StatusIndicator, MetricCard, Button, Input, Select, Form, Dialog, Sheet, Toast, Card

### Portal Shell (DS-2.3)
- Authenticated layout with sidebar + header + main content
- Cmd+K command palette (cmdk library)
- Role-based sidebar navigation (different items per role)
- Notification center placeholder
- User profile / org switcher dropdown
- Responsive for 1280px+ (laptop-first)

### Auth Integration
- Zitadel OIDC for portal auth (SSO, social, email)
- Integration via NextAuth.js or Zitadel's Next.js SDK
- For v0.2.0 development: mock auth middleware (actual Zitadel deployment is infra)
- OpenFGA permission checks via REST API (stub with role-based middleware for now)

### State Management
- TanStack Query for server state (API data)
- Zustand for client UI state (sidebar, theme, command palette)

### Claude's Discretion
- Exact shadcn component customization
- TanStack Query configuration
- Next.js middleware structure
- How to structure shared types between Go API and TypeScript
</decisions>

<specifics>
## Color Palette
- Primary/accent: #326CE5 (CNCF blue)
- Dark background: #0A0A0B
- Dark surface: #141417
- Dark border: #27272A
- Text primary: #FAFAFA
- Text secondary: #A1A1AA
- Success: #22C55E
- Warning: #F59E0B
- Error: #EF4444

## Component Priority
Must-have for Phase 3 (internal portal):
1. Sidebar (navigation)
2. DataTable (route/consumer lists)
3. MetricCard (traffic stats)
4. Chart (line, bar for dashboards)
5. CommandPalette (Cmd+K search)
6. Badge/StatusIndicator (health, status)
7. Form + Input + Select (create/edit routes)
8. Dialog + Sheet (detail panels)
9. Toast (action feedback)
10. Card (overview panels)
</specifics>

<deferred>
## Deferred
- Actual Zitadel deployment and OIDC flow (infrastructure, not code)
- OpenFGA deployment and tuple management
- Graph visualization component (v0.4.0)
- API request builder component (v0.3.0)
</deferred>

---

*Phase: v02-02-design-system*
*Context gathered: 2026-03-22*
