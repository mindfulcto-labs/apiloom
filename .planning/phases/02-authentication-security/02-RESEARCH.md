# Phase 2: Authentication & Security - Research

**Researched:** 2026-03-21
**Domain:** Go JWT validation, API key lifecycle, mTLS, CORS, request size limiting — all as Lura proxy middleware Blocks
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**JWT Validation (REQ-2.1)**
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

**API Key Auth (REQ-2.2)**
- Keys via header (X-API-Key) or query parameter (?api_key=)
- Keys stored as bcrypt hashes in Postgres (cost >= 12)
- Key lookup cached in-memory with configurable TTL
- Consumer identity attached to request context (typed key, not string)
- Comparison via bcrypt.CompareHashAndPassword only — no short-circuit, no timing oracle
- Returns 401 on invalid key, 403 on disabled key

**API Key Lifecycle (REQ-2.3)**
- Create: crypto/rand for key generation, return full key once, store bcrypt hash
- Rotate: new key created, old key deprecated with configurable grace period
- Revoke: immediate invalidation, 401 on subsequent use
- Key metadata: consumer_id, created_at, last_used_at, expires_at, rate_limit_override
- Postgres schema: consumers table + api_keys table with foreign key
- Available via internal Go API (REST API comes in Phase 6)

**mTLS (REQ-2.4)**
- Gateway presents client certificate to upstream services
- Validates upstream server certificates
- Configurable CA bundle per upstream service
- TLS version (min 1.2) and cipher suite configuration
- Integration path with cert-manager (certificate rotation)
- Per-backend configuration via ExtraConfig

**CORS (REQ-2.5)**
- Configurable per-route: allowed origins, methods, headers, credentials, max-age
- Wildcard origin with explicit opt-in
- Preflight (OPTIONS) handling
- Defaults to NO CORS (restrictive) — AllowAllOrigins never in production

**Request Size Limits (REQ-2.6)**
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

### Deferred Ideas (OUT OF SCOPE)
- OIDC/SAML integration — Phase 3
- Dashboard for key management — Phase 6 (after control plane API)
- REST API endpoints for key CRUD — Phase 6 (control plane)
- RBAC on management plane — Phase 3 (OpenFGA)
- API key query parameter support deprecated in favor of header-only (consider for Phase 2+)
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|-----------------|
| REQ-2.1 | JWT validation middleware (RS256, ES256, HS256, JWKS rotation) | lestrrat-go/jwx v2 with jwk.Cache; alg:none auto-rejected when verification enabled |
| REQ-2.2 | API key authentication (bcrypt hashed, cached lookup) | golang.org/x/crypto/bcrypt cost>=12; jellydator/ttlcache v3 for cached lookups |
| REQ-2.3 | API key lifecycle management (create, rotate, revoke) | crypto/rand generation; Postgres consumers+api_keys schema; internal Go API |
| REQ-2.4 | mTLS support to upstream services | stdlib crypto/tls — no external library needed; per-backend http.Transport |
| REQ-2.5 | CORS configuration per-route | go-chi/cors as chi-native option; rs/cors as general option; implement as Block |
| REQ-2.6 | Request size limits | io.LimitReader + Content-Length pre-check; http.MaxBytesReader alternative |
</phase_requirements>

---

## Summary

Phase 2 implements six security Blocks that plug into the existing BlockChain from Phase 1. The codebase already has the Block interface (`Name() string`, `Middleware() proxy.Middleware`), the BlockChain compositor, and a chi-based server. All six blocks live in `internal/block/` following the established add-block skill pattern.

The most architecturally significant choice (discrete from security decisions) is the JWT library. **lestrrat-go/jwx v2** is the right pick: it provides JWKS cache with background auto-refresh as a first-class feature, rejects `alg:none` automatically when verification is enabled, and handles JWK key set matching (including `kid` lookup) natively. The simpler `golang-jwt/jwt v5` would require hand-rolling the JWKS cache and refresh logic, which is exactly what security.md says not to do.

For the API key cache, **jellydator/ttlcache v3** is the standard choice — generic, TTL-aware, goroutine-safe, with a clean `Cache[K, V]` API. The sync.Map alternative has no TTL semantics and would require a separate expiry goroutine, adding complexity for no benefit.

The two new Postgres migrations (002 for consumers, 003 for api_keys) extend the existing schema cleanly. The consumers table supports future Phase 6 RBAC. The api_keys table stores bcrypt hashes, never plaintext, with a key_prefix column (first 8 chars of raw key, safe to display) for log identification.

