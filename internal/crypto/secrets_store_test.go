package crypto_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/crypto"
)

// makeTestSecretsStore creates a SecretsStore backed by an in-memory OrgKEKStore (no DB).
func makeTestSecretsStore(t *testing.T) *crypto.SecretsStore {
	t.Helper()
	rootKEK := make([]byte, 32)
	for i := range rootKEK {
		rootKEK[i] = byte(i + 1)
	}
	kekStore, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
		RootKEK: rootKEK,
	})
	require.NoError(t, err)
	return crypto.NewSecretsStore(kekStore)
}

func TestSecretsStore_Encrypt(t *testing.T) {
	t.Parallel()

	t.Run("encrypt returns non-nil SecretRef with non-empty BlobJSON", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()

		ref, err := store.Encrypt(context.Background(), orgID, []byte("my-secret-value"))
		require.NoError(t, err)
		require.NotNil(t, ref)
		assert.NotEmpty(t, ref.BlobJSON)
		assert.Equal(t, orgID, ref.OrgID)
	})

	t.Run("encrypt twice with same plaintext produces different BlobJSON (nonce randomness)", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()
		plaintext := []byte("my-secret-value")

		ref1, err := store.Encrypt(context.Background(), orgID, plaintext)
		require.NoError(t, err)
		ref2, err := store.Encrypt(context.Background(), orgID, plaintext)
		require.NoError(t, err)

		assert.NotEqual(t, string(ref1.BlobJSON), string(ref2.BlobJSON),
			"two encryptions of same plaintext must produce different blobs (nonce randomness)")
	})

	t.Run("encrypt empty plaintext returns error", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()

		_, err := store.Encrypt(context.Background(), orgID, []byte{})
		require.Error(t, err, "empty plaintext must return error")
	})

	t.Run("encrypt with nil orgID returns error", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)

		_, err := store.Encrypt(context.Background(), uuid.Nil, []byte("secret"))
		require.Error(t, err, "nil orgID must return error")
	})
}

func TestSecretsStore_Decrypt(t *testing.T) {
	t.Parallel()

	t.Run("decrypt round-trip restores original plaintext", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()
		plaintext := []byte("my-api-key-value")

		ref, err := store.Encrypt(context.Background(), orgID, plaintext)
		require.NoError(t, err)

		decrypted, err := store.Decrypt(context.Background(), orgID, ref)
		require.NoError(t, err)
		assert.Equal(t, plaintext, decrypted)
	})

	t.Run("decrypt with wrong orgID returns error (org isolation)", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgA := uuid.New()
		orgB := uuid.New()
		plaintext := []byte("secret-for-org-a")

		ref, err := store.Encrypt(context.Background(), orgA, plaintext)
		require.NoError(t, err)

		// Try to decrypt with orgB — must fail (different KEK).
		_, err = store.Decrypt(context.Background(), orgB, ref)
		require.Error(t, err, "cross-org decryption must return error")
	})

	t.Run("decrypt with tampered ciphertext returns error", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()

		ref, err := store.Encrypt(context.Background(), orgID, []byte("secret"))
		require.NoError(t, err)

		// Tamper with the blob JSON.
		tampered := make([]byte, len(ref.BlobJSON))
		copy(tampered, ref.BlobJSON)
		if len(tampered) > 20 {
			tampered[20] ^= 0xFF // flip bits
		}
		tamperedRef := &crypto.SecretRef{
			OrgID:    orgID,
			BlobJSON: tampered,
		}

		_, err = store.Decrypt(context.Background(), orgID, tamperedRef)
		require.Error(t, err, "tampered ciphertext must return error")
	})

	t.Run("decrypt with nil SecretRef returns error", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()

		_, err := store.Decrypt(context.Background(), orgID, nil)
		require.Error(t, err)
	})

	t.Run("decrypt with nil orgID returns error", func(t *testing.T) {
		t.Parallel()
		store := makeTestSecretsStore(t)
		orgID := uuid.New()

		ref, err := store.Encrypt(context.Background(), orgID, []byte("secret"))
		require.NoError(t, err)

		_, err = store.Decrypt(context.Background(), uuid.Nil, ref)
		require.Error(t, err)
	})
}

func TestSecretsStore_Decrypt_Isolation(t *testing.T) {
	t.Parallel()

	t.Run("two stores with different root KEKs: decrypt across stores fails", func(t *testing.T) {
		t.Parallel()
		// Store A with rootKEK1.
		rootKEK1 := make([]byte, 32)
		for i := range rootKEK1 {
			rootKEK1[i] = byte(i + 1)
		}
		kekStoreA, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{RootKEK: rootKEK1})
		require.NoError(t, err)
		storeA := crypto.NewSecretsStore(kekStoreA)

		// Store B with rootKEK2.
		rootKEK2 := make([]byte, 32)
		for i := range rootKEK2 {
			rootKEK2[i] = byte(i + 101) // different
		}
		kekStoreB, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{RootKEK: rootKEK2})
		require.NoError(t, err)
		storeB := crypto.NewSecretsStore(kekStoreB)

		orgID := uuid.New()
		ref, err := storeA.Encrypt(context.Background(), orgID, []byte("org-secret"))
		require.NoError(t, err)

		// Try decrypting with store B (different root KEK, generates different org KEK).
		_, err = storeB.Decrypt(context.Background(), orgID, ref)
		require.Error(t, err, "different root KEK must prevent decryption")
	})
}
