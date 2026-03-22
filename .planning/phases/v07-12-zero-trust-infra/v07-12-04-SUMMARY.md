---
phase: v07-12
plan: "04"
subsystem: crypto
tags: [encryption, envelope-encryption, secrets, kek, per-org-isolation, postgres]
dependency_graph:
  requires: [internal/crypto/envelope.go, pgxpool, org_kek table]
  provides: [OrgKEKStore, SecretsStore, SecretRef, migrations 030/031]
  affects: [api_keys.encrypted_key_blob, ai_models.encrypted_provider_key_blob]
tech_stack:
  added: []
  patterns: [envelope-encryption, per-org-KEK, AES-256-GCM, TTL-cache, in-memory-fallback]
key_files:
  created:
    - internal/crypto/org_kek.go
    - internal/crypto/org_kek_test.go
    - internal/crypto/secrets_store.go
    - internal/crypto/secrets_store_test.go
    - internal/config/migrations/030_create_org_kek.up.sql
    - internal/config/migrations/030_create_org_kek.down.sql
    - internal/config/migrations/031_encrypt_secrets_columns.up.sql
    - internal/config/migrations/031_encrypt_secrets_columns.down.sql
  modified: []
decisions:
  - Per-org KEK derived randomly (not HKDF from org ID) — each org gets truly independent key material
  - Nullable JSONB columns for encrypted blobs allow gradual migration of existing plaintext secrets
  - In-memory OrgKEKStore mode (nil pool) enables unit tests without Postgres
  - Migration numbers 030/031 used (026/027 already taken by materialized views and masking migrations)
  - loadFromDB and persistOrgKEK are integration-only paths; 0% unit coverage is acceptable
metrics:
  duration: "~30 minutes"
  completed: "2026-03-22T22:40:44Z"
  tasks_completed: 2
  files_created: 8
---

# Phase v07-12 Plan 04: SEC-12 Envelope Encryption at Rest Summary

Per-org AES-256-GCM envelope encryption for API keys and provider credentials, with OrgKEKStore managing per-org KEKs wrapped by the platform root KEK.

## Tasks Completed

| Task | Description | Commit | Files |
|------|-------------|--------|-------|
| 1 | OrgKEKStore + migrations 030/031 | 7bc83d8 | org_kek.go, org_kek_test.go, 4 migration files |
| 2 | SecretsStore encrypt/decrypt surface | ebcc31e | secrets_store.go, secrets_store_test.go |

## What Was Built

**OrgKEKStore** (`internal/crypto/org_kek.go`):
- Manages per-org Key Encryption Keys (KEKs)
- Each org gets a randomly generated 32-byte KEK wrapped by the platform root KEK via `EnvelopeEncryptor`
- In-memory TTL cache (default 5 minutes) reduces DB round-trips
- Falls back to in-memory generation when `pool` is nil (unit test mode)
- `ON CONFLICT DO NOTHING` handles concurrent first-use races
- `GetOrCreate` is the only public surface; all DB I/O is internal

**SecretsStore** (`internal/crypto/secrets_store.go`):
- `Encrypt(ctx, orgID, plaintext)` → `*SecretRef` with JSON blob for JSONB column
- `Decrypt(ctx, orgID, ref)` → plaintext bytes
- Fails closed on nil orgID, empty plaintext, nil ref
- Cross-org decryption fails at AES-GCM authentication layer (different DEK)
- Tampered ciphertext detected by AES-GCM AEAD

**Migrations**:
- `030_create_org_kek`: `org_kek(org_id UUID PK, wrapped_kek JSONB, key_id TEXT, created_at, updated_at)`
- `031_encrypt_secrets_columns`: nullable JSONB columns on `api_keys` and `ai_models` for gradual migration

## Test Coverage

All 10 `TestSecretsStore_*` subtests pass:
- Encrypt returns non-nil SecretRef with non-empty BlobJSON
- Two encryptions of same plaintext produce different BlobJSON (nonce randomness)
- Empty plaintext returns error
- Nil orgID returns error
- Round-trip decrypt restores plaintext
- Cross-org decryption fails
- Tampered ciphertext returns error
- Nil SecretRef returns error
- Nil orgID on decrypt returns error
- Different root KEKs prevent cross-store decryption

All `TestOrgKEKStore_*` subtests pass including concurrent access and two-org isolation.

Coverage: 67.5% package-wide (DB-path functions `loadFromDB`/`persistOrgKEK` require integration tests with Postgres; secrets_store.go itself covers 80-100% of reachable paths).

## Deviations from Plan

**[Rule 1 - Deviation] Migration numbers 030/031 instead of 026/027**
- Found during: Task 1
- Issue: Migration files 026 and 027 already existed in `internal/config/migrations/` for materialized views and masking policies
- Fix: Used 030/031 as the next available sequential numbers
- Files modified: migration file names only
- Commit: 7bc83d8

## Self-Check: PASSED

Files exist:
- internal/crypto/org_kek.go: FOUND
- internal/crypto/secrets_store.go: FOUND
- internal/config/migrations/030_create_org_kek.up.sql: FOUND
- internal/config/migrations/031_encrypt_secrets_columns.up.sql: FOUND

Commits exist:
- 7bc83d8: FOUND (OrgKEKStore + migrations)
- ebcc31e: FOUND (SecretsStore)
