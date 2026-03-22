# Phase 2: Authentication & Security - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 2 delivers authentication and security blocks for FlexGateway: JWT validation middleware, API key authentication with lifecycle management (create/rotate/revoke), mTLS to upstream services, CORS configuration, and request size limits. All implemented as Blocks using the Block interface defined in Phase 1.

**What ships:** Six security-related blocks that plug into the BlockChain from Phase 1. JWT and API key auth are P0 (must-have). mTLS, CORS, and request size limits are P1 (important but lower priority).

**What does NOT ship:** OIDC/SAML integration (Phase 3), RBAC for management API (Phase 3), WAF/DLP (Phase 4). Dashboard for key management (Phase 6).
</domain>

<decisions>
## Implementation Decisions

### JWT Validation (REQ-2.1) [P0]
- Validates signature: RS256, ES256, HS256
- Validates standard claims: exp, iss, aud, nbf
- MUST reject alg:none tokens (security.md rule)
- MUST validate alg header matches expected algorithm per route
- MUST validate iss and aud against configured allowlists
- JWKS endpoint with TTL cache + background refresh (not fetch-once-at-startup)
- On unknown kid: one immediate JWKS refresh, rate-limited
- Extracts configurable claims into request headers for upstream
- Claim allowlist required — never blindly forward all claims
- Configurable per-route (some public, some require JWT)
- Returns 401 with RFC 7807 structured error

### API Key Auth (REQ-2.2) [P0]
- Keys via header (X-API-Key) or query parameter (?api_key=)
- Keys stored as bcrypt hashes in Postgres (cost >= 12)
- Key lookup cached in-memory with configurable TTL
- Consumer identity attached to request context (typed key, not string)
- Comparison via bcrypt.CompareHashAndPassword only — no short-circuit, no timing oracle
- Returns 401 on invalid key, 403 on disabled key

### API Key Lifecycle (REQ-2.3) [P0]
- Create: crypto/rand for key generation, return full key once, store bcrypt hash
- Rotate: new key created, old key deprecated with configurable grace period
- Revoke: immediate invalidation, 401 on subsequent use
- Key metadata: consumer_id, created_at, last_used_at, expires_at, rate_limit_override
- Postgres schema: consumers table + api_keys table with foreign key
- Available via internal Go API (REST API comes in Phase 6)

### mTLS (REQ-2.4) [P1]
- Gateway presents client certificate to upstream services
- Validates upstream server certificates
- Configurable CA bundle per upstream service
- TLS version (min 1.2) and cipher suite configuration
- Integration path with cert-manager (certificate rotation)
- Per-backend configuration via ExtraConfig

### CORS (REQ-2.5) [P1]
- Configurable per-route: allowed origins, methods, headers, credentials, max-age
- Wildcard origin with explicit opt-in
- Preflight (OPTIONS) handling
- Defaults to NO CORS (restrictive) — AllowAllOrigins never in production

### Request Size Limits (REQ-2.6) [P1]
- Global default: 10MB
- Per-route override
- Content-Length header check before body read (early rejection)
- Returns 413 Payload Too Large with descriptive error
- Uses io.LimitReader (per security.md)

### Claude's Discretion
- JWT library choice (golang-jwt/jwt vs lestrrat-go/jwx)
- In-memory cache implementation for API keys (sync.Map vs sharded map vs ttlcache)
- Consumer data model design
- How blocks are ordered in the chain (auth before rate limit)
- Migration numbering (002_xxx, 003_xxx)
</decisions>

<specifics>
## Specific Ideas

### Block Registration Order
Auth blocks should run early in the chain:
1. RequestSizeLimit (reject oversized payloads first — cheapest check)
2. CORS (handle preflight before auth)
3. JWT / APIKey (authenticate — attach consumer identity to context)
4. (Future: RateLimit uses consumer identity from auth)

### Database Schema Extension
```sql
-- 002: consumers and api_keys
CREATE TABLE consumers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    metadata JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID NOT NULL REFERENCES consumers(id),
    key_hash TEXT NOT NULL,  -- bcrypt
    key_prefix TEXT NOT NULL, -- first 8 chars for identification
    is_active BOOLEAN DEFAULT true,
    deprecated_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    rate_limit_override JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### Security Rules (from .claude/rules/security.md)
- crypto/rand for key generation
- subtle.ConstantTimeCompare NOT needed (bcrypt handles timing safety)
- Never log full API keys — redact to last 4 chars
- JWT: reject alg:none, validate alg matches expected
- TLS MinVersion: 1.2
- CORS: no AllowAllOrigins in production
- Fail-closed: if auth can't verify, deny (401)
</specifics>

<deferred>
## Deferred Ideas

- OIDC/SAML integration — Phase 3
- Dashboard for key management — Phase 6 (after control plane API)
- REST API endpoints for key CRUD — Phase 6 (control plane)
- RBAC on management plane — Phase 3 (OpenFGA)
- API key query parameter support deprecated in favor of header-only (consider for Phase 2+)
</deferred>

---

*Phase: 02-authentication-security*
*Context gathered: 2026-03-21 via PRD Express Path*