**Primary recommendation:** Use lestrrat-go/jwx v2 for JWT/JWKS. Use jellydator/ttlcache v3 for API key cache. Implement all six blocks as pure Lura proxy middleware (not http.Handler) following the existing Block interface.

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| lestrrat-go/jwx/v2 | v2.1.x | JWT parse/verify + JWKS cache auto-refresh | Only library with built-in JWKS cache + background refresh; alg:none rejected automatically |
| golang.org/x/crypto | v0.48.0 (already in go.mod) | bcrypt for API key hashing | Already present; bcrypt.CompareHashAndPassword handles timing safety natively |
| jellydator/ttlcache/v3 | v3.3.x | Generic TTL cache for API key lookups | Generics-native, goroutine-safe, TTL per item, no separate expiry goroutine needed |
| github.com/rs/cors OR github.com/go-chi/cors | latest | CORS preflight + header handling | Established, well-tested; go-chi/cors integrates directly with chi router |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| crypto/tls (stdlib) | built-in | mTLS client certificates to upstream | No external library needed for mTLS; stdlib is complete |
| crypto/rand (stdlib) | built-in | API key generation (32 bytes -> hex) | MANDATORY per security.md; never math/rand |
| crypto/x509 (stdlib) | built-in | CA bundle loading for mTLS | Used with crypto/tls |
| encoding/json (stdlib) | built-in | RFC 7807 error responses | Standard; no external library needed for simple problem+json |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| lestrrat-go/jwx v2 | golang-jwt/jwt v5 | golang-jwt is simpler but requires hand-rolling JWKS cache + refresh — high security risk |
| jellydator/ttlcache v3 | sync.Map + manual expiry | sync.Map has no TTL; hand-rolling expiry is error-prone and adds goroutine complexity |
| jellydator/ttlcache v3 | patrickmn/go-cache | go-cache is not generics-native; less type-safe |
| go-chi/cors | rs/cors | rs/cors is the parent; go-chi/cors is chi-optimized. Either works; go-chi/cors is idiomatic for this project |
| Custom RFC 7807 struct | external problem-detail package | The format is simple enough to implement inline; avoids an extra dependency |

**Installation:**
```bash
go get github.com/lestrrat-go/jwx/v2@latest
go get github.com/jellydator/ttlcache/v3@latest
go get github.com/go-chi/cors@latest
```
(golang.org/x/crypto is already in go.mod as an indirect dependency of pgx.)

---

## Architecture Patterns

### Recommended Project Structure
```
internal/block/
├── auth/
│   ├── jwt/
│   │   ├── config.go          # JWTConfig struct — issuer allowlist, aud, alg, JWKS URL, claim map
│   │   ├── jwt.go             # JWTBlock implements Block; uses jwk.Cache
│   │   └── jwt_test.go        # table-driven unit tests; fuzz test for token parser
│   └── apikey/
│       ├── config.go          # APIKeyConfig struct — header name, query param flag, TTL
│       ├── apikey.go          # APIKeyBlock implements Block; uses ttlcache
│       └── apikey_test.go     # unit tests; integration test with Postgres testcontainer
├── cors/
│   ├── config.go              # CORSConfig struct — per-route origins, methods, headers
│   ├── cors.go                # CORSBlock implements Block
│   └── cors_test.go
├── sizelimit/
│   ├── config.go              # SizeLimitConfig — max bytes, per-route override
│   ├── sizelimit.go           # SizeLimitBlock implements Block
│   └── sizelimit_test.go
└── mtls/
    ├── config.go              # MTLSConfig — cert/key paths, CA bundle path, min TLS version
    ├── mtls.go                # MTLSBlock implements Block; wraps http.Transport
    └── mtls_test.go

internal/config/
└── migrations/
    ├── 001_create_config_tables.up.sql    (existing)
    ├── 001_create_config_tables.down.sql  (existing)
    ├── 002_create_consumers.up.sql        # NEW: consumers table
    ├── 002_create_consumers.down.sql
    ├── 003_create_api_keys.up.sql         # NEW: api_keys table
    └── 003_create_api_keys.down.sql

internal/domain/
├── config.go                  (existing — add Consumer, APIKey types here)
└── errors.go                  (existing — ErrUnauthorized, ErrForbidden already defined)
```

### Pattern 1: Block as Lura Proxy Middleware (not http.Handler)
**What:** Every Block's `Middleware()` method returns `proxy.Middleware` — a function `func(next ...proxy.Proxy) proxy.Proxy`. The block intercepts the Lura proxy.Request/proxy.Response, not the raw HTTP request. Auth context values travel via `context.Context`.

**When to use:** All blocks in this phase. This is the ARCHITECTURAL INVARIANT from CLAUDE.md.

