# Phase 6: Documentation & Polish - Context

**Gathered:** 2026-03-22
**Source:** PRD-PLATFORM.md

<domain>
## Phase Boundary

Phase 6 is the final polish: Fumadocs documentation site, onboarding flows (first-run wizard, empty states), error design, and essential integration of the portal pages with the Go backend API endpoints.

**What ships:** Documentation pages in Fumadocs (inside Next.js app), onboarding flows, error handling patterns, final polish on all portal pages.

**What does NOT ship:** Playwright E2E tests (deferred — can be added incrementally), full documentation site deployment.
</domain>

<decisions>
## Implementation Decisions

### Documentation (DOC-6.1)
- Fumadocs runs inside the existing Next.js app (no separate build)
- Sections: Getting Started, Architecture, API Reference, MCP Server Guide, Configuration, Deployment
- Content as MDX files in web/content/docs/
- Search across all docs

### Onboarding (DOC-6.2)
- First-run detection (no routes configured → show setup wizard)
- Empty states on every list page (routes, consumers, plugins, logs)
- Contextual tooltips for complex features
- Getting started checklist (import APIs, create consumer, generate key, view traffic)

### Error Design (DOC-6.3)
- Error boundary component for React errors
- API error display: what happened, why, what to do
- Toast notifications for action feedback (success, error)
- Loading skeletons on all data pages

### Final Integration
- Wire portal API calls to actual control plane endpoints
- Environment variable configuration (NEXT_PUBLIC_API_URL)
- Docker compose integration (portal + gateway + controlplane + postgres)
</decisions>

---
*Phase: v02-06-docs-polish*
