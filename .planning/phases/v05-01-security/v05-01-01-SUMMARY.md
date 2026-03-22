---
phase: v05-01-security
plan: 01
subsystem: security
tags: [owasp, dlp, pii, secret-scanning, regex, luhn, shannon-entropy, prometheus]

requires: []
provides:
  - "OWASP API Security Top 10 automated checks (injection, mass assignment, SSRF, broken auth)"
  - "DLP PII detection and masking (email, SSN, credit card with Luhn, phone, IP)"
  - "Secret scanning (AWS keys, GitHub tokens, Stripe keys, high-entropy strings)"
  - "Security block for Lura proxy pipeline with per-route configuration"
  - "Prometheus counter flexgw_security_detections_total"
affects: [v05-01-02, v05-01-03, gateway-pipeline-registration]

tech-stack:
  added: []
  patterns:
    - "Security scanners as composable units in internal/security/ consumed by block"
    - "Fail-closed OWASP checks — block action returns 403 immediately"
    - "DLP masks both request body (before upstream) and response body (before client)"
    - "Shannon entropy for detecting unknown high-entropy secrets"

key-files:
  created:
    - internal/security/owasp.go
    - internal/security/owasp_test.go
    - internal/security/dlp.go
    - internal/security/dlp_test.go
    - internal/security/secretscan.go
    - internal/security/secretscan_test.go
    - internal/block/security/block.go
    - internal/block/security/block_test.go
  modified: []

key-decisions:
  - "Used Go regexp package (no CGO) for all pattern matching — fits CGO_ENABLED=0 constraint"
  - "Phone regex requires separators between groups to avoid false positives on digit strings like CC numbers"
  - "Luhn validation on credit card detection to filter false positives"
  - "Shannon entropy threshold set at 4.5 with minimum 40 chars to avoid flagging normal base64"
  - "Secret redaction shows first 4 chars only for identification without exposure"

patterns-established:
  - "Security scanner pattern: standalone scanner in internal/security/ with block wrapper in internal/block/security/"
  - "PII masking strategies: Redact, Hash (SHA-256 truncated), PartialMask (last 4 visible)"

requirements-completed: [SEC-1.1, SEC-1.2, SEC-1.3]

duration: 7min
completed: 2026-03-22
---

# Phase v05-01 Plan 01: OWASP + DLP + Secret Scanning Summary

**OWASP API Top 10 checker with SQL/NoSQL/LDAP injection detection, DLP PII masking with Luhn-validated credit cards, and secret scanner with Shannon entropy analysis — all wired as a fail-closed security block in the Lura proxy pipeline**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-22T12:02:21Z
- **Completed:** 2026-03-22T12:08:56Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- OWASP checker detects SQL, NoSQL, LDAP injection patterns in query params; blocks mass assignment and missing auth headers; detects SSRF against private IPs and cloud metadata endpoints
- DLP scanner masks email, SSN, credit card (with Luhn validation), phone, and IP addresses using configurable strategies (redact, hash, partial-mask)
- Secret scanner catches AWS access keys, GitHub PATs/OAuth tokens, Stripe keys, and high-entropy strings via Shannon entropy
- Security block integrates all three scanners into the Lura proxy chain with request-side and response-side scanning, per-route toggles, and Prometheus metrics

## Task Commits

Each task was committed atomically:

1. **Task 1: OWASP + DLP + secret scanner (RED)** - `80c8ccb` (test)
2. **Task 1: OWASP + DLP + secret scanner (GREEN)** - `70a0f8e` (feat)
3. **Task 2: Security block (RED)** - `ef5d23d` (test)
4. **Task 2: Security block (GREEN)** - `a750158` (feat)

## Files Created/Modified
- `internal/security/owasp.go` - OWASP API Security Top 10 checker with configurable per-check toggles
- `internal/security/owasp_test.go` - Table-driven tests for injection, mass assignment, SSRF, broken auth, false positives
- `internal/security/dlp.go` - DLP PII scanner with Luhn CC validation, three masking strategies
- `internal/security/dlp_test.go` - Tests for all PII types, masking strategies, overlapping detections
- `internal/security/secretscan.go` - Secret scanner with known prefixes and Shannon entropy analysis
- `internal/security/secretscan_test.go` - Tests for AWS/GitHub/Stripe keys, entropy detection, false positive avoidance
- `internal/block/security/block.go` - Security block wiring scanners into Lura proxy pipeline
- `internal/block/security/block_test.go` - Integration tests for block with OWASP blocking, DLP masking, secret redaction

## Decisions Made
- Used Go `regexp` package exclusively (no CGO) to maintain CGO_ENABLED=0 build requirement
- Phone number regex requires separator characters between digit groups to prevent false positives on credit card numbers
- Shannon entropy threshold calibrated at 4.5 bits with 40-character minimum to avoid flagging normal base64 content
- Secret redaction displays first 4 characters only, balancing identification with security
- DLP scans both request body (before upstream) and response body (before client) for complete coverage

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed SQL injection regex not matching URL-encoded input**
- **Found during:** Task 1 (OWASP checker implementation)
- **Issue:** SQL injection pattern wrapped quotes incorrectly, failing to match `1' OR '1'='1`
- **Fix:** Simplified regex to match the injection pattern without requiring terminal quote characters
- **Files modified:** internal/security/owasp.go, internal/security/owasp_test.go
- **Verification:** All injection pattern tests pass including the originally failing case
- **Committed in:** 70a0f8e (Task 1 GREEN commit)

**2. [Rule 1 - Bug] Fixed phone regex matching credit card numbers**
- **Found during:** Task 1 (DLP scanner implementation)
- **Issue:** Phone regex matched 16-digit CC numbers because separators were optional
- **Fix:** Made separator characters required between digit groups
- **Files modified:** internal/security/dlp.go
- **Verification:** Invalid Luhn CC no longer detected as phone; valid phone numbers still detected
- **Committed in:** 70a0f8e (Task 1 GREEN commit)

---

**Total deviations:** 2 auto-fixed (2 bugs)
**Impact on plan:** Both fixes necessary for correct scanner behavior. No scope creep.

## Issues Encountered
- golangci-lint not installed on this machine; used `go vet` as alternative (clean)

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Security scanners ready for integration with gateway pipeline registration
- Block follows the same interface as auth, ratelimit, and other existing blocks
- Prometheus metric `flexgw_security_detections_total` ready for dashboard integration

---
*Phase: v05-01-security*
*Completed: 2026-03-22*
