# Phase 11: Security Foundation — Context

**Phase:** v07-11-security-foundation
**Milestone:** Apiloom v0.7.0
**Requirements:** SEC-01 through SEC-08
**Theme:** Zero Trust. Privacy by architecture, not by policy.

---

## What Exists (Do Not Rebuild)

### internal/audit/
- `immutable.go` — `ImmutableLogger.Append()` with SHA-256 hash chain, Postgres append-only trigger, transaction-serialized per-org chain. **Complete and correct.**
- `chain.go` — `VerifyChain()`, `VerifyFromDB()`, `ListImmutableAudit()` with cursor pagination. **Complete.**
- `agent_trail.go` — `AgentAuditLogger.RecordAgentAction()`, `ListAuditTrail()`. **Complete.**

### internal/security/
- `dlp.go` — `Scanner.MaskPII()` with 5 regex patterns (email, SSN, credit card, phone, IP). Strategy enum: Redact/Hash/PartialMask. Luhn validation for credit cards.
- `owasp.go` — `Checker.Check()` with injection, mass assignment, broken auth, SSRF detection.
- `secretscan.go` — `SecretScanner.Scan()` with known prefixes (AWS, GitHub, Stripe) + Shannon entropy.

### internal/block/security/
- `block.go` — `Block.Middleware()` wires OWASP + DLP + SecretScan into Lura proxy pipeline. Request masking + response masking. **Working end-to-end.**

### internal/controlplane/
- `security_handler.go` — `GET /security/status` stub with `SecurityStatusProvider` interface.

### Database
- Migration 022: `immutable_audit_log` table with append-only Postgres trigger (UPDATE/DELETE blocked at DB level).
- Migration 020: `agent_audit_log` table.

---

## What Is Missing (What This Phase Builds)

### SEC-01: WASM Sandbox (Wasmtime)
No WASM runtime exists. Plugins currently run as gRPC processes (full host access). Need:
- Wazero runtime (pure Go, CGO_ENABLED=0 compatible — Wasmtime requires CGO, use Wazero instead)
- `internal/plugin/wasm/` — sandbox host, capability model, fuel metering
- Plugin execution isolation: no host filesystem, no host memory, only declared HTTP endpoints

### SEC-02/03: DLP/PII + Data Masking Gaps
`internal/security/dlp.go` has 5 patterns. Missing:
- Per-consumer masking policy (stored in DB, loaded at runtime)
- Synthetic replacement strategy (faker-style values, not just redact/hash)
- `internal/security/masking/` — `PolicyEngine` with consumer-keyed policies
- Block integration: policy loaded from Postgres, applied per-consumer

### SEC-04/05: Credential Vaulting + Broker
No vault or credential broker exists. Need:
- `internal/vault/` — `SecretStore` backed by Postgres with AES-256-GCM envelope encryption
- Per-org encryption keys (derived, not stored raw)
- `internal/vault/broker.go` — `CredentialBroker` injects credentials into upstream requests; agents never see raw secrets
- Migration 026: `vault_secrets` table

### SEC-06/07: Audit Log Gaps
Hash chain and append-only storage exist. Missing:
- Config mutation interceptor that captures before/after diffs (SEC-07)
- Integration: control plane mutations must call `ImmutableLogger.Append()` with `ConfigMutation` action type and diff details
- The `immutable_audit_log` exists but control plane handlers do not write to it yet

### SEC-08: Audit Export
No export endpoint exists. Need:
- `GET /api/v1/audit/export?format=json|csv&from=...&to=...` — streaming export
- SIEM-compatible JSON (flat, time-ordered, all fields)
- CSV export with RFC 4180 quoting

---

## Key Decisions

| Decision | Rationale |
|----------|-----------|
| Wazero over Wasmtime | Wazero is pure Go (CGO_ENABLED=0 required for data plane). Wasmtime requires CGO. |
| Postgres envelope encryption for vault | No KMS dependency in MVP. Per-org key derived from master key + org_id via HKDF-SHA256. |
| AES-256-GCM for secret encryption | Standard, AEAD, nonce per-encryption (crypto/rand). |
| Config diff as JSONB in immutable_audit_log | Reuse existing table. `details` JSONB stores `{"before": {...}, "after": {...}}`. |
| Synthetic replacement via Go (not Python Presidio) | Presidio is Python, requires subprocess or sidecar. MVP uses Go-native patterns. Presidio integration deferred. |

---

## Architecture Constraints

- **CGO_ENABLED=0**: Wazero only. No Wasmtime, no wasmtime-go.
- **Fail closed**: Vault decrypt error -> 500, not pass-through. Auth check error -> 401, not allow.
- **crypto/rand everywhere**: Key generation, nonce generation, ID generation.
- **crypto/subtle.ConstantTimeCompare**: All secret comparisons.
- **Parameterized queries only**: No fmt.Sprintf for SQL.
- **No raw secrets in logs**: Redact last-4 only in any slog call.

---

## Dependency Map

```
Plan 01 (Wazero Sandbox)          — independent, Wave 1
Plan 02 (DLP Masking Policy)      — independent, Wave 1
Plan 03 (Credential Vault)        — independent, Wave 1
Plan 04 (Config Diff + Audit API) — depends on Plan 03 (vault injects audit actor), Wave 2
Plan 05 (Audit Export + SIEM)     — depends on Plan 04 (needs audit log populated), Wave 3
```

---

## Interface Contracts Executor Needs

### Existing ImmutableLogger (from internal/audit/immutable.go)
```go
type ImmutableAuditEntry struct {
    ID           uuid.UUID
    OrgID        uuid.UUID
    ActorType    ActorType  // "user" | "agent" | "system"
    ActorID      string
    Action       string
    ResourceType string
    ResourceID   string
    Details      json.RawMessage
    IP           string
    PrevHash     string
    CreatedAt    time.Time
}

func (l *ImmutableLogger) Append(ctx context.Context, entry ImmutableAuditEntry) (*ImmutableAuditEntry, error)
```

### Existing Scanner (from internal/security/dlp.go)
```go
type MaskStrategy int  // Redact=0, Hash=1, PartialMask=2

type Detection struct {
    Type   string
    Offset int
    Length int
}

func (s *Scanner) MaskPII(input []byte, strategy MaskStrategy) ([]byte, []Detection)
```

### Existing Block interface (from .claude/rules/gateway/lura-patterns.md)
```go
type Block interface {
    OnRequest(ctx context.Context, req *proxy.Request) (*proxy.Request, error)
    OnResponse(ctx context.Context, req *proxy.Request, resp *proxy.Response) (*proxy.Response, error)
    Name() string
    Version() string
    ConfigSchema() json.RawMessage
}
```

---

## Test Patterns (from .claude/rules/testing.md)

- TDD: failing test first, then implement
- Table-driven tests, `t.Parallel()` on all unit tests
- Integration tests: `//go:build integration` tag, shared testcontainer via `TestMain`
- `require.ErrorIs` for sentinel errors
- `crypto/rand` in test key generation — never `math/rand`
