# Phase 12: Zero Trust Infrastructure — Context

**Phase:** v07-12-zero-trust-infra
**Milestone:** v0.7.0 — The Intelligent API Operating System
**Traceability:** SEC-09, SEC-10, SEC-11, SEC-12

---

## What This Phase Builds

Four independent security infrastructure capabilities that underpin the entire Zero Trust posture of Apiloom:

1. **SEC-09 — Internal mTLS transport** between control plane and data plane. The control plane already has TLS serving support and the existing `internal/block/mtls` handles upstream mTLS. This phase adds a dedicated `internal/transport` package that the data plane config-watcher client uses to make mTLS-authenticated calls back to the control plane. SPIFFE ID validation is scaffolded (SPIFFE URI SANs in the TLS peer certificate are verified) but SPIRE issuance is not required — a cert-manager or self-signed CA workflow is enough for v0.7.

2. **SEC-10 — Per-request authorization** replaces the current `OrgContextMiddleware` header-only trust. Every control plane mutation (`POST`, `PUT`, `PATCH`, `DELETE`) is checked against an OpenFGA `Check` call (or a local policy evaluator stub when OpenFGA is not configured). The result is stored in request context and the handler enforces it — no session cookie, no caching across requests.

3. **SEC-11 — Outbound exfiltration detection**. The existing `internal/security` package has `Scanner` (PII) and `SecretScanner` (API keys, tokens, high-entropy strings). This phase wires those into an `ExfiltrationBlock` that inspects outbound response bodies before they leave the gateway. Configurable action: `log`, `block`, or `redact`. Operates on the data plane proxy response path.

4. **SEC-12 — Envelope encryption at rest for all org secrets**. The `internal/crypto` package already provides `EnvelopeEncryptor`, `KEKProvider`, and `LocalKEKProvider`. This phase introduces a per-org KEK registry (Postgres-backed, one encrypted master key row per org), a `SecretsStore` that wraps every secret write with encrypt and every read with decrypt, and a migration that adds the `org_kek` table plus alters sensitive columns to store encrypted blobs.

---

## Locked Decisions

| Decision | Rationale |
|----------|-----------|
| `crypto/tls` only, `MinVersion: tls.VersionTLS12` | Per security.md. No third-party TLS libs. |
| SPIFFE URI SAN validation — scaffolded, not SPIRE-provisioned | SPIRE integration is v0.8.0. Cert must carry SPIFFE URI in SAN; validation logic is real. |
| OpenFGA `Check` for per-request authz | OpenFGA is in the project tech stack (Apache 2.0, CNCF). Stub when not configured, real when it is. |
| `internal/crypto.EnvelopeEncryptor` + `LocalKEKProvider` | Already implemented. Per-org means one KEK row per org. KMS delegation via `KEKProvider` interface is the escape hatch. |
| `internal/security.Scanner` + `SecretScanner` for exfiltration | Reuse existing scanners. ExfiltrationBlock is a new Block wrapping them. |
| Fail-closed on all security checks | Per security.md: auth fail = 401, rate-limit fail = 429. Authz fail = 403. |
| `pgx/v5` directly, parameterized queries | Per database.md. No `fmt.Sprintf` in SQL. |
| TDD mandatory | Per CLAUDE.md and testing.md. Failing test first, always. |

---

## Deferred Ideas (DO NOT implement in this phase)

- SPIRE workload attestation and SVID issuance (v0.8.0)
- Hardware KMS integration (AWS KMS, GCP KMS) — `KEKProvider` interface is the hook but only `LocalKEKProvider` ships in v0.7
- Full OpenFGA model definition and role hierarchy (separate platform-authz phase)
- PII masking of request bodies (Phase 11 SEC-02/03)
- Audit log export / SIEM integration (Phase 11 SEC-08)
- UI pages for security posture dashboard

---

## Relevant Existing Code

### `internal/crypto/` — Envelope encryption (complete, tested)

