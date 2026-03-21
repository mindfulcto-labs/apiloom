---
phase: 02-authentication-security
plan: 04
subsystem: security
tags: [cors, size-limit, mtls, tls, io-limitreader, proxy-middleware]

requires:
  - phase: 02-authentication-security
    provides: "Block interface, ProblemError type, proxy middleware pattern"
  - phase: 01-gateway-core
    provides: "Block interface, BlockChain, server.go endpoint handler"
provides:
  - "CORSBlock with restrictive defaults and preflight handling"
  - "SizeLimitBlock with Content-Length pre-check and io.LimitReader"
  - "MTLSBlock with cert rotation via GetClientCertificate callback"
  - "GetTLSConfig context accessor for server.go integration"
affects: [03-rate-limiting, 04-ai-proxy]

tech-stack:
  added: []
  patterns: [CORS origin allowlist at proxy layer, io.LimitReader body wrapping, mTLS via context-propagated tls.Config, GetClientCertificate callback for cert rotation]

key-files:
  created:
    - internal/block/cors/config.go
    - internal/block/cors/cors.go
    - internal/block/cors/cors_test.go
    - internal/block/sizelimit/config.go
    - internal/block/sizelimit/sizelimit.go
    - internal/block/sizelimit/sizelimit_test.go
    - internal/block/mtls/config.go
    - internal/block/mtls/mtls.go
    - internal/block/mtls/mtls_test.go
  modified: []

key-decisions:
  - "CORS implemented directly in proxy middleware without go-chi/cors dependency"
  - "CORS wildcard (*) in AllowedOrigins ignored unless AllowAllOrigins explicitly true"
  - "SizeLimit uses io.LimitReader(maxBytes+1) to detect oversized bodies in streaming"
  - "mTLS tls.Config stored in context via typed key; GetTLSConfig accessor for server.go"
  - "GetClientCertificate callback loads cert from disk each connection for rotation support"

patterns-established:
  - "CORS at proxy layer: origin matching and header injection in proxy.Middleware, preflight short-circuits chain"
  - "Body size enforcement: Content-Length fast-path check + io.LimitReader slow-path wrapping"
  - "Context-propagated transport config: blocks store transport-level config in context for server.go to consume"
  - "headerGet/headerSet helpers: convert map[string][]string to http.Header for method access"

requirements-completed: [REQ-2.4, REQ-2.5, REQ-2.6]

duration: 16min
completed: 2026-03-21
---

# Phase 2 Plan 4: CORS, Size Limit, and mTLS Security Blocks Summary

**CORS with restrictive defaults, request size limit via io.LimitReader, and mTLS with cert rotation callback -- three P1 security blocks for the proxy pipeline**

## Performance

- **Duration:** 16 min
- **Started:** 2026-03-21T12:18:17Z
- **Completed:** 2026-03-21T12:35:12Z
- **Tasks:** 3
- **Files modified:** 9

## Accomplishments
- CORSBlock handles preflight OPTIONS short-circuit and normal request header injection at the Lura proxy layer
- SizeLimitBlock rejects oversized payloads via Content-Length pre-check (fast path) and io.LimitReader wrapping (slow path)
- MTLSBlock configures client certificates with GetClientCertificate callback for cert-manager rotation, enforces TLS 1.2 minimum
- All three blocks implement the Block interface (Name + Middleware) cleanly

## Task Commits

Each task was committed atomically:

1. **Task 1: CORS Block** - `7f18175` (feat)
2. **Task 2: Request Size Limit Block** - `51cf7a6` (feat)
3. **Task 3: mTLS Block** - `4c0fd63` (feat)

## Files Created/Modified
- `internal/block/cors/config.go` - CORSConfig with AllowedOrigins, AllowAllOrigins safety gate, validation
- `internal/block/cors/cors.go` - CORSBlock with preflight short-circuit, origin matching, header injection
- `internal/block/cors/cors_test.go` - 16 tests covering preflight, normal requests, wildcard safety, credentials
- `internal/block/sizelimit/config.go` - SizeLimitConfig with 10MB default, validation
- `internal/block/sizelimit/sizelimit.go` - SizeLimitBlock with Content-Length fast path and io.LimitReader wrapping
- `internal/block/sizelimit/sizelimit_test.go` - 9 tests covering oversized, undersized, exact limit, no body
- `internal/block/mtls/config.go` - MTLSConfig with cert paths, TLS version enforcement, InsecureSkipVerify warning
- `internal/block/mtls/mtls.go` - MTLSBlock with GetClientCertificate callback, context storage, CA bundle
- `internal/block/mtls/mtls_test.go` - 9 tests including live TLS server with client cert verification

## Decisions Made
- Implemented CORS origin matching directly rather than importing go-chi/cors, since the block operates at the Lura proxy layer (proxy.Request/proxy.Response) not http.Handler. The CORS spec is well-defined and the matching logic is straightforward.
- AllowAllOrigins is a separate boolean flag. Even if AllowedOrigins contains "*", it is ignored without AllowAllOrigins=true. This prevents accidental wildcard exposure.
- SizeLimit wraps body with io.LimitReader(maxBytes+1) where the +1 allows downstream code to detect when the limit was actually exceeded vs. exact-fit bodies.
- mTLS block stores tls.Config in context (Option A from plan) rather than exposing a separate TLSConfig() method, keeping the Block interface pattern consistent.
- GetClientCertificate callback reloads cert/key from disk on each TLS handshake to support cert-manager rotation without gateway restart.

## Deviations from Plan

None -- plan executed exactly as written.

## Issues Encountered
None.

## User Setup Required
None -- no external service configuration required.

## Next Phase Readiness
- All three P1 security blocks complete and tested
- Phase 2 security suite is now complete (auth foundation, JWT validation, API key auth, CORS, size limit, mTLS)
- GetTLSConfig context accessor ready for server.go integration when building mTLS-enabled HTTP transports
- Blocks are ready for BlockChain registration in the gateway startup sequence

## Self-Check: PASSED

- All 9 created files exist on disk
- All 3 task commits verified in git log (7f18175, 51cf7a6, 4c0fd63)
- Key patterns confirmed: AllowAllOrigins in cors.go, io.LimitReader in sizelimit.go, tls.VersionTLS12 in config.go, GetClientCertificate in mtls.go

---
*Phase: 02-authentication-security*
*Completed: 2026-03-21*