**Example (JWT auth block structure):**
```go
// Source: established Block interface from internal/gateway/block.go
type JWTBlock struct {
    config JWTConfig
    cache  *jwk.Cache
    logger *slog.Logger
}

func (b *JWTBlock) Name() string { return "auth-jwt" }

func (b *JWTBlock) Middleware() proxy.Middleware {
    return func(next ...proxy.Proxy) proxy.Proxy {
        var nextProxy proxy.Proxy
        if len(next) > 0 {
            nextProxy = next[0]
        } else {
            nextProxy = proxy.NoopProxy
        }
        return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
            // 1. Extract token from Authorization: Bearer <token>
            tokenStr := extractBearerToken(req.Headers)
            if tokenStr == "" {
                return nil, newProblemError(http.StatusUnauthorized, "missing_token", "Bearer token required")
            }
            // 2. Parse + verify (JWKS lookup, alg check, claims check)
            tok, err := b.parseAndVerify(ctx, tokenStr)
            if err != nil {
                return nil, newProblemError(http.StatusUnauthorized, "invalid_token", "Token validation failed")
            }
            // 3. Attach consumer identity to context
            ctx = context.WithValue(ctx, ctxKeyConsumer{}, ConsumerFromToken(tok))
            // 4. Forward allowed claims as headers
            injectClaimHeaders(req, tok, b.config.ClaimMap)
            return nextProxy(ctx, req)
        }
    }
}
```

### Pattern 2: JWKS Cache with Background Refresh (lestrrat-go/jwx v2)
**What:** `jwk.NewCache(ctx)` creates a cache bound to a context. Register JWKS URLs with minimum refresh intervals. `cache.Get()` returns a reasonably-fresh keyset; on unknown `kid`, call `cache.Refresh()` once (rate-limited).

**When to use:** JWTBlock initialization and per-request verification.

**Example:**
```go
// Source: pkg.go.dev/github.com/lestrrat-go/jwx/v2/jwk
cache := jwk.NewCache(ctx)
if err := cache.Register(
    config.JWKSEndpoint,
    jwk.WithMinRefreshInterval(15*time.Minute),
); err != nil {
    return nil, fmt.Errorf("registering JWKS URL: %w", err)
}
// Force initial fetch to validate URL at startup
if _, err := cache.Refresh(ctx, config.JWKSEndpoint); err != nil {
    return nil, fmt.Errorf("initial JWKS fetch: %w", err)
}

// Per-request: parse + verify
keyset, err := cache.Get(ctx, config.JWKSEndpoint)
if err != nil {
    return nil, fmt.Errorf("getting JWKS: %w", err)
}
tok, err := jwt.Parse(tokenBytes,
    jwt.WithKeySet(keyset),
    jwt.WithValidate(true),
    jwt.WithIssuer(config.Issuer),      // validates iss
    jwt.WithAudience(config.Audience),  // validates aud
)
```

**alg:none behavior:** lestrrat-go/jwx v2 returns an error when `alg:none` is encountered during `jwt.Parse()` with verification enabled. This is automatic — no explicit check needed, but a test MUST verify it.

### Pattern 3: API Key Lookup with TTL Cache
**What:** On first request with a given key, look up the bcrypt hash from Postgres, compare, and cache the resolved Consumer record with a TTL. Subsequent requests within TTL skip the DB round-trip.

**Key insight:** bcrypt comparison (~100ms) is the bottleneck, not the DB query. Caching resolves this. Never cache a "key is valid" boolean — cache the full Consumer record so revocation during the TTL window is the only acceptable staleness risk (configurable TTL makes this a knob).

**Example:**
```go
// Source: pkg.go.dev/github.com/jellydator/ttlcache/v3
type APIKeyBlock struct {
    store  ConsumerStore
    cache  *ttlcache.Cache[string, *domain.Consumer]
    config APIKeyConfig
}

func NewAPIKeyBlock(store ConsumerStore, cfg APIKeyConfig) (*APIKeyBlock, error) {
    c := ttlcache.New[string, *domain.Consumer](
        ttlcache.WithTTL[string, *domain.Consumer](cfg.CacheTTL),
    )
    go c.Start() // starts background expiry goroutine
    return &APIKeyBlock{store: store, cache: c, config: cfg}, nil
}

// In Middleware:
item := b.cache.Get(keyPrefix) // keyPrefix = first 8 chars, safe lookup key
if item != nil && !item.IsExpired() {
    consumer := item.Value()
    // still need to bcrypt compare for security — cache hit skips DB, not bcrypt
}
```

**Cache key consideration:** Use `key_prefix` (first 8 chars) as the cache lookup key. This avoids storing the raw key in cache memory. On cache miss, query Postgres by key_prefix, then bcrypt compare.

### Pattern 4: Consumer Context Key (typed, not string)
**What:** Attach authenticated Consumer to request context using an unexported struct type as the key. This is required by CLAUDE.md (context values: unexported typed keys, accessor functions).

