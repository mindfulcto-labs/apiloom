package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/hkdf"

	"github.com/flexgateway/flexgateway/internal/domain"
)

const (
	masterKeyLen  = 32
	nonceLen      = 12
	hkdfInfo      = "apiloom-vault-v1"
	derivedKeyLen = 32
)

// Secret is the metadata returned after storing a secret.
// The Plaintext field is always empty — callers never receive raw secret values.
type Secret struct {
	ID        uuid.UUID
	OrgID     uuid.UUID
	Name      string
	CreatedAt time.Time
	// Plaintext is intentionally omitted from all code paths.
	// It is declared here only so tests can assert it remains empty.
	Plaintext []byte `json:"-"`
}

// Crypto handles key derivation and symmetric encryption/decryption.
// It is a lightweight, pool-friendly value: hold as pointer only when necessary.
type Crypto struct {
	masterKey []byte
}

// NewSecretStore constructs a Crypto instance bound to masterKey.
// masterKey must be exactly 32 bytes (AES-256).
// pool is accepted for API compatibility with NewSecretStoreWithVaultStore but is not
// used directly — use PostgresVaultStore when Postgres persistence is required.
func NewSecretStore(masterKey []byte, pool interface{}) (*Crypto, error) {
	if len(masterKey) != masterKeyLen {
		return nil, fmt.Errorf("vault: master key must be exactly %d bytes, got %d", masterKeyLen, len(masterKey))
	}
	return &Crypto{masterKey: masterKey}, nil
}

// deriveKey returns a 32-byte AES key derived from the master key and orgID
// using HKDF-SHA256. The orgID bytes provide per-org isolation without a stored salt.
func (c *Crypto) deriveKey(orgID uuid.UUID) ([]byte, error) {
	r := hkdf.New(sha256.New, c.masterKey, orgID[:], []byte(hkdfInfo))
	key := make([]byte, derivedKeyLen)
	if _, err := io.ReadFull(r, key); err != nil {
		return nil, fmt.Errorf("vault: key derivation failed: %w", err)
	}
	return key, nil
}

// EncryptForOrg encrypts plaintext for orgID using AES-256-GCM.
// Returns (ciphertext, nonce, error). Both ciphertext and nonce are raw bytes;
// callers that persist to Postgres should hex-encode them.
func (c *Crypto) EncryptForOrg(orgID uuid.UUID, plaintext []byte) ([]byte, []byte, error) {
	key, err := c.deriveKey(orgID)
	if err != nil {
		return nil, nil, err
	}
	return encrypt(key, plaintext)
}

// DecryptForOrg decrypts ciphertext encrypted for orgID.
func (c *Crypto) DecryptForOrg(orgID uuid.UUID, ciphertext, nonce []byte) ([]byte, error) {
	key, err := c.deriveKey(orgID)
	if err != nil {
		return nil, err
	}
	return decrypt(key, ciphertext, nonce)
}

// encrypt performs AES-256-GCM authenticated encryption.
// A 12-byte nonce is generated via crypto/rand per call, ensuring unique ciphertexts.
func encrypt(key, plaintext []byte) (ciphertext, nonce []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, fmt.Errorf("vault: creating cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("vault: creating GCM: %w", err)
	}
	nonce = make([]byte, nonceLen)
	if _, err = rand.Read(nonce); err != nil {
		return nil, nil, fmt.Errorf("vault: generating nonce: %w", err)
	}
	ciphertext = gcm.Seal(nil, nonce, plaintext, nil)
	return ciphertext, nonce, nil
}

// decrypt performs AES-256-GCM authenticated decryption.
// Returns an error if the ciphertext has been tampered with.
func decrypt(key, ciphertext, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("vault: creating cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("vault: creating GCM: %w", err)
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("vault: decryption failed (ciphertext may be tampered): %w", err)
	}
	return plaintext, nil
}

// SecretService combines Crypto with a VaultStore to provide the full Put/Get/Delete API.
type SecretService struct {
	crypto *Crypto
	store  VaultStore
}

