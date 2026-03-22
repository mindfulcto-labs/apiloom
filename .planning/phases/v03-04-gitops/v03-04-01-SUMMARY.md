---
phase: v03-04-gitops
plan: 01
subsystem: cli
tags: [cobra, declarative, drift-detection, terraform-style, gitops]

requires:
  - phase: v03-03-declarative
    provides: "Diff(), Apply(), ParseManifest(), DiffResult, APIClient interface"
provides:
  - "fgctl plan command (diff + confirm + apply workflow)"
  - "fgctl drift command (detect config divergence with exit codes)"
  - "DriftReport type with DetectDrift(), HasDrift(), Summary()"
affects: [v03-04-02, v03-04-03]

tech-stack:
  added: []
  patterns: ["Terraform-style plan-then-apply workflow", "Injectable confirmFn for testable interactive prompts", "Exit code convention: 0=clean 1=drift/changes"]

key-files:
  created:
    - cmd/fgctl/plan.go
    - cmd/fgctl/plan_test.go
    - cmd/fgctl/drift.go
    - cmd/fgctl/drift_test.go
    - internal/declarative/drift.go
    - internal/declarative/drift_test.go
  modified: []

key-decisions:
  - "DriftReport wraps DiffResult with timestamp rather than duplicating diff logic"
  - "Injectable planConfirmFn variable for testing interactive prompts without stdin"
  - "Drift categories mapped from DiffActions: create=missing, delete=extra, update=modified"

patterns-established:
  - "Plan-then-apply: preview diff, prompt confirmation, then apply"
  - "Drift as DiffResult wrapper: reuse Diff() engine, add categorized counts"

requirements-completed: [GIT-4.1, GIT-4.4]

duration: 3min
completed: 2026-03-22
---

# Phase v03-04 Plan 01: Plan & Drift Commands Summary

**Terraform-style fgctl plan (diff + confirm + apply) and fgctl drift (detect config divergence with JSON output and exit codes)**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-22T09:22:20Z
- **Completed:** 2026-03-22T09:25:39Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- DriftReport type with DetectDrift wrapping existing Diff engine, categorized as missing/extra/modified
- fgctl drift command with --json flag for CI pipelines and exit code 0/1 convention
- fgctl plan command with --dry-run, --auto-approve, --delete flags and interactive confirmation prompt
- Full TDD coverage with table-driven tests for all drift scenarios and command flag parsing

## Task Commits

Each task was committed atomically:

1. **Task 1: Drift detection library + fgctl drift command** - `e82243e` (feat)
2. **Task 2: fgctl plan command** - `15f641b` (feat)

## Files Created/Modified
- `internal/declarative/drift.go` - DriftReport type, DetectDrift(), HasDrift(), Summary()
- `internal/declarative/drift_test.go` - Table-driven tests for drift detection and summary formatting
- `cmd/fgctl/drift.go` - fgctl drift subcommand with --json flag
- `cmd/fgctl/drift_test.go` - Command flag and wiring tests
- `cmd/fgctl/plan.go` - fgctl plan subcommand with --auto-approve, --dry-run, --delete
- `cmd/fgctl/plan_test.go` - Command flag and wiring tests

## Decisions Made
- DriftReport wraps DiffResult with timestamp rather than duplicating diff logic -- keeps a single source of truth for comparison
- Injectable planConfirmFn variable for testing interactive prompts without stdin blocking
- Drift categories mapped directly from DiffActions: create=missing (in manifest not live), delete=extra (live not in manifest), update=modified

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Plan and drift commands ready, building blocks for environment promotion and CI/CD integration
- Both commands reuse the declarative package's Diff/Apply functions consistently