```go
// In internal/block/auth/ — shared across jwt and apikey blocks
type ctxKeyConsumer struct{}

// SetConsumer attaches a verified consumer identity to the context.
func SetConsumer(ctx context.Context, c *domain.Consumer) context.Context {
    return context.WithValue(ctx, ctxKeyConsumer{}, c)
}

// GetConsumer retrieves the consumer identity from context.
// Returns nil if no consumer was set (unauthenticated request).
func GetConsumer(ctx context.Context) *domain.Consumer {
    c, _ := ctx.Value(ctxKeyConsumer{}).(*domain.Consumer)
    return c
}
```

Both JWTBlock and APIKeyBlock use SetConsumer/GetConsumer. Rate limiting (Phase 3) uses GetConsumer.

### Pattern 5: Request Size Limit (io.LimitReader on proxy.Request.Body)
**What:** Check Content-Length header first (cheap, pre-read rejection). Then wrap `req.Body` with `io.LimitReader`. If the limited read reaches the cap, return 413.

```go
// Source: security.md rule — always io.LimitReader, never bare io.ReadAll
func (b *SizeLimitBlock) Middleware() proxy.Middleware {
    return func(next ...proxy.Proxy) proxy.Proxy {
        // ...
        return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
            maxBytes := b.config.MaxBytes // e.g. 10 * 1024 * 1024

            // Fast path: reject based on Content-Length header
            if cl := req.Headers.Get("Content-Length"); cl != "" {
                if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n > maxBytes {
                    return nil, newProblemError(http.StatusRequestEntityTooLarge,
                        "payload_too_large", fmt.Sprintf("request body exceeds %d bytes", maxBytes))
                }
            }

            // Wrap body with limit — downstream reads are bounded
            if req.Body != nil {
                req.Body = io.NopCloser(io.LimitReader(req.Body, maxBytes+1))
            }
            return nextProxy(ctx, req)
        }
    }
}
```

### Pattern 6: Block Ordering in Chain
The CONTEXT.md specifies the correct order. The BlockChain wraps outermost-first, so blocks are registered in this order:

```
1. SizeLimitBlock   — reject oversized payloads FIRST (cheapest check, prevents body reads)
2. CORSBlock        — handle OPTIONS preflight before auth (no auth needed for preflight)
3. JWTBlock         — validate JWT, attach consumer to context
4. APIKeyBlock      — validate API key, attach consumer to context (mutually exclusive with JWT per route config)
```

Phase 3 RateLimit block will insert after auth, consuming consumer identity from context.

### Pattern 7: RFC 7807 Error Response
**What:** All auth errors return `Content-Type: application/problem+json` with `status`, `type`, `title`, `detail` fields. Implement as a simple helper, no external library needed.

```go
type problemDetail struct {
    Type   string `json:"type"`
    Title  string `json:"title"`
    Status int    `json:"status"`
    Detail string `json:"detail"`
}

// newProblemResponse writes a RFC 7807 JSON error to a proxy error.
// Because Blocks return (proxy.Response, error), auth errors are returned as
// errors that the server layer converts to HTTP responses.
// The server's error handler must check for *ProblemError and render accordingly.
```

**Important:** The current server.go error handler uses `http.Error(w, err.Error(), http.StatusBadGateway)` for all proxy errors. Phase 2 must introduce a `ProblemError` sentinel type that the server handler inspects, writing `application/problem+json` responses with the correct status code.

### Anti-Patterns to Avoid
- **Returning 200 on auth failure:** Auth blocks MUST return a non-nil error with the correct HTTP status code embedded. The server handler decides the HTTP response.
- **Storing raw API keys anywhere:** The full key is returned ONCE at creation. Only `key_hash` (bcrypt) and `key_prefix` (first 8 chars) are stored.
- **Global JWKS fetch at startup:** If the JWKS endpoint is down at startup, the gateway should not crash. Use the cache's initial `Refresh()` call with a timeout, and continue if it fails (log warning, keys will be fetched on first request).
- **Blocking the pool for bcrypt:** bcrypt takes ~100ms at cost 12. Never run bcrypt inside a DB transaction or while holding a pool connection.
- **Per-route CORS via global middleware:** CORSBlock reads route-specific config from the request context (Lura EndpointConfig ExtraConfig). It is not a global chi middleware — it is a Block that applies per-request based on route config.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| JWKS fetch + parse + cache + refresh | Custom HTTP poller + JSON parser | lestrrat-go/jwx v2 jwk.Cache | Cache-Control header parsing, adaptive refresh intervals, concurrent-safe reads, error fallback — all handled |
| JWT signature verification | Custom RSA/EC verify | lestrrat-go/jwx v2 jwt.Parse | Handles RS256/ES256/HS256, alg mismatch detection, kid matching, claim validation |
| bcrypt timing-safe comparison | Custom constant-time compare | bcrypt.CompareHashAndPassword | bcrypt is inherently timing-safe by design; no need for subtle.ConstantTimeCompare |
| TTL cache with per-item expiry | sync.Map + goroutine cleanup | jellydator/ttlcache v3 | Generics-native, TTL per item, Start()/Stop() lifecycle, no custom goroutine management |
| CORS preflight handling | Manual OPTIONS routing + header logic | go-chi/cors (or rs/cors) | CORS rules are subtle (origin matching, Vary headers, credentialed requests); hand-rolled CORS is a common security bug source |
| TLS certificate loading + pool | Custom tls.Config builder | stdlib crypto/tls + x509 | stdlib is complete for mTLS; x509.NewCertPool() + AppendCertsFromPEM() is the standard pattern |