// NewSecretStoreWithVaultStore returns a SecretService wiring the crypto engine
// with the provided storage backend. Use this for unit tests (mock store) and
// production code (PostgresVaultStore).
func NewSecretStoreWithVaultStore(c *Crypto, store VaultStore) *SecretService {
	return &SecretService{crypto: c, store: store}
}

// Put encrypts plaintext and persists it under (orgID, name).
// The returned Secret contains only metadata — the plaintext is never returned.
func (s *SecretService) Put(ctx context.Context, orgID uuid.UUID, name string, plaintext []byte) (*Secret, error) {
	ciphertext, nonce, err := s.crypto.EncryptForOrg(orgID, plaintext)
	if err != nil {
		return nil, fmt.Errorf("vault: encrypting secret %q for org %s: %w", name, orgID, err)
	}

	id := uuid.New()
	now := time.Now().UTC()
	stored := StoredSecret{
		ID:             id,
		OrgID:          orgID,
		Name:           name,
		EncryptedValue: hex.EncodeToString(ciphertext),
		Nonce:          hex.EncodeToString(nonce),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.store.Save(ctx, stored); err != nil {
		return nil, fmt.Errorf("vault: saving secret %q for org %s: %w", name, orgID, err)
	}

	// Log only metadata — never the secret value.
	slog.InfoContext(ctx, "vault: secret stored",
		slog.String("secret_name", name),
		slog.String("org_id", orgID.String()),
		slog.String("operation", "put"),
	)

	return &Secret{
		ID:        id,
		OrgID:     orgID,
		Name:      name,
		CreatedAt: now,
		// Plaintext intentionally omitted.
	}, nil
}

// Get retrieves and decrypts a secret by (orgID, name).
// Returns domain.ErrNotFound if the secret does not exist.
// The caller is responsible for zeroing the returned slice after use.
func (s *SecretService) Get(ctx context.Context, orgID uuid.UUID, name string) ([]byte, error) {
	stored, err := s.store.Load(ctx, orgID, name)
	if err != nil {
		return nil, fmt.Errorf("vault: loading secret %q for org %s: %w", name, orgID, err)
	}

	ciphertext, err := hex.DecodeString(stored.EncryptedValue)
	if err != nil {
		return nil, fmt.Errorf("vault: decoding ciphertext for secret %q: %w", name, err)
	}
	nonce, err := hex.DecodeString(stored.Nonce)
	if err != nil {
		return nil, fmt.Errorf("vault: decoding nonce for secret %q: %w", name, err)
	}

	plaintext, err := s.crypto.DecryptForOrg(orgID, ciphertext, nonce)
	if err != nil {
		return nil, fmt.Errorf("vault: decrypting secret %q for org %s: %w", name, orgID, err)
	}

	// Log only metadata — never the plaintext value.
	slog.InfoContext(ctx, "vault: secret retrieved",
		slog.String("secret_name", name),
		slog.String("org_id", orgID.String()),
		slog.String("operation", "get"),
	)

	return plaintext, nil
}

// Delete hard-deletes a secret. Returns domain.ErrNotFound if it does not exist.
func (s *SecretService) Delete(ctx context.Context, orgID uuid.UUID, name string) error {
	if err := s.store.Remove(ctx, orgID, name); err != nil {
		return fmt.Errorf("vault: deleting secret %q for org %s: %w", name, orgID, err)
	}

	slog.InfoContext(ctx, "vault: secret deleted",
		slog.String("secret_name", name),
		slog.String("org_id", orgID.String()),
		slog.String("operation", "delete"),
	)

	return nil
}

// ListSecretNames returns the names of all secrets for an org (no values).
func (s *SecretService) ListSecretNames(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	names, err := s.store.ListNames(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("vault: listing secrets for org %s: %w", orgID, err)
	}
	return names, nil
}

// ZeroBytes zeroes a byte slice in place. Callers should invoke this on plaintext
// slices after use. Note: Go's GC may have moved memory, so this is best-effort.
func ZeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// ErrDecryptionFailed is returned when decryption fails (tampered ciphertext).
var ErrDecryptionFailed = fmt.Errorf("vault: decryption failed: %w", domain.ErrUnauthorized)
