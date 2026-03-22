package crypto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ErrInvalidSecretInput is returned when Encrypt or Decrypt receives invalid input.
var ErrInvalidSecretInput = errors.New("invalid secret input")

// SecretRef is a handle to an envelope-encrypted secret stored in Postgres.
// BlobJSON is the JSON-marshaled EncryptedBlob, suitable for a JSONB column.
type SecretRef struct {
	OrgID    uuid.UUID
	BlobJSON []byte // JSON-marshaled EncryptedBlob for storage in a JSONB column
}

// SecretsStore provides encrypt-on-write, decrypt-on-read for tenant secrets.
// It uses OrgKEKStore to obtain a per-org KEK and EnvelopeEncryptor for
// AES-256-GCM envelope encryption of each secret value.
type SecretsStore struct {
	kekStore *OrgKEKStore
}

// NewSecretsStore creates a SecretsStore backed by the given OrgKEKStore.
func NewSecretsStore(kekStore *OrgKEKStore) *SecretsStore {
	return &SecretsStore{kekStore: kekStore}
}

// Encrypt encrypts plaintext for the given org, returning a SecretRef whose
// BlobJSON can be stored in a Postgres JSONB column. Returns an error if
// orgID is nil, plaintext is empty, or any cryptographic operation fails.
func (s *SecretsStore) Encrypt(ctx context.Context, orgID uuid.UUID, plaintext []byte) (*SecretRef, error) {
	if orgID == uuid.Nil {
		return nil, fmt.Errorf("encrypting secret: orgID must not be nil: %w", ErrInvalidSecretInput)
	}
	if len(plaintext) == 0 {
		return nil, fmt.Errorf("encrypting secret: plaintext must not be empty: %w", ErrInvalidSecretInput)
	}

	provider, err := s.kekStore.GetOrCreate(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("encrypting secret for org %s: getting org KEK: %w", orgID, err)
	}

	enc := NewEnvelopeEncryptor(provider)
	blob, err := enc.Encrypt(plaintext)
	if err != nil {
		return nil, fmt.Errorf("encrypting secret for org %s: %w", orgID, err)
	}

	blobJSON, err := json.Marshal(blob)
	if err != nil {
		return nil, fmt.Errorf("encrypting secret for org %s: marshaling blob: %w", orgID, err)
	}

	return &SecretRef{
		OrgID:    orgID,
		BlobJSON: blobJSON,
	}, nil
}

// Decrypt decrypts a SecretRef for the given org and returns the original
// plaintext. Returns an error if ref is nil, orgID is nil, orgID does not
// match the ref's org, or the ciphertext has been tampered with.
func (s *SecretsStore) Decrypt(ctx context.Context, orgID uuid.UUID, ref *SecretRef) ([]byte, error) {
	if ref == nil {
		return nil, fmt.Errorf("decrypting secret: ref must not be nil: %w", ErrInvalidSecretInput)
	}
	if orgID == uuid.Nil {
		return nil, fmt.Errorf("decrypting secret: orgID must not be nil: %w", ErrInvalidSecretInput)
	}

	provider, err := s.kekStore.GetOrCreate(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("decrypting secret for org %s: getting org KEK: %w", orgID, err)
	}

	var blob EncryptedBlob
	if err := json.Unmarshal(ref.BlobJSON, &blob); err != nil {
		return nil, fmt.Errorf("decrypting secret for org %s: unmarshaling blob: %w", orgID, err)
	}

	enc := NewEnvelopeEncryptor(provider)
	plaintext, err := enc.Decrypt(&blob)
	if err != nil {
		return nil, fmt.Errorf("decrypting secret for org %s: %w", orgID, err)
	}

	return plaintext, nil
}