```go
// KEKProvider — implement this interface for any KMS backend
type KEKProvider interface {
    WrapKey(dek []byte) ([]byte, error)
    UnwrapKey(wrapped []byte) ([]byte, error)
}

// EnvelopeEncryptor — encrypt/decrypt using AES-256-GCM + wrapped DEK
type EnvelopeEncryptor struct { ... }
func NewEnvelopeEncryptor(provider KEKProvider) *EnvelopeEncryptor
func (e *EnvelopeEncryptor) Encrypt(plaintext []byte) (*EncryptedBlob, error)
func (e *EnvelopeEncryptor) Decrypt(blob *EncryptedBlob) ([]byte, error)

// EncryptedBlob — JSON-serializable storage format
type EncryptedBlob struct {
    WrappedDEK []byte `json:"wrapped_dek"`
    Nonce      []byte `json:"nonce"`
    Ciphertext []byte `json:"ciphertext"`
    KeyID      string `json:"key_id"`
}

// LocalKEKProvider — AES-256-GCM wrapping of DEKs using a local 32-byte master key
// Production: swap for AWS KMS, GCP KMS, or Vault via KEKProvider interface
func NewLocalKEKProvider(kek []byte) *LocalKEKProvider
```

### `internal/security/` — Scanning (complete, tested)

```go
// Scanner — PII detection and masking (email, SSN, credit_card, phone, IP)
type Scanner struct { ... }
func NewScanner() *Scanner
func (s *Scanner) MaskPII(input []byte, strategy MaskStrategy) ([]byte, []Detection)

type MaskStrategy int  // Redact | Hash | PartialMask
type Detection struct { Type string; Offset int; Length int }

// SecretScanner — API key / token / high-entropy detection
type SecretScanner struct { ... }
func NewSecretScanner() *SecretScanner
func (s *SecretScanner) Scan(input string) []SecretFinding

type SecretFinding struct { Type string; Offset int; Redacted string }
// Detects: aws_access_key (AKIA...), github_token (ghp_...), stripe_key (sk/pk_live_...)
// Plus high-entropy strings ≥ 40 chars with Shannon entropy ≥ 4.5
```

### `internal/block/mtls/` — Upstream mTLS block (complete, tested)

```go
// MTLSBlock — Lura proxy middleware that injects tls.Config into request context
// for downstream HTTP transport use.
type MTLSConfig struct {
    CertFile           string   // client cert PEM path
    KeyFile            string   // client key PEM path
    CAFile             string   // CA bundle PEM path (optional)
    MinTLSVersion      uint16   // must be >= tls.VersionTLS12
    CipherSuites       []uint16 // optional; Go defaults if empty
    InsecureSkipVerify bool     // NEVER true in production
}
func NewMTLSBlock(cfg MTLSConfig) (*MTLSBlock, error)
func (b *MTLSBlock) TLSConfig() *tls.Config
```

### `internal/controlplane/server.go` — Auth middleware pattern

```go
// OrgContextMiddleware — current header-only trust (being replaced by SEC-10)
// Phase 12 adds PerRequestAuthzMiddleware that calls OpenFGA Check after org extraction.
func OrgContextMiddleware(next http.Handler) http.Handler { ... }
```

### `internal/config/` — Config store and context

```go
// ContextWithOrg / OrgFromContext
func ContextWithOrg(ctx context.Context, orgID uuid.UUID) context.Context
func OrgFromContext(ctx context.Context) (uuid.UUID, bool)
```

### `internal/domain/errors.go`

```go
var (
    ErrForbidden      = errors.New("forbidden")   // use for authz failures
    ErrUnauthorized   = errors.New("unauthorized") // use for authn failures
    ErrNotFound       = errors.New("not found")
)
```

---

## Migration Baseline

Latest migration: `025_seed_demo_data.up.sql`

New migrations for this phase:
- `026_create_org_kek.up.sql` / `.down.sql` — per-org KEK table
- `027_encrypt_secrets_columns.up.sql` / `.down.sql` — encrypt api_key_hash, provider_api_key, plugin secrets columns to jsonb blobs

---

## Wave Structure

All four requirements are independent — no cross-dependency. Each can execute in parallel (Wave 1).

| Plan | Requirement | Files Owned |
|------|-------------|-------------|
| v07-12-01 | SEC-09: Internal mTLS transport | `internal/transport/`, config updates |
| v07-12-02 | SEC-10: Per-request authz | `internal/authz/`, `internal/controlplane/authz_middleware.go` |
| v07-12-03 | SEC-11: Exfiltration detection block | `internal/block/exfiltration/` |
| v07-12-04 | SEC-12: Envelope encryption at rest | `internal/crypto/org_kek.go`, `internal/crypto/secrets_store.go`, migrations |

---

## Acceptance Gate (All Plans)

Before any plan is marked done:
1. `make build` passes (`CGO_ENABLED=0`)
2. `make test` passes with `-race`
3. `golangci-lint run ./...` passes (do not modify `.golangci.yml`)
4. Coverage ≥ 90% on security-path code (`internal/authz/`, `internal/block/exfiltration/`, `internal/crypto/`)
