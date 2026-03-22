// Package vault provides credential vaulting with envelope encryption.
// Secrets are encrypted at rest using AES-256-GCM; the plaintext never touches Postgres.
package vault

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// StoredSecret is the representation persisted in the backing store.
// EncryptedValue and Nonce are hex-encoded; the plaintext is never stored.
type StoredSecret struct {
	ID             uuid.UUID
	OrgID          uuid.UUID
	Name           string
	EncryptedValue string // hex-encoded AES-256-GCM ciphertext
	Nonce          string // hex-encoded 12-byte GCM nonce
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// VaultStore is the storage abstraction for encrypted secrets.
// Implementations must not store or log plaintext values.
type VaultStore interface {
	// Save persists a StoredSecret, overwriting if (org_id, name) already exists.
	Save(ctx context.Context, s StoredSecret) error

	// Load retrieves a StoredSecret by org and name.
	// Returns domain.ErrNotFound when the secret does not exist.
	Load(ctx context.Context, orgID uuid.UUID, name string) (StoredSecret, error)

	// Remove hard-deletes a secret by org and name.
	// Returns domain.ErrNotFound when the secret does not exist.
	Remove(ctx context.Context, orgID uuid.UUID, name string) error

	// ListNames returns the secret names for an org (no values).
	ListNames(ctx context.Context, orgID uuid.UUID) ([]string, error)
}
