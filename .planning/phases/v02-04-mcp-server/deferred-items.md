# Deferred Items - Phase 4: MCP Server

## Pre-existing Race Condition in cmd/fgctl Tests

**Found during:** v02-04-04 Task 2 verification
**Issue:** Multiple `TestCobraCommandTree_*` tests in apply_test.go, import_test.go, export_test.go call `rootCmd.Commands()` concurrently. Cobra's `Commands()` sorts in-place, causing a data race with `-race` flag.
**Scope:** Pre-existing, not caused by MCP changes
**Fix:** Tests need to not run in parallel, or use a local copy of the command tree
**Files affected:** cmd/fgctl/apply_test.go, cmd/fgctl/import_test.go, cmd/fgctl/export_test.go
