---
phase: v06-08-security-hardening
plan: 01
subsystem: security
tags: [csp, csrf, xss, hsts, sanitization, middleware, edge-runtime]

requires:
  - phase: v06-07-visualization
    provides: "Middleware and Next.js config to wrap with security"
provides:
  - "CSP header generation with nonce-based script allowlisting"
  - "CSRF token generation and timing-safe validation"
  - "Security headers middleware (HSTS, X-Frame-Options, etc.)"
  - "Input sanitization utilities (XSS, prompt injection, SQL injection)"
affects: [v06-08-02, v06-09, v06-10]

tech-stack:
  added: []
  patterns:
    - "Web Crypto API for Edge runtime compatibility (no Node crypto)"
    - "Constant-time XOR comparison for secret comparison in Edge"
    - "Nonce-based CSP passed via x-csp-nonce response header"
    - "CSRF cookie httpOnly:false + header validation pattern"

key-files:
  created:
    - web/lib/security/csp.ts
    - web/lib/security/csrf.ts
    - web/lib/security/headers.ts
    - web/lib/security/sanitize.ts
  modified:
    - web/middleware.ts
    - web/next.config.ts

key-decisions:
  - "Edge-compatible Web Crypto API instead of Node crypto (middleware runs in Edge runtime)"
  - "Constant-time XOR comparison instead of crypto.timingSafeEqual (not available in Edge)"
  - "Omitted Cross-Origin-Embedder-Policy to avoid breaking cross-origin font loading"
  - "CSRF cookie is NOT httpOnly so client JS can read and include in headers"

patterns-established:
  - "Security headers applied in middleware, not next.config.ts (dynamic nonce requires it)"
  - "CSRF double-submit cookie pattern: server sets cookie, client sends in header, middleware compares"

requirements-completed: [SEC-01, SEC-02, SEC-03]

duration: 2min
completed: 2026-03-22
---

# Phase v06-08 Plan 01: Security Hardening Summary

**Nonce-based CSP, CSRF double-submit cookies, XSS sanitization, and OWASP security headers on every response via Edge-compatible middleware**

## Performance

- **Duration:** 2 min
- **Started:** 2026-03-22T17:18:13Z
- **Completed:** 2026-03-22T17:20:52Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- Four security utility modules: CSP generation, CSRF tokens, security headers, input sanitization
- Middleware wired with CSRF validation on all mutation requests (POST/PUT/DELETE/PATCH)
- Every response includes strict security headers: CSP, HSTS, X-Frame-Options, X-Content-Type-Options, Referrer-Policy, Permissions-Policy, COOP
- Prompt injection detection with base64-decoded variant checking

## Task Commits

Each task was committed atomically:

1. **Task 1: Create security utilities** - `67944eb` (feat)
2. **Task 2: Wire security into middleware and Next.js config** - `913ab79` (feat)

## Files Created/Modified
- `web/lib/security/csp.ts` - CSP header generation with nonce, generateNonce using Web Crypto
- `web/lib/security/csrf.ts` - CSRF token generation (randomUUID) and constant-time validation
- `web/lib/security/headers.ts` - Security headers middleware (10 headers on every response)
- `web/lib/security/sanitize.ts` - XSS sanitization, prompt injection detection, SQL defense-in-depth
- `web/middleware.ts` - Integrated security layer: CSRF check, auth, headers, cookie on every response
- `web/next.config.ts` - X-Robots-Tag noindex for non-production environments

## Decisions Made
- Used Web Crypto API (crypto.getRandomValues, crypto.randomUUID) instead of Node crypto module because Next.js middleware runs in Edge runtime where Node built-ins are unavailable
- Implemented constant-time XOR comparison for CSRF tokens since crypto.timingSafeEqual is not available in Edge runtime
- Omitted Cross-Origin-Embedder-Policy (require-corp) to avoid breaking cross-origin font loading from CDNs
- CSRF cookie set with httpOnly: false so client JavaScript can read the token and include it in the x-csrf-token header for mutation requests

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Switched from Node crypto to Web Crypto API**
- **Found during:** Task 2 (middleware integration)
- **Issue:** Next.js middleware runs in Edge runtime; Node.js crypto module (randomBytes, timingSafeEqual) is not available
- **Fix:** Rewrote csp.ts to use crypto.getRandomValues + btoa, csrf.ts to use crypto.randomUUID + XOR-based constant-time comparison
- **Files modified:** web/lib/security/csp.ts, web/lib/security/csrf.ts
- **Verification:** TypeScript compiles cleanly, no Node imports in security modules
- **Committed in:** 913ab79 (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Required for Edge runtime compatibility. No scope creep.

## Issues Encountered
None beyond the Edge runtime adaptation documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Security headers active on all responses, ready for E2E testing
- CSRF infrastructure ready for client-side integration (read cookie, send in header)
- Sanitization utilities available for any form/input handling

## Self-Check: PASSED

All 7 files FOUND. Both commit hashes (67944eb, 913ab79) FOUND in git log.

---
*Phase: v06-08-security-hardening*
*Completed: 2026-03-22*
