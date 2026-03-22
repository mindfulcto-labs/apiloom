# Deferred Items — v07-01-ontology-core

## Pre-existing Test Failures (out of scope)

### TestBuildImpactAnalysisCypher and TestBuildDependencyGraphCypher

**Status:** Failing before v07-01-03 changes. Confirmed by stash test before Task 1 commit.

**Location:** `internal/ontology/age_store_test.go`

**Issue:** The tests assert specific Cypher query patterns (e.g., `relationships(p) as edges`, `length(p) as depth`, `ORDER BY length(p)`) that don't match the actual generated queries. The commit `36d7caf` attempted to fix but the test expectations still don't match the implemented query format.

**Impact:** `go test -short ./internal/ontology/...` fails. Does NOT affect integration tests (separate build tag), build, or runtime behavior.

**Fix needed:** Update test expectations in `TestBuildImpactAnalysisCypher` and `TestBuildDependencyGraphCypher` to match actual Cypher query output from `buildImpactAnalysisCypher` and `buildDependencyGraphCypher`.

**Not fixed in v07-01-03 because:** Fixing requires modifying `age_store_test.go` which is not in this plan's scope. The failures are pre-existing and were not introduced by v07-01-03 changes.
