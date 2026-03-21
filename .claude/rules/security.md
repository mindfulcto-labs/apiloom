---
description: Security rules for FlexGateway - an API gateway handling auth, secrets, and LLM proxy
globs: ["**/*.go"]
---

# Security

## Cryptographic Safety
- NEVER use `math/rand` for anything security-related. Use `crypto/rand`.
- NEVER use `==` or `bytes.Equal` for secret comparison. Use `crypto/subtle.ConstantTimeCompare`.
- NEVER implement custom cryptography. Use Go's `crypto/*` packages.
- Every `tls.Config` MUST set `MinVersion: tls.VersionTLS12`.
- `InsecureSkipVerify: true` is NEVER allowed in production code paths.

## Input Validation
- ALL external input (headers, query params, path segments, bodies, gRPC metadata) is untrusted.
- Validate at the boundary (handler layer), not deep in the stack.
- Use allowlists, not denylists.
- Set maximum lengths on all string inputs.
- Wrap all untrusted body reads: `io.LimitReader(r.Body, maxBytes)`. Never bare `io.ReadAll`.
- Validate numeric inputs for overflow (rate limit of MaxInt64 = no limit).

## Output Safety
- Never include raw user input in error messages or logs without sanitization.
- Never forward raw LLM provider error bodies to callers.
- Strip sensitive headers (Authorization, Cookie, X-API-Key) before logging.
- Redact API keys: show only last 4 characters in logs and responses.
- Never include stack traces, file paths, or internal state in external error responses.

## SQL Safety
- ALL queries use parameterized placeholders ($1, $2). ZERO EXCEPTIONS.
- Never use `fmt.Sprintf` or string concatenation to build SQL.

## JWT Validation
- MUST reject tokens with `alg: none`.
- MUST validate `alg` header matches expected algorithm for the route.
- MUST validate `iss` and `aud` claims against configured allowlists.
- JWKS cache: TTL with background refresh. On unknown kid: one immediate refresh, rate-limited.

## SSRF Prevention
- Block private IP ranges for upstream/provider URLs: 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, fd00::/8
- Block cloud metadata endpoints: 169.254.169.254, metadata.google.internal
- Upstream URL validation against configurable deny list.

## CORS
- Defaults to NO origins allowed. `AllowAllOrigins` is never acceptable in production.
- Explicit opt-in required per route.

## Rate Limiting
- Client identification uses connecting IP by default.
- `X-Forwarded-For` trusted only from configured proxy addresses with explicit hop count.

## Secrets
- API key hashing: bcrypt with cost >= 12. Never MD5, SHA1, SHA256 for hashing secrets.
- Provider API keys: never in logs, error responses, or metric labels.
- Config payload signing: Ed25519 asymmetric (control plane private key, data plane public key).
- All HTTP server timeouts explicit: ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout.

## Fail-Closed
- Security components MUST fail closed.
- If auth cannot verify: deny the request (401).
- If rate limiter cannot check: deny the request (429).
- Fail-open is a security vulnerability. Never default to allow on error.

## Token Budgets
- Pessimistic reservation: deduct estimated tokens pre-request, refund delta post-response.
- Stream interruption: count tokens received + configurable penalty.
- Per-request cost ceiling to prevent denial-of-wallet attacks.