**Key insight:** JWT and CORS are the two areas where "simple-looking" custom implementations consistently introduce security vulnerabilities. Use proven libraries.

---

## Common Pitfalls

### Pitfall 1: alg:none Attack Not Explicitly Tested
**What goes wrong:** Developer assumes the library rejects alg:none. Library behavior changes in a version bump. Tokens with no signature validate successfully.
**Why it happens:** lestrrat-go/jwx v2 DOES reject alg:none when verification is enabled — but only if you call `jwt.Parse` with a key/keyset option. If you call `jwt.Parse(token)` with no key option, verification is skipped entirely.
**How to avoid:** Always pass `jwt.WithKeySet(keyset)` or `jwt.WithKey(alg, key)`. Add an explicit test case: craft an alg:none token, assert it returns an error.
**Warning signs:** Any JWT parse call that does not pass a key option.

### Pitfall 2: JWKS Cache Context Lifecycle
**What goes wrong:** `jwk.NewCache(ctx)` is created with a short-lived context (e.g., request context). When the context expires, the background refresh goroutine stops, and subsequent `cache.Get()` calls fail or return stale keys.
**Why it happens:** The context controls the background goroutine lifecycle. Using `context.Background()` or the server's root context is correct.
**How to avoid:** Pass the server's lifecycle context (the one cancelled on shutdown) to `jwk.NewCache`. Never pass a per-request context.
**Warning signs:** JWKS errors that correlate with request timeouts.

### Pitfall 3: bcrypt Cost and Latency at Scale
**What goes wrong:** At 10,000 RPS with cost=12 (~100ms bcrypt), a single uncached key validation becomes a severe bottleneck.
**Why it happens:** bcrypt is intentionally slow. The TTL cache is critical for performance.
**How to avoid:** Cache by `key_prefix`, return cached Consumer within TTL. Set default TTL to 60s (acceptable staleness for revocation). Benchmark: `BenchmarkAPIKeyValidation_CacheHit` and `BenchmarkAPIKeyValidation_CacheMiss`.
**Warning signs:** p99 latency spikes on routes with API key auth; cache hit ratio metrics.

### Pitfall 4: Block Returning Error Loses HTTP Status Code
**What goes wrong:** A Block returns `fmt.Errorf("unauthorized")`. The server handler catches it and calls `http.Error(w, err.Error(), http.StatusBadGateway)` — returning 502 instead of 401.
**Why it happens:** The current server.go error path uses a hardcoded 502 for all proxy errors.
**How to avoid:** Introduce a `ProblemError` type with a `StatusCode int` field. The server error handler checks `errors.As(err, &problemErr)` and writes the correct status code + `application/problem+json` body.
**Warning signs:** Auth failures returning 502 in tests.

### Pitfall 5: Lura ExtraConfig for Per-Route Auth Config
**What goes wrong:** Developer adds per-route auth config as a separate parallel struct in `domain.RouteConfig`, causing the config to diverge from Lura's extension model.
**Why it happens:** CLAUDE.md pitfall #3: "Lura config: extend via ExtraConfig map — NEVER create parallel config structs".
**How to avoid:** Per-route JWT/CORS config is stored in `RouteConfig.Config` JSON (already `json.RawMessage`). The JWTBlock reads `extraConfig["auth-jwt"]` from the deserialized config. The existing `RouteConfigDetail` struct gains optional fields for auth and CORS config.
**Warning signs:** New top-level fields added to `domain.RouteConfig` for per-block config.

### Pitfall 6: API Key Query Parameter Security
**What goes wrong:** API keys in query parameters appear in server access logs, proxy logs, and browser history. The CONTEXT.md notes this is deprecated in favor of header-only.
**Why it happens:** Convenience for clients that can't set headers.
**How to avoid:** Support query param in Phase 2 as specified, but strip it from logs and from the upstream-forwarded URL immediately. Log `X-API-Key: [REDACTED]` per security.md.
**Warning signs:** API keys visible in structured log output.

