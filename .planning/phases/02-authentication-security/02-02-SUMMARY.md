---
phase: 02-authentication-security
plan: 02
subsystem: auth
tags: [jwt, jwks, rs256, es256, hs256, lestrrat-go-jwx, bearer-token]

requires:
  - phase: 02-authentication-security/01
    provides: "ProblemError, Consumer domain type, auth.SetConsumer/GetConsumer context helpers"
  - phase: 01-gateway-core
    provides: "Block interface (Name + Middleware), proxy.Middleware signature"
provides:
  - "JWTBlock implementing gateway.Block with RS256/ES256/HS256 validation"
  - "JWKS cache with background refresh and unknown kid retry"
  - "Claim extraction to upstream request headers via allowlist"
  - "Consumer identity attached to request context after validation"
affects: [02-authentication-security/03, 02-authentication-security/04, rate-limiting, ai-proxy]

tech-stack:
  added: [lestrrat-go/jwx/v2]
  patterns: [jwk-cache-with-keyset-filtering, bearer-token-extraction, claim-allowlist-forwarding]

key-files:
  created:
    - internal/block/auth/jwt/jwt.go
    - internal/block/auth/jwt/config.go
    - internal/block/auth/jwt/jwt_test.go
  modified: []

key-decisions:
  - "Algorithm filtering via keyset filtering rather than jwt.WithAlgorithms -- prevents alg:none by only matching keys with allowed alg"
  - "Single JWKS refresh retry on parse failure handles unknown kid without separate kid lookup logic"
  - "Server lifecycle context for JWKS cache, not per-request context (prevents cache teardown on request cancel)"

patterns-established:
  - "JWKS keyset filtering: filter keys by allowed algorithm set before passing to jwt.Parse"
  - "Bearer extraction: shared extractBearerToken returning ProblemError for missing/invalid tokens"
  - "Claim allowlist: only ClaimMap keys are forwarded as headers, all others dropped"

requirements-completed: [REQ-2.1]

duration: 6min
completed: 2026-03-21
---

# Phase 02 Plan 02: JWT Validation Block Summary

**JWT validation block with RS256/ES256/HS256 support, JWKS cache with background refresh, alg:none rejection via keyset filtering, and allowlisted claim extraction to upstream headers**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-21T12:01:01Z
- **Completed:** 2026-03-21T12:07:00Z
- **Tasks:** 2 (RED: failing tests, GREEN: implementation)
- **Files modified:** 3

## Accomplishments
- JWT validation block implementing Block interface with RS256, ES256, and HS256 signature verification
- alg:none tokens rejected by filtering JWKS keyset to only allowed algorithms before parse
- JWKS cache with server lifecycle context, background refresh, and one-retry on unknown kid
- Allowlisted claim extraction to upstream headers (non-allowlisted claims dropped)
- Consumer identity (sub claim) attached to request context via auth.SetConsumer
- 27 table-driven tests covering all security edge cases at 88% coverage

## Task Commits

Each task was committed atomically:

1. **Task 1: RED -- Failing tests** - `10be682` (test) -- part of 02-03 commit that included jwt test stubs
2. **Task 2: GREEN -- JWT validation implementation** - `8ce80ac` (feat)

**Plan metadata:** pending

_Note: RED phase tests were committed alongside 02-03 RED phase in a prior execution. GREEN implementation is the new commit._

## Files Created/Modified
- `internal/block/auth/jwt/config.go` - JWTConfig struct with JWKS endpoint, issuer/audience allowlists, algorithm restrictions, claim map, refresh interval, and Validate() method
- `internal/block/auth/jwt/jwt.go` - JWTBlock implementing gateway.Block: Bearer extraction, JWKS cache, token parsing with keyset filtering, claim extraction, consumer context attachment
- `internal/block/auth/jwt/jwt_test.go` - 27 table-driven tests: config validation, token extraction, RS256/ES256/HS256 signature verification, alg:none rejection, expired/nbf/issuer/audience validation, claim extraction allowlist, consumer context, JWKS cache startup and refresh

## Decisions Made
- Algorithm filtering via keyset filtering rather than a separate algorithm check. The JWKS keyset is filtered to only include keys matching AllowedAlgorithms before being passed to jwt.Parse. This inherently prevents alg:none since no key in the set will match "none".
- Single retry pattern for unknown kid: on any parse failure, refresh the JWKS once and retry. This handles key rotation without needing separate kid detection logic.
- Server lifecycle context for jwk.Cache (not per-request context) to prevent cache goroutines from being canceled when individual requests complete.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] jwa.SignatureAlgorithm constants are values not functions**
- **Found during:** Task 1 (test compilation)
- **Issue:** Test code used `jwa.RS256()` but jwx v2 constants are plain values `jwa.RS256`
- **Fix:** Removed parentheses from all jwa constant references
- **Files modified:** internal/block/auth/jwt/jwt_test.go
- **Verification:** Tests compile and run
- **Committed in:** 10be682 (part of prior commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** API surface difference in jwx v2 library. No scope impact.

## Issues Encountered
- RED phase files (config.go, jwt.go stub, jwt_test.go) were committed in a previous 02-03 execution that ran before this plan. The GREEN implementation is the primary deliverable of this execution.
- golangci-lint not installed locally; used `go vet` for static analysis instead.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- JWT validation block complete and tested, ready for integration into block chain
- API key authentication (02-03) can proceed in parallel
- Auth middleware composition (02-04) can reference JWTBlock.Middleware() for chain assembly

---
*Phase: 02-authentication-security*
*Completed: 2026-03-21*
