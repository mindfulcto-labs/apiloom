---
phase: v07-11-security-foundation
plan: "04"
subsystem: vault
tags: [security, encryption, vault, credentials, aes-gcm, broker]
dependency_graph:
  requires:
    - internal/domain/errors.go (ErrNotFound sentinel)
    - golang.org/x/crypto/hkdf (key derivation)
    - github.com/luraproject/lura/v2/proxy (Request type for injection)
    - pgx/v5 (PostgresVaultStore)
  provides:
    - internal/vault.SecretService (Put/Get/Delete/ListSecretNames)
    - internal/vault.Crypto (EncryptForOrg/DecryptForOrg)
    - internal/vault.VaultStore interface
    - internal/vault.PostgresVaultStore (Postgres-backed implementation)
    - internal/vault.CredentialBroker (InjectCredentials — 4 injection types)
    - migration 027: vault_secrets table
  affects:
    - Any block or service that needs to inject upstream credentials (references CredentialBroker)
    - Control plane handlers that manage secrets (references SecretService via PostgresVaultStore)
tech_stack:
  added:
    - golang.org/x/crypto/hkdf (HKDF-SHA256 key derivation — already in go.sum as indirect)
  patterns:
    - AES-256-GCM authenticated encryption with per-encryption nonce
    - HKDF-SHA256 per-org key derivation (master key + org_id as info, no stored salt)
    - VaultStore interface for storage abstraction (mock in unit tests, Postgres in production)
    - Deferred ZeroBytes() on plaintext after injection (best-effort zeroing)
key_files:
  created:
    - internal/vault/vault.go
    - internal/vault/vault_test.go
    - internal/vault/store.go
    - internal/vault/store_test.go
    - internal/vault/postgres_store.go
    - internal/vault/broker.go
    - internal/vault/broker_test.go
    - internal/config/migrations/027_create_vault_secrets.up.sql
    - internal/config/migrations/027_create_vault_secrets.down.sql
  modified: []
decisions:
  - "VaultStore interface defined in consumer package (vault) — not in provider; allows mock in unit tests without testcontainers"
  - "Crypto struct exposes EncryptForOrg/DecryptForOrg publicly to enable round-trip tests without a VaultStore; SecretService wraps Crypto + VaultStore"
  - "proxy.Request.Headers is map[string][]string (not http.Header) — setHeader helper normalizes single-value injection"
  - "InjectionTypeQuery modifies req.URL.RawQuery directly via url.Values round-trip"
  - "Migration 027 uses UNIQUE(org_id, name) and ON CONFLICT DO UPDATE in PostgresVaultStore.Save for upsert semantics"
metrics:
  duration: "~4 minutes"
  completed_date: "2026-03-22"
  tasks_completed: 2
  tasks_total: 2
  files_created: 9
  files_modified: 0
---

# Phase v07-11 Plan 04: Credential Vault + CredentialBroker Summary

AES-256-GCM envelope encryption vault with per-org HKDF-SHA256 key derivation and a credential broker that injects decrypted secrets into upstream proxy requests across four injection types (bearer/basic/raw/query), ensuring agents and callers never receive raw secret values.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | SecretStore with AES-256-GCM envelope encryption | 2ab14f7 | vault.go, store.go, postgres_store.go, migration 027 |
| 2 | CredentialBroker — inject secrets into upstream requests | 498c1c0 | broker.go, broker_test.go |

## What Was Built

### SecretStore (internal/vault/vault.go + store.go)

**Crypto** — key derivation and cipher operations:
- `NewSecretStore(masterKey []byte, pool)` — validates 32-byte key, returns `*Crypto`
- `EncryptForOrg(orgID, plaintext)` — HKDF-SHA256 key derivation + AES-256-GCM + `crypto/rand` nonce
- `DecryptForOrg(orgID, ciphertext, nonce)` — inverse, returns error on tampered ciphertext

**VaultStore interface** (store.go):
- `Save`, `Load`, `Remove`, `ListNames` — storage abstraction
- `PostgresVaultStore` (postgres_store.go) — production implementation with 5s query timeouts, parameterized queries, ON CONFLICT DO UPDATE upsert

**SecretService** (vault.go):
- `NewSecretStoreWithVaultStore(crypto, store)` — wires Crypto + VaultStore
- `Put(ctx, orgID, name, plaintext)` — encrypts, stores, returns `*Secret` (no plaintext in return value)
- `Get(ctx, orgID, name)` — loads, decrypts, returns `[]byte`; caller responsible for zeroing
- `Delete(ctx, orgID, name)` — hard delete; returns `domain.ErrNotFound` if missing
- `ListSecretNames(ctx, orgID)` — names only, no values

**Migration 027**: `vault_secrets` table with `encrypted_value` (hex ciphertext) and `nonce` (hex) columns, `UNIQUE(org_id, name)`, `idx_vault_secrets_org` composite index.

### CredentialBroker (internal/vault/broker.go)

- `NewCredentialBroker(store *SecretService)` — constructor
- `InjectCredentials(ctx, orgID, req, secretName, headerOrParamName, injType)` — decrypts secret and injects per `InjectionType`:
  - `bearer`: `req.Headers[name] = ["Bearer {secret}"]`
  - `basic`: `req.Headers[name] = ["Basic {base64(secret)}"]`
  - `raw`: `req.Headers[name] = ["{secret}"]`
  - `query`: appends `name={secret}` to `req.URL.RawQuery`
- `ZeroBytes(plaintext)` called via `defer` immediately after injection
- `ListSecretNames(ctx, orgID)` — delegates to SecretService

## Invariants Verified

- Plaintext never stored in Postgres — only hex-encoded ciphertext + nonce
- `Secret` struct returned by `Put` has `Plaintext` field always empty
- `domain.ErrNotFound` returned (not `nil, nil`) for missing secrets
- Every `slog.*` call logs only: `secret_name`, `org_id`, `operation`, `header_or_param`, `injection_type`
- `NewSecretStore` rejects keys != 32 bytes
- Each encryption produces a unique nonce (verified in `TestSecretStore_DifferentNoncePerEncryption`)
- Tampered ciphertext returns error (not panic): `TestSecretStore_EncryptDecrypt_TamperedCiphertext`

## Deviations from Plan

None — plan executed exactly as written.

The only implementation detail clarified during execution: `proxy.Request.Headers` is `map[string][]string` (not `http.Header`), so a `setHeader` helper normalizes single-value assignment. This matched the interface contract in the plan exactly; no behavioral change.

## Self-Check: PASSED