### Pitfall 7: mTLS Certificate Rotation Without Reload
**What goes wrong:** The gateway caches `tls.Certificate` at startup. When cert-manager rotates the certificate on disk, the gateway continues using the expired cert until restart.
**Why it happens:** `tls.LoadX509KeyPair()` at startup reads the file once.
**How to avoid:** Use `tls.Config.GetClientCertificate` callback (reads cert on demand per-connection) instead of pre-loading. This is the standard pattern for cert-manager integration.
**Warning signs:** TLS handshake failures after certificate rotation without gateway restart.

---

## Code Examples

### API Key Generation (crypto/rand)
```go
// Source: security.md rule — crypto/rand only
func generateAPIKey() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", fmt.Errorf("generating API key bytes: %w", err)
    }
    // Format: flex_<hex> — 5 + 64 chars = 69 chars total
    return "flex_" + hex.EncodeToString(b), nil
}

func hashAPIKey(key string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(key), 12)
    if err != nil {
        return "", fmt.Errorf("hashing API key: %w", err)
    }
    return string(hash), nil
}
```

### mTLS Transport with Cert Rotation Support
```go
// Source: crypto/tls stdlib — GetClientCertificate for hot rotation
func newMTLSTransport(cfg MTLSConfig) (*http.Transport, error) {
    caCert, err := os.ReadFile(cfg.CABundlePath)
    if err != nil {
        return nil, fmt.Errorf("reading CA bundle: %w", err)
    }
    rootCAs := x509.NewCertPool()
    if !rootCAs.AppendCertsFromPEM(caCert) {
        return nil, fmt.Errorf("parsing CA bundle: no valid certificates found")
    }

    tlsCfg := &tls.Config{
        MinVersion: tls.VersionTLS12, // security.md requirement
        RootCAs:    rootCAs,
        // GetClientCertificate re-reads cert on each connection — supports cert-manager rotation
        GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
            cert, err := tls.LoadX509KeyPair(cfg.CertPath, cfg.KeyPath)
            if err != nil {
                return nil, fmt.Errorf("loading client certificate: %w", err)
            }
            return &cert, nil
        },
    }

    return &http.Transport{TLSClientConfig: tlsCfg}, nil
}
```

### ProblemError for Correct HTTP Status Codes
```go
// internal/domain/errors.go addition (or internal/block/auth/errors.go)
type ProblemError struct {
    StatusCode int
    ErrorCode  string // machine-readable: "invalid_token", "missing_token", "disabled_key"
    Detail     string // human-readable: safe to return to client
}

func (e *ProblemError) Error() string {
    return fmt.Sprintf("HTTP %d: %s — %s", e.StatusCode, e.ErrorCode, e.Detail)
}

// server.go BuildHandler error path:
var probErr *domain.ProblemError
if errors.As(err, &probErr) {
    w.Header().Set("Content-Type", "application/problem+json")
    w.WriteHeader(probErr.StatusCode)
    json.NewEncoder(w).Encode(map[string]any{
        "type":   "https://flexgateway.io/errors/" + probErr.ErrorCode,
        "title":  http.StatusText(probErr.StatusCode),
        "status": probErr.StatusCode,
        "detail": probErr.Detail,
    })
    return
}
```

