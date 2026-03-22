---
phase: v06-05
plan: "01"
subsystem: settings-ui
tags: [settings, json-editor, form-view, zustand, tabs]
dependency_graph:
  requires: [sidebar-nav, auth-store, ui-components]
  provides: [settings-page, settings-store, json-editor]
  affects: [portal-navigation]
tech_stack:
  added: []
  patterns: [zustand-store, dual-view-toggle, tab-navigation, role-gating]
key_files:
  created:
    - web/app/(internal)/settings/page.tsx
    - web/app/(internal)/settings/general-tab.tsx
    - web/app/(internal)/settings/security-tab.tsx
    - web/app/(internal)/settings/notifications-tab.tsx
    - web/app/(internal)/settings/api-tab.tsx
    - web/app/(internal)/settings/json-editor.tsx
    - web/lib/stores/settings-store.ts
  modified: []
decisions:
  - Zustand store for settings state (consistent with auth-store and org-store patterns)
  - Per-section JSON editing rather than full-settings JSON blob
  - Mock data with realistic gateway configuration values
  - Form/JSON toggle in page header (global to all tabs)
metrics:
  duration: 280s
  completed: "2026-03-22T16:59:37Z"
---

# Phase v06-05 Plan 01: Settings Page with JSON/Form Toggle Summary

Settings page with 4 tabbed sections and a Form/JSON dual-view toggle using Zustand for state, fixing the /settings 404 before the client demo.

## What Was Built

### Settings Page (page.tsx)
Main settings page with tabs (General, Security, Notifications, API) and a Form/JSON view mode toggle in the header. Includes save/reset buttons, unsaved changes badge, and role-based write permission gating via `settings:write`.

### Tab Components
- **General**: Gateway name, URL, environment, log level, timeout, body size, compression, maintenance mode
- **Security**: CORS with origin management, rate limiting, TLS version, HSTS, IP allowlist with add/remove
- **Notifications**: Email alerts, webhook URL, error rate/latency/downtime conditions, daily digest
- **API**: Version selector, pagination limits, GraphQL playground, request logging with retention, metrics endpoint

### JSON Editor (json-editor.tsx)
Textarea-based JSON editor with real-time validation, error display, line count, and copy-to-clipboard. Syncs bidirectionally with form state.

### Settings Store (settings-store.ts)
Zustand store with typed `GatewaySettings` interface, section-level updates, full replacement (for JSON editing), reset to defaults, and dirty tracking.

## Commits

| Task | Description | Commit | Files |
|------|-------------|--------|-------|
| 1 | Settings page + store + all tabs + JSON editor | 32e40a9 | 7 created |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed base-ui Select null value types**
- **Found during:** Build verification
- **Issue:** base-ui `Select.onValueChange` passes `string | null`, but settings handlers expected `string`
- **Fix:** Added null guards (`v && onChange(...)`) to all Select onValueChange handlers
- **Files modified:** general-tab.tsx, security-tab.tsx, api-tab.tsx
- **Commit:** 32e40a9

## Verification

- `npx next build` passes with zero TypeScript errors
- `/settings` route appears in build output
- Sidebar already has Settings nav item pointing to `/settings` (confirmed in sidebar-nav.ts)
