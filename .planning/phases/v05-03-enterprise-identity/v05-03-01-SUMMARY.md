---
phase: v05-03-enterprise-identity
plan: 01
subsystem: auth
tags: [oidc, saml, sso, zitadel, jwx, jwt, identity]

# Dependency graph
requires: []
provides:
  - "OIDC relying party client with discovery, token exchange, and ID token validation"
  - "SAML service provider with metadata fetch, AuthnRequest, and response validation"
  - "SSOManager orchestrating per-org provider delegation"
  - "SSO configuration CRUD API endpoints at /api/v1/sso/*"
  - "SSOConfigStore interface for persistence"
affects: [v05-03-02, portal-auth, org-management]

# Tech tracking
tech-stack:
  added: [lestrrat-go/jwx/v2 (JWKS caching for OIDC)]
  patterns: [per-org SSO config, unified UserInfo across OIDC/SAML, secrets redaction in API responses]

key-files:
  created:
    - internal/identity/oidc.go
    - internal/identity/oidc_test.go
    - internal/identity/saml.go
    - internal/identity/saml_test.go
    - internal/identity/sso.go
    - internal/identity/sso_test.go
    - internal/controlplane/sso_handler.go
    - internal/controlplane/sso_handler_test.go
  modified:
    - internal/controlplane/server.go

key-decisions:
  - "Used lestrrat-go/jwx/v2 (already in go.mod) for JWKS caching and JWT validation instead of adding a new dependency"
  - "SAML implemented with encoding/xml + crypto/x509 to maintain CGO_ENABLED=0 constraint"
  - "SSO config validated by attempting actual OIDC discovery or SAML metadata fetch before persisting"
  - "Secrets (client_secret) never included in GET /sso/config responses"

patterns-established:
  - "Identity package pattern: internal/identity/ for all SSO/auth provider integrations"
  - "Config validation pattern: validate external connectivity before saving configuration"
  - "Secret redaction pattern: separate API view types that exclude sensitive fields"

requirements-completed: [ENT-3.1]

# Metrics
duration: 6min
completed: 2026-03-22
---

# Phase v05-03 Plan 01: OIDC/SAML SSO Summary

**OIDC and SAML SSO clients with per-org provider selection, token/assertion validation, and control plane config API**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T12:02:09Z
- **Completed:** 2026-03-22T12:09:03Z
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments
- OIDC client with .well-known discovery, JWKS-cached token validation (iss, aud, exp, nonce checks)
- SAML service provider with IdP metadata parsing, AuthnRequest generation, and response condition validation
- SSOManager that delegates to OIDC or SAML based on per-org configuration
- SSO configuration CRUD endpoints with validation and secret redaction
- Control plane routes wired at /api/v1/sso/*

## Task Commits

Each task was committed atomically:

1. **Task 1: OIDC + SAML SSO clients and manager (RED)** - `03b3538` (test)
2. **Task 1: OIDC + SAML SSO clients and manager (GREEN)** - `2db6152` (feat)
3. **Task 2: SSO configuration API endpoints** - `abbb3c2` (feat)

_Note: Task 1 followed TDD with separate RED and GREEN commits._

## Files Created/Modified
- `internal/identity/oidc.go` - OIDC relying party: discovery, auth URL, code exchange, ID token validation via JWKS
- `internal/identity/oidc_test.go` - Tests for OIDC discovery, auth URL generation, token validation (valid, expired, wrong aud/nonce/iss)
- `internal/identity/saml.go` - SAML SP: metadata parsing, AuthnRequest URL, response validation (conditions, audience)
- `internal/identity/saml_test.go` - Tests for SAML metadata fetch, authn request, response validation (malformed, expired, wrong audience, valid)
- `internal/identity/sso.go` - SSOManager: per-org provider delegation, unified UserInfo, callback handling
- `internal/identity/sso_test.go` - Tests for manager delegation, callback with OIDC token, UserInfo struct
- `internal/controlplane/sso_handler.go` - SSO config CRUD handler, login redirect, callback processing
- `internal/controlplane/sso_handler_test.go` - Tests for GET/PUT/DELETE config, login 404, callback edge cases
- `internal/controlplane/server.go` - Wired /sso routes into control plane API

## Decisions Made
- Used lestrrat-go/jwx/v2 for JWKS caching (already in go.mod from JWT auth block) rather than adding a new OIDC library
- Implemented SAML with stdlib encoding/xml + crypto/x509 to keep CGO_ENABLED=0 (no crewjam/saml which needs CGO XML parser)
- SSO config validation performs actual OIDC discovery or SAML metadata fetch before persisting, catching misconfigurations early
- Secrets never returned in API GET responses; separate view types enforce redaction at the type system level

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed jwt.WithKeySet API usage**
- **Found during:** Task 1 (GREEN phase)
- **Issue:** jwx v2 jwt.WithKeySet does not accept jwa.SignatureAlgorithm as second argument (API changed from v1)
- **Fix:** Removed algorithm argument, let key set determine algorithm from key metadata
- **Files modified:** internal/identity/oidc.go
- **Verification:** All OIDC token validation tests pass
- **Committed in:** 2db6152 (Task 1 GREEN commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Minor API compatibility fix. No scope creep.

## Issues Encountered
- golangci-lint not installed in environment, skipped lint verification (non-blocking)

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Identity package ready for portal integration (v05-03-02)
- SSOConfigStore interface defined; next plan can implement Postgres persistence
- UserInfo struct provides unified identity for both OIDC and SAML flows

---
*Phase: v05-03-enterprise-identity*
*Completed: 2026-03-22*
