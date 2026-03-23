---
phase: v07-08
plan: "04"
subsystem: portal-ui
tags: [next.js, react, governance, approvals, a2a, behavioral-profiling, shadcn]
dependency_graph:
  requires: [v07-08-03]
  provides: [approval-queue-ui, a2a-policies-ui, behavioral-profiles-ui]
  affects: [web/app/(internal)/agents, web/components/governance, web/lib/types]
tech_stack:
  added: []
  patterns: [tabs-filtering, auto-refresh, inline-confirm, horizontal-bar-chart, agent-selector]
key_files:
  created:
    - web/lib/types/governance.ts
    - web/components/governance/ApprovalCard.tsx
    - web/components/governance/BehaviorChart.tsx
    - web/components/governance/PolicyForm.tsx
    - web/app/(internal)/agents/approvals/page.tsx
    - web/app/(internal)/agents/approvals/[id]/page.tsx
    - web/app/(internal)/agents/a2a-policies/page.tsx
    - web/app/(internal)/agents/behavioral-profiles/page.tsx
  modified:
    - web/components/portal/sidebar-nav.ts
decisions:
  - Used native textarea instead of shadcn Textarea (not available in Base UI variant)
  - Used direct Link elements for navigation instead of Button asChild (Base UI Button lacks asChild)
  - Behavioral profiles page falls back to ontology node properties (backend endpoint not yet implemented)
  - riskColors uses explicit Tailwind class map to avoid dynamic class purging
metrics:
  duration_minutes: 45
  tasks_completed: 2
  files_created: 9
  files_modified: 1
  completed_date: "2026-03-23"
---

# Phase v07-08 Plan 04: Agent Governance Portal UI Summary

Portal UI pages for all three agent governance subsystems: approval queue workflow, A2A trust policy management, and behavioral profile visualization.

## What Was Built

### TypeScript Types (`web/lib/types/governance.ts`)
- `PendingApproval` — full approval record with risk_level, action_type, status, expiry
- `AgentPairPolicy` — A2A trust policy with trust_level and capabilities array
- `AgentBehaviorProfile` — computed profile with top_tools, top_peer_agents, stats
- `riskColors` / `riskBgColors` — explicit Tailwind class maps for risk level coloring
- `RiskLevel` type union

### ApprovalCard Component (`web/components/governance/ApprovalCard.tsx`)
- Risk badge with color-coded border background
- Expiry countdown ("expires in Xh Ym" or "expired")
- Two-stage inline confirm: click Approve/Reject → show textarea → Confirm/Cancel
- Rejection reason required, approval reason optional
- Calls POST `/api/v1/approvals/{id}/approve` or `/api/v1/approvals/{id}/reject`
- Disabled state while loading

### Approval Queue Page (`web/app/(internal)/agents/approvals/page.tsx`)
- Four tabs: Pending / Approved / Rejected / Expired
- Auto-refresh every 30 seconds on the Pending tab
- Responsive grid layout (1 → 2 columns on lg)
- Empty state with Shield icon per tab
- Navigates to detail page on card click

### Approval Detail Page (`web/app/(internal)/agents/approvals/[id]/page.tsx`)
- Full metadata grid (ID, agent ID, org ID, status, decided_by, decided_at)
- Back navigation to queue
- Risk badge in page header
- Redirects to queue after decision

### A2A Policies Page (`web/app/(internal)/agents/a2a-policies/page.tsx`)
- Policy table with caller ID, target ID, trust level, capabilities, created date
- Delete policy with DELETE request and optimistic removal
- PolicyForm side panel for creating new policies
- Default-deny notice in empty state

### PolicyForm Component (`web/components/governance/PolicyForm.tsx`)
- Caller and target agent ID inputs
- Trust level selector (untrusted / basic / elevated / admin)
- Capabilities multi-select (tool_call, data_read, data_write, admin_action)
- Posts to POST `/api/v1/a2a-policies`

### Behavioral Profiles Page (`web/app/(internal)/agents/behavioral-profiles/page.tsx`)
- Agent selector dropdown (loads from `/api/v1/agents`)
- Animated skeleton loading states
- BehaviorChart with top tools bar chart and 4 stat cards
- Top peer agents section (most-called agents with call counts)
- Empty state with informational note about 5-minute compute interval

### BehaviorChart Component (`web/components/governance/BehaviorChart.tsx`)
- Horizontal proportional bar chart for top tools
- Stat cards: call frequency per hour, avg cost/call, error rate, avg call depth
- Relative time display ("5 min ago", "2h ago")

### Sidebar Navigation (`web/components/portal/sidebar-nav.ts`)
- Added "Agents" section with three entries
- Approval Queue (CheckSquare icon, owner/admin)
- A2A Policies (Link2 icon, owner/admin)
- Behavioral Profiles (BarChart3 icon, owner/admin)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Button asChild not supported in Base UI**
- **Found during:** Task 1
- **Issue:** The plan used `<Button asChild><Link>` pattern (Radix/shadcn pattern). Project uses Base UI Button which does not support asChild prop.
- **Fix:** Replaced all Button-wrapping-Link patterns with direct styled `<Link>` elements
- **Files modified:** web/app/(internal)/agents/approvals/[id]/page.tsx
- **Commit:** 0301c75

**2. [Rule 1 - Bug] Textarea component not in Base UI**
- **Found during:** Task 1
- **Issue:** `@/components/ui/textarea` does not exist (Base UI variant not created)
- **Fix:** Used native HTML `<textarea>` with matching Tailwind classes
- **Files modified:** web/components/governance/ApprovalCard.tsx
- **Commit:** 0301c75

**3. [Rule 1 - Bug] Select onValueChange type mismatch**
- **Found during:** Task 2
- **Issue:** Base UI Select `onValueChange` passes `string | null`, but state setter expected `string`
- **Fix:** Added null coalescing: `(v: string | null) => setSelectedAgentID(v ?? "")`
- **Files modified:** web/app/(internal)/agents/behavioral-profiles/page.tsx
- **Commit:** 0301c75

## Self-Check: PASSED

Files created:
- web/lib/types/governance.ts — FOUND
- web/components/governance/ApprovalCard.tsx — FOUND
- web/components/governance/BehaviorChart.tsx — FOUND
- web/components/governance/PolicyForm.tsx — FOUND
- web/app/(internal)/agents/approvals/page.tsx — FOUND
- web/app/(internal)/agents/approvals/[id]/page.tsx — FOUND
- web/app/(internal)/agents/a2a-policies/page.tsx — FOUND
- web/app/(internal)/agents/behavioral-profiles/page.tsx — FOUND

Commits:
- 0301c75 — FOUND (feat(v07-08-04): agent governance portal UI pages)