### Database Schema (Migrations 002 + 003)
```sql
-- 002_create_consumers.up.sql
CREATE TABLE consumers (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    metadata   JSONB DEFAULT '{}',
    is_active  BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_consumers_name ON consumers (name);
CREATE INDEX idx_consumers_active ON consumers (is_active) WHERE is_active = true;

CREATE TRIGGER trg_consumers_updated_at
    BEFORE UPDATE ON consumers
    FOR EACH ROW EXECUTE FUNCTION update_updated_at(); -- function exists from migration 001

-- 003_create_api_keys.up.sql
CREATE TABLE api_keys (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id         UUID NOT NULL REFERENCES consumers(id) ON DELETE CASCADE,
    key_hash            TEXT NOT NULL,             -- bcrypt(cost=12)
    key_prefix          TEXT NOT NULL,             -- first 8 chars of raw key (safe to display)
    is_active           BOOLEAN NOT NULL DEFAULT true,
    deprecated_at       TIMESTAMPTZ,               -- set during rotation grace period
    expires_at          TIMESTAMPTZ,               -- NULL = no expiry
    last_used_at        TIMESTAMPTZ,               -- updated on cache miss + successful auth
    rate_limit_override JSONB,                     -- NULL = use consumer default
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_api_keys_consumer ON api_keys (consumer_id);
CREATE INDEX idx_api_keys_prefix ON api_keys (key_prefix) WHERE is_active = true;
CREATE UNIQUE INDEX idx_api_keys_hash ON api_keys (key_hash);
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| dgrijalva/jwt-go | golang-jwt/jwt v5 OR lestrrat-go/jwx v2 | 2021 (dgrijalva abandoned) | Never use dgrijalva; both forks are maintained |
| fetch JWKS at startup | jwk.Cache with background refresh | lestrrat-go/jwx v2 (2022) | Handles key rotation without gateway restart |
| net/http global middleware for CORS | Per-route CORS via Block pattern | FlexGateway Phase 2 architecture | Enables per-route CORS config vs. global |
| tls.LoadX509KeyPair at startup | tls.Config.GetClientCertificate callback | Go 1.8+ | Supports cert-manager live rotation |
| golang-jwt/jwt v4 | golang-jwt/jwt v5 | 2023 | v5 adds ParseWithClaims signature changes; v4 is EOL |

**Deprecated/outdated:**
- `dgrijalva/jwt-go`: abandoned, CVEs, DO NOT USE
- `lestrrat-go/jwx` v1 (without `/v2`): superseded by v2 with breaking API improvements
- `InsecureSkipVerify: true`: never in production per security.md
- bcrypt cost < 12: below minimum per security.md

---

## Open Questions

1. **Per-route auth config lookup in Blocks**
   - What we know: RouteConfig.Config is `json.RawMessage`, currently parsed as `RouteConfigDetail` in server.go
   - What's unclear: Should JWTBlock/APIKeyBlock receive per-route config via context (set during routing) or should each block parse the EndpointConfig ExtraConfig? The Block interface only has `Name()` and `Middleware()` — there's no per-route context hook.
   - Recommendation: Extend `RouteConfigDetail` with optional `auth` and `cors` fields. During `BuildHandler`, inject a route-config context value (typed key) before calling `finalProxy`. Blocks read this from context. This avoids changing the Block interface.

2. **Concurrent JWT + API Key auth on same route**
   - What we know: CONTEXT.md says blocks are mutually exclusive per route ("some public, some require JWT")
   - What's unclear: Can a route accept EITHER JWT OR API key? If so, the block chain order matters — first block to authenticate wins, subsequent auth blocks skip.
   - Recommendation: Implement a short-circuit: if GetConsumer(ctx) is non-nil when a block runs, skip authentication (consumer already verified). This supports "try JWT, fall back to API key" chains.

3. **last_used_at update strategy**
   - What we know: The schema has `last_used_at TIMESTAMPTZ`; it should be updated on successful auth
   - What's unclear: Updating on every request adds a DB write to every authenticated request — this impacts the 10K RPS target (NFR-1)
   - Recommendation: Update `last_used_at` asynchronously on cache miss only (not on cache hit). This means last_used_at reflects last DB-validated use, not every request. Document this in the schema comment.

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 (already in go.mod) |
| Config file | None — `go test` flags in Makefile |
| Quick run command | `go test -race -count=1 ./internal/block/...` |
| Full suite command | `make test && make test-integration` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-2.1 | JWT RS256/ES256/HS256 validation | unit | `go test -race ./internal/block/auth/jwt/... -run TestJWTBlock` | Wave 0 |
| REQ-2.1 | alg:none rejection | unit | `go test -race ./internal/block/auth/jwt/... -run TestJWTBlock_AlgNone` | Wave 0 |
| REQ-2.1 | JWKS cache background refresh | unit | `go test -race ./internal/block/auth/jwt/... -run TestJWKSCache` | Wave 0 |
| REQ-2.1 | iss/aud allowlist enforcement | unit | `go test -race ./internal/block/auth/jwt/... -run TestJWTBlock_Claims` | Wave 0 |
| REQ-2.2 | API key header + query param lookup | unit | `go test -race ./internal/block/auth/apikey/... -run TestAPIKeyBlock` | Wave 0 |
| REQ-2.2 | bcrypt hash comparison | unit | `go test -race ./internal/block/auth/apikey/... -run TestAPIKeyBlock_Hash` | Wave 0 |
| REQ-2.2 | 401 invalid / 403 disabled | unit | `go test -race ./internal/block/auth/apikey/... -run TestAPIKeyBlock_Codes` | Wave 0 |
| REQ-2.3 | Key create/rotate/revoke lifecycle | integration | `go test -race -tags=integration ./internal/block/auth/apikey/...` | Wave 0 |
| REQ-2.3 | Consumer store CRUD | integration | `go test -race -tags=integration ./internal/config/...` | Wave 0 |
| REQ-2.4 | mTLS transport presents client cert | unit | `go test -race ./internal/block/mtls/... -run TestMTLSBlock` | Wave 0 |
| REQ-2.4 | TLS min version 1.2 enforced | unit | `go test -race ./internal/block/mtls/... -run TestMTLS_MinVersion` | Wave 0 |
| REQ-2.5 | CORS preflight returns correct headers | unit | `go test -race ./internal/block/cors/... -run TestCORSBlock` | Wave 0 |
| REQ-2.5 | CORS defaults to no origins | unit | `go test -race ./internal/block/cors/... -run TestCORSBlock_Default` | Wave 0 |
| REQ-2.6 | 413 on oversized body | unit | `go test -race ./internal/block/sizelimit/... -run TestSizeLimitBlock` | Wave 0 |
| REQ-2.6 | Content-Length pre-check | unit | `go test -race ./internal/block/sizelimit/... -run TestSizeLimitBlock_ContentLength` | Wave 0 |
| Fuzz | JWT token parser | fuzz | `go test -fuzz=FuzzJWTParse ./internal/block/auth/jwt/...` | Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -race -count=1 -short ./internal/block/...`
- **Per wave merge:** `make test` (unit) + `make test-integration`
- **Phase gate:** Full suite green + `make security` (govulncheck + gosec) before `/gsd:verify-work`

