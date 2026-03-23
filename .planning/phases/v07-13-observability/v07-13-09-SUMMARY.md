---
phase: v07-13-observability
plan: "09"
subsystem: observability/dashboards
tags: [dashboard-builder, widget-registry, custom-dashboards, jsonb, postgres]
dependency_graph:
  requires: [v07-13-04, v07-13-05, v07-13-06, v07-13-07, v07-13-08]
  provides: [custom-dashboard-builder, widget-registry, dashboard-crud-api]
  affects: [observability-nav]
tech_stack:
  added: []
  patterns: [widget-registry, dynamic-import, css-grid-dashboard, jsonb-widgets]
key_files:
  created:
    - internal/obs/dashboard.go
    - internal/controlplane/handler_obs_dashboards.go
    - internal/controlplane/handler_obs_dashboards_test.go
    - web/app/(internal)/observability/dashboards/widget-registry.tsx
    - web/app/(internal)/observability/dashboards/dashboard-builder.tsx
    - web/app/(internal)/observability/dashboards/page.tsx
    - web/app/(internal)/observability/dashboards/[id]/page.tsx
    - web/app/(internal)/observability/dashboards/widgets/metric-card-widget.tsx
    - web/app/(internal)/observability/dashboards/widgets/line-chart-widget.tsx
    - web/app/(internal)/observability/dashboards/widgets/bar-chart-widget.tsx
    - web/app/(internal)/observability/dashboards/widgets/heatmap-widget.tsx
    - web/app/(internal)/observability/dashboards/widgets/alert-list-widget.tsx
    - web/app/(internal)/observability/dashboards/widgets/ai-cost-widget.tsx
  modified:
    - web/lib/api/obs-hooks.ts
    - web/components/portal/sidebar-nav.ts
decisions:
  - "WIDGET_REGISTRY pattern: maps WidgetType string to {label, description, defaultConfig, Component} — single source of truth for widget metadata"
  - "Dynamic imports for all widget components keep initial bundle small; next/dynamic with loading skeleton fallback"
  - "useDeleteDashboard hook added separately from useSaveDashboard to keep mutation semantics clean"
  - "Widgets stored as JSONB ([]WidgetConfig) in obs_dashboards.layout column — no separate widgets table"
  - "SetDefault uses transaction: first unset all dashboards for org, then set target — prevents race conditions"
  - "Dashboard CRUD routes: /default registered before /{id} to avoid Go ServeMux routing ambiguity"
  - "Widget auto-positioning: nextPosition() finds max(row + h) across existing widgets, places new widget at col=0 next row"
metrics:
  duration: 45m
  completed: "2026-03-23"
  tasks: 2
  files: 14
---

# Phase v07-13 Plan 09: Custom Dashboard Builder Summary

Custom dashboard builder with 6-widget registry, 12-column CSS grid layout, and Postgres-backed persistence. Operators compose named dashboards from pre-built widget types, each pulling live data from the observability APIs built in earlier plans.

## What Was Built

### Backend: Dashboard CRUD API

`internal/obs/dashboard.go` defines domain types:
- `WidgetConfig` — id, type, title, metric, group_by, window, col/row/w/h
- `Dashboard` — UUID id, org_id, name, is_default, widgets []WidgetConfig
- `DashboardUpdate` — partial update type with pointer fields
- `DashboardStore` interface — List, Create, Get, GetDefault, Update, Delete
- `postgresDashboardStore` — stores widgets as JSONB in obs_dashboards.layout

`internal/controlplane/handler_obs_dashboards.go` registers 6 routes:
- `GET /api/v1/obs/dashboards` — list all dashboards for org
- `POST /api/v1/obs/dashboards` — create (validates name, widget types, col/row bounds)
- `GET /api/v1/obs/dashboards/default` — get default dashboard (404 if none)
- `GET /api/v1/obs/dashboards/{id}` — get single dashboard
- `PATCH /api/v1/obs/dashboards/{id}` — update name, is_default, widgets
- `DELETE /api/v1/obs/dashboards/{id}` — delete (204)

SetDefault transaction: `UPDATE obs_dashboards SET is_default=false WHERE org_id=$1`, then set target. Prevents multiple defaults.
Duplicate name returns 409 with RFC 7807 body via `isUniqueViolation` helper.

### Frontend: Widget Registry

`widget-registry.tsx` exports `WIDGET_REGISTRY: Record<WidgetType, WidgetMeta>` with 6 entries:

| Type | Widget | Hook | Default size |
|------|--------|------|--------------|
| metric_card | MetricCardWidget | useObsSummary | 3×1 |
| line_chart | LineChartWidget | useObsMetrics | 6×2 |
| bar_chart | BarChartWidget | useObsMetrics | 6×2 |
| heatmap | HeatmapWidget | useLatencyHeatmap | 6×2 |
| alert_list | AlertListWidget | useAlertRules | 4×2 |
| ai_cost | AICostWidget | useAIMetrics | 4×2 |

All widgets use `dynamic()` from next/dynamic with skeleton loading fallback.

### Frontend: Dashboard Builder

`dashboard-builder.tsx`:
- 12-column CSS grid with `auto-rows-[120px]`
- Each widget: `gridColumn: span w`, `gridRow: span h`
- Widget header bar (title + remove button, hover-reveal)
- "Add Widget" button opens picker dialog with 6 card options
- "Unsaved changes" label appears when local state differs from saved
- Save button calls `onSave({ id, name, widgets })`

### Frontend: Dashboard Pages

`dashboards/page.tsx` — list view:
- Dashboard cards with name, widget count, Default badge
- New Dashboard button (POST creates then navigates)
- Set Default, Delete with confirmation dialog

`dashboards/[id]/page.tsx` — detail/builder:
- Fetches dashboard from `useDashboards()` by id
- Renders DashboardBuilder with save callback to `useSaveDashboard`

### Navigation

Added "Dashboards" nav item to sidebar Observability section with PanelTop icon.
Added `useDeleteDashboard` hook to obs-hooks.ts (DELETE /obs/dashboards/:id).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing] useDeleteDashboard hook was missing**
- **Found during:** Task 2 (list page needed delete mutation)
- **Issue:** `useSaveDashboard` handles POST/PATCH only; delete required separate hook
- **Fix:** Added `useDeleteDashboard` to obs-hooks.ts using existing `obsDelete` helper
- **Files modified:** web/lib/api/obs-hooks.ts
- **Commit:** 0637a89

## Self-Check: PASSED

Files created:
- web/app/(internal)/observability/dashboards/widget-registry.tsx ✓
- web/app/(internal)/observability/dashboards/dashboard-builder.tsx ✓
- web/app/(internal)/observability/dashboards/page.tsx ✓
- web/app/(internal)/observability/dashboards/[id]/page.tsx ✓

Commits:
- 27dbaa4: feat(v07-13-09): dashboard CRUD backend with widget JSONB storage ✓
- 0637a89: feat(v07-13-09): custom dashboard builder UI ✓
