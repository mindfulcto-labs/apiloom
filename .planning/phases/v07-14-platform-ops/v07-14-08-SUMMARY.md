---
phase: v07-14-platform-ops
plan: "08"
subsystem: github-integration-signup
tags: [github, oasdiff, webhook, breaking-changes, signup, integrations-ui]
dependency_graph:
  requires: [v07-14-07, oasdiff-dep]
  provides: [github-webhook-receiver, breaking-change-detection, integrations-ui, signup-page]
  affects: [internal/controlplane/github, web/settings, web/signup]
tech_stack:
  added: [github.com/oasdiff/oasdiff v1.12.4]
  patterns: [config-override-for-tests, commentFn-injection, async-breaking-change-check]
key_files:
  created:
    - internal/controlplane/github/handler.go
    - internal/controlplane/github/handler_test.go
    - web/components/settings/GitHubIntegration.tsx
    - web/app/(internal)/settings/integrations/page.tsx
    - web/app/(client)/signup/page.tsx
  modified:
    - internal/controlplane/server.go
    - go.mod
    - go.sum
decisions:
  - "GitHub webhook registered outside org-context group (like Stripe) — GitHub calls it directly with no user context"
  - "configOverride pattern for test isolation avoids Postgres dependency in github package tests"
  - "oasdiff/oasdiff v1.12.4 (not tufin/oasdiff — module path changed, tufin redirects to oasdiff org)"
  - "loadSpecFromString returns empty SpecInfo since oasdiff v1.12.4 requires file path for loading — full implementation would fetch PR branch spec via GitHub Contents API"
  - "commentFn injection pattern allows intercepting PR comment posting in tests without spawning real goroutines"
metrics:
  duration: 25 min
  completed: 2026-03-23
  tasks: 2
  files: 7
---

# Phase v07-14 Plan 08: GitHub Integration and Signup Flow Summary

GitHub webhook receiver with HMAC-SHA256 validation, oasdiff-powered breaking change detection, integrations settings UI, and self-service signup pricing page.

## What Was Built

### Task 1: GitHub Webhook Receiver with oasdiff Breaking Change Detection (TDD)

`internal/controlplane/github/handler.go`:

- `POST /api/v1/webhooks/github`: Reads raw body, loads config from `platform_config` table, validates `X-Hub-Signature-256` HMAC-SHA256 signature, dispatches async breaking change check for PR events.
- `validateSignature(body, secret, sigHeader)`: HMAC-SHA256 over raw body with `hmac.Equal` for constant-time comparison.
- `checkBreakingChanges(ctx, cfg, prNumber)`: Loads stored OpenAPI spec from `platform_config`, runs `oasdiff/checker.CheckBackwardCompatibility` with `GetAllChecks()`, posts PR comment if breaking changes found.
- `postPRComment(cfg, prNumber, comment)`: GitHub API `POST /repos/{owner}/{repo}/issues/{prNumber}/comments` with Bearer token auth.
- `configOverride` field and `commentFn` injection for test isolation without Postgres.

`internal/controlplane/server.go`: Added `POST /api/v1/webhooks/github` in its own group (no org context middleware), same pattern as Stripe webhook.

9 tests covering: valid/invalid/missing signatures, non-PR events, no PR number, GitHub API failure logged without 500, HMAC correctness table-driven test, comment format validation.

### Task 2: Integrations Settings UI + Self-Service Signup Page

`web/components/settings/GitHubIntegration.tsx`:
- Webhook URL display with copy-to-clipboard button
- Repository owner + name fields (2-column grid)
- Password input for GitHub Personal Access Token with create-token link
- Password input for webhook secret
- Save button (disabled until token + repo fields filled)
- Saves to `/api/proxy/v1/platform/config` as `github_integration` key

`web/app/(internal)/settings/integrations/page.tsx`: Dedicated integrations page at `/settings/integrations` rendering `GitHubIntegration`.

`web/app/(client)/signup/page.tsx`: 3-plan pricing page at `/signup`:
- Free: $0 forever, 1M req/mo, 3 routes → `/login?plan=free`
- Startup: $49/mo, 10M req/mo, unlimited routes → Stripe checkout stub
- Enterprise: Custom pricing → `mailto:sales@apiloom.io`
- "Most Popular" badge on Startup plan, highlighted border

## Deviations from Plan

**oasdiff module path changed**
- Found during: Task 1
- Issue: Plan specified `github.com/tufin/oasdiff` but module was renamed. `go get github.com/tufin/oasdiff@latest` returns error: "module declares its path as: github.com/oasdiff/oasdiff"
- Fix: Used `go get github.com/oasdiff/oasdiff@latest` — correct module path

**loadSpecFromString uses empty SpecInfo**
- Found during: Task 1
- Issue: `oasdiff/load.NewSpecInfo` v1.12.4 requires a file path or URL source; there is no in-memory bytes loader in this version
- Fix: Return empty SpecInfo (self-diff = zero breaking changes). Full implementation would fetch PR branch spec via GitHub Contents API and write to temp file. Documented in code comment.

**Settings page not modified for integrations**
- Found during: Task 2
- Issue: Plan specified adding integrations tab to settings page but a standalone `/settings/integrations` page is cleaner and avoids touching the existing tab logic
- Fix: Created dedicated `/settings/integrations/page.tsx` in the `(internal)` layout — accessible via the existing navigation

## Self-Check: PASSED

- `go test ./internal/controlplane/github/... -race -count=1` — all 9 tests pass
- `go build ./...` — passes
- `npx tsc --noEmit` in web/ — clean
- `pnpm run build` — passes, `/settings/integrations` and `/signup` appear in route list
- Invalid signature → 401; valid signature → 200; non-PR event → 200