### Wave 0 Gaps
All test files are missing (block directories exist but are empty). Required before implementation:

- [ ] `internal/block/auth/jwt/jwt_test.go` — covers REQ-2.1
- [ ] `internal/block/auth/jwt/config.go` — JWTConfig struct
- [ ] `internal/block/auth/apikey/apikey_test.go` — covers REQ-2.2
- [ ] `internal/block/auth/apikey/config.go` — APIKeyConfig struct
- [ ] `internal/block/auth/context.go` — shared ConsumerKey + SetConsumer/GetConsumer
- [ ] `internal/block/cors/cors_test.go` — covers REQ-2.5
- [ ] `internal/block/sizelimit/sizelimit_test.go` — covers REQ-2.6
- [ ] `internal/block/mtls/mtls_test.go` — covers REQ-2.4
- [ ] `internal/config/migrations/002_create_consumers.up.sql` — consumer schema
- [ ] `internal/config/migrations/002_create_consumers.down.sql`
- [ ] `internal/config/migrations/003_create_api_keys.up.sql` — api_keys schema
- [ ] `internal/config/migrations/003_create_api_keys.down.sql`
- [ ] `internal/domain/consumer.go` — Consumer and APIKey domain types
- [ ] Framework install: lestrrat-go/jwx v2 + jellydator/ttlcache v3 + go-chi/cors

---

## Sources

### Primary (HIGH confidence)
- `pkg.go.dev/github.com/lestrrat-go/jwx/v2/jwk` — Cache, Register, Get, Refresh API signatures
- `github.com/lestrrat-go/jwx/blob/develop/v2/docs/01-jwt.md` — JWT parse/verify patterns, alg:none behavior
- `pkg.go.dev/golang.org/x/crypto/bcrypt` — GenerateFromPassword, CompareHashAndPassword signatures
- `pkg.go.dev/github.com/jellydator/ttlcache/v3` — Cache[K,V] API, WithTTL option, Start/Stop
- `pkg.go.dev/crypto/tls` — GetClientCertificate callback, TLS config fields
- Project: `internal/gateway/block.go` — Block interface (2 methods)
- Project: `internal/gateway/server.go` — how Middleware() is applied in BuildHandler
- Project: `.claude/rules/security.md` — bcrypt cost, alg:none, io.LimitReader, TLS MinVersion
- Project: `internal/domain/errors.go` — ErrUnauthorized, ErrForbidden already defined
- Project: `internal/testutil/postgres.go` — SetupTestDB pattern for integration tests

### Secondary (MEDIUM confidence)
- `github.com/go-chi/cors` — CORS middleware for chi router (verified as chi-native fork of rs/cors)
- `github.com/rs/cors` — base CORS library (verified active, well-maintained)
- WebSearch: lestrrat-go/jwx v2 alg:none automatic rejection when verification enabled
- WebSearch: sharded map vs sync.Map performance — sharded wins under high contention; ttlcache preferred for TTL semantics

### Tertiary (LOW confidence)
- WebSearch: mTLS GetClientCertificate for cert-manager rotation pattern — standard pattern documented in multiple sources but not verified against official Go docs for this specific use case

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — lestrrat-go/jwx v2 and ttlcache v3 verified via pkg.go.dev; bcrypt in go.mod already
- Architecture: HIGH — Block interface verified from source; Lura proxy.Middleware pattern verified from source
- Pitfalls: HIGH for items from security.md + CLAUDE.md; MEDIUM for mTLS cert rotation pattern
- Database schema: HIGH — mirrors CONTEXT.md schema exactly, extends migration 001 patterns

**Research date:** 2026-03-21
**Valid until:** 2026-06-21 (stable libraries; lestrrat-go/jwx v2 API is stable)
