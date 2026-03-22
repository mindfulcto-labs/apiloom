---
phase: v07-02-traffic-population
plan: "04"
subsystem: ontology
tags: [sha256, fingerprint, schema-drift, gateway-block, json, ontology]

requires:
  - phase: v07-02-01
    provides: schema_fingerprints table (uq_fingerprint_endpoint constraint)

provides:
  - FingerprintBody() — pure SHA-256 structural fingerprint function in internal/ontology/fingerprint.go
  - DriftAlert struct — emitted when endpoint JSON structure changes
  - SchemaFingerprintStore.UpsertAndDetect() — persists fingerprints, detects drift
  - SchemaFingerprintBlock — gateway.Block wrapping fingerprinting logic with body restoration

affects:
  - v07-02-06 (wire-up — registers SchemaFingerprintBlock in the block chain)

tech-stack:
  added: []
  patterns:
    - "FingerprintDetector interface in schemafp package for test injection without real DB"
    - "io.LimitReader + io.MultiReader for safe body tee-read (1MB cap, full restoration)"
    - "Fail-open: any fingerprint error logs warn and continues — never rejects the request"
    - "TDD: RED (compile failure) -> GREEN (implementation) -> all tests -race verified"

key-files:
  created:
    - internal/ontology/fingerprint.go
    - internal/ontology/fingerprint_test.go
    - internal/block/schemafp/schemafp.go
    - internal/block/schemafp/schemafp_test.go

key-decisions:
  - "nil slice normalized to []string{} in FingerprintBody for empty JSON objects — ensures consistent comparison semantics"
  - "proxy.Request.Headers is map[string][]string not http.Header — direct map access required, not .Get() method"
  - "FingerprintDetector interface defined in schemafp package (consumer package) per Go convention — not in ontology"

patterns-established:
  - "Key path extraction: object keys use dot notation (a.b.c), arrays use brackets (items[].field)"
  - "Sort key paths before SHA-256 hashing — ensures same structure with different key insertion order produces same fingerprint"
  - "Fingerprint = SHA-256 of newline-joined sorted key paths; values are never included"

requirements-completed:
  - ONT-05

duration: 18min
completed: 2026-03-22
---

# Phase v07-02 Plan 04: SchemaFingerprintBlock Summary

**SHA-256 structural fingerprinting for JSON endpoints with per-org drift detection — gateway Block that tee-reads and fully restores request body on every JSON request**

## Performance

- **Duration:** 18 min
- **Started:** 2026-03-22T22:22:52Z
- **Completed:** 2026-03-22T22:40:50Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments

- FingerprintBody() computes SHA-256 of sorted JSON key paths — same structure + different values = same fingerprint, different structure = different fingerprint
- SchemaFingerprintStore.UpsertAndDetect() handles first observation (insert), no-change (increment count), and drift (update fingerprint + return DriftAlert)
- SchemaFingerprintBlock tee-reads up to 1MB of body, restores full body for next proxy, skips non-JSON silently, and never fails the request on any fingerprint error

## Task Commits

Each task was committed atomically:

1. **Task 1: FingerprintBody + DriftAlert + SchemaFingerprintStore** - `9caad92` (feat)
2. **Task 2: SchemaFingerprintBlock gateway Block** - `c68d48a` (feat)

## Files Created/Modified

- `internal/ontology/fingerprint.go` — FingerprintBody(), extractKeyPaths(), DriftAlert struct, SchemaFingerprintStore with UpsertAndDetect()
- `internal/ontology/fingerprint_test.go` — 12 test cases covering same-structure, different-structure, nested objects, arrays, empty objects, invalid JSON
- `internal/block/schemafp/schemafp.go` — SchemaFingerprintBlock with FingerprintDetector interface, Name(), Middleware(), processRequest()
- `internal/block/schemafp/schemafp_test.go` — 6 middleware cases + large body restoration test (1MB+100 bytes)

## Decisions Made

- Normalized nil slice to `[]string{}` in FingerprintBody for empty JSON objects (`{}`). The plan specifies `("", []string{}, nil)` for empty objects — the nil-vs-empty distinction matters for downstream callers comparing against expected values.
- `proxy.Request.Headers` is `map[string][]string`, not `http.Header` — discovered during Task 2 implementation. The plan's pseudocode used `.Get()` which does not compile. Fixed to use direct map access.
- FingerprintDetector interface defined in the `schemafp` consumer package, not in `ontology` — follows Go's "interfaces defined in consumer package" rule from go-standards.md.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] proxy.Request.Headers type mismatch**
- **Found during:** Task 2 (SchemaFingerprintBlock implementation)
- **Issue:** Plan pseudocode called `req.Headers.Get("Content-Type")` but `proxy.Request.Headers` is `map[string][]string` which has no `.Get()` method
- **Fix:** Changed to direct map access `req.Headers["Content-Type"]` in both implementation and test files
- **Files modified:** internal/block/schemafp/schemafp.go, internal/block/schemafp/schemafp_test.go
- **Verification:** `go test -race -count=1 ./internal/block/schemafp/...` passes
- **Committed in:** c68d48a (Task 2 commit)

**2. [Rule 1 - Bug] nil vs empty slice for empty JSON object**
- **Found during:** Task 1 (FingerprintBody implementation)
- **Issue:** `extractKeyPaths` on `{}` returns nil; test expected `[]string{}`
- **Fix:** Added `if paths == nil { paths = []string{} }` guard after extractKeyPaths call
- **Files modified:** internal/ontology/fingerprint.go
- **Verification:** TestFingerprintBody/empty_JSON_object passes
- **Committed in:** 9caad92 (Task 1 commit)

---

**Total deviations:** 2 auto-fixed (both Rule 1 - Bug)
**Impact on plan:** Both fixes were compile/test failures from plan pseudocode inaccuracies. No scope creep.

## Issues Encountered

None beyond the two auto-fixed type issues noted above.

## Next Phase Readiness

- SchemaFingerprintBlock ready to be wired into the gateway block chain in Plan 06
- SchemaFingerprintStore needs a real `*pgxpool.Pool` at wire-up time
- FingerprintDetector interface allows Plan 06 to inject SchemaFingerprintStore without changing block code

## Self-Check: PASSED

- internal/ontology/fingerprint.go: FOUND
- internal/block/schemafp/schemafp.go: FOUND
- Commit 9caad92 (Task 1): FOUND
- Commit c68d48a (Task 2): FOUND

---
*Phase: v07-02-traffic-population*
*Completed: 2026-03-22*
