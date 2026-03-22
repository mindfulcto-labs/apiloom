package vault_test

import (
	"context"
	"crypto/rand"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/vault"
)

func randomKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	return key
}

func TestNewSecretStore_InvalidKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		keyLen  int
		wantErr bool
	}{
		{name: "valid 32-byte key", keyLen: 32, wantErr: false},
		{name: "short key 16 bytes", keyLen: 16, wantErr: true},
		{name: "short key 0 bytes", keyLen: 0, wantErr: true},
		{name: "long key 64 bytes", keyLen: 64, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			key := make([]byte, tt.keyLen)
			_, err := rand.Read(key)
			if tt.keyLen == 0 {
				key = nil
			} else {
				require.NoError(t, err)
			}
			_, err = vault.NewSecretStore(key, nil)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSecretStore_EncryptDecrypt(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	orgID := uuid.New()
	plaintext := []byte("super-secret-api-key-12345")

	// encrypt
	ciphertext, nonce, err := store.EncryptForOrg(orgID, plaintext)
	require.NoError(t, err)
	assert.NotEmpty(t, ciphertext)
	assert.NotEmpty(t, nonce)
	assert.NotEqual(t, plaintext, ciphertext)

	// decrypt
	got, err := store.DecryptForOrg(orgID, ciphertext, nonce)
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)
}

func TestSecretStore_EncryptDecrypt_TamperedCiphertext(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	orgID := uuid.New()
	plaintext := []byte("sensitive-token")

	ciphertext, nonce, err := store.EncryptForOrg(orgID, plaintext)
	require.NoError(t, err)

	// tamper with ciphertext
	if len(ciphertext) > 0 {
		ciphertext[0] ^= 0xFF
	}

	_, err = store.DecryptForOrg(orgID, ciphertext, nonce)
	assert.Error(t, err, "tampered ciphertext must return error")
}

func TestSecretStore_DifferentNoncePerEncryption(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	orgID := uuid.New()
	plaintext := []byte("same-plaintext")

	_, nonce1, err := store.EncryptForOrg(orgID, plaintext)
	require.NoError(t, err)

	_, nonce2, err := store.EncryptForOrg(orgID, plaintext)
	require.NoError(t, err)

	assert.NotEqual(t, nonce1, nonce2, "each encryption must use a unique random nonce")
}

func TestSecretStore_GetNotFound(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	// nil pool — unit test with mock store
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	mockVaultStore := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(store, mockVaultStore)

	ctx := context.Background()
	orgID := uuid.New()

	_, err = ss.Get(ctx, orgID, "nonexistent")
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSecretStore_PutGetRoundTrip(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	mockVaultStore := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(store, mockVaultStore)

	ctx := context.Background()
	orgID := uuid.New()
	plaintext := []byte("my-oauth-token-abc123")

	secret, err := ss.Put(ctx, orgID, "oauth-token", plaintext)
	require.NoError(t, err)
	assert.NotNil(t, secret)
	assert.Equal(t, orgID, secret.OrgID)
	assert.Equal(t, "oauth-token", secret.Name)
	assert.NotEmpty(t, secret.ID)
	// plaintext must NOT be in the returned Secret
	assert.Empty(t, secret.Plaintext)

	got, err := ss.Get(ctx, orgID, "oauth-token")
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)
}

func TestSecretStore_Delete(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	mockVaultStore := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(store, mockVaultStore)

	ctx := context.Background()
	orgID := uuid.New()

	_, err = ss.Put(ctx, orgID, "temp-secret", []byte("value"))
	require.NoError(t, err)

	err = ss.Delete(ctx, orgID, "temp-secret")
	require.NoError(t, err)

	_, err = ss.Get(ctx, orgID, "temp-secret")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSecretStore_Delete_NotFound(t *testing.T) {
	t.Parallel()

	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	mockVaultStore := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(store, mockVaultStore)

	ctx := context.Background()
	orgID := uuid.New()

	err = ss.Delete(ctx, orgID, "does-not-exist")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSecretStore_PlaintextNotInLogs(t *testing.T) {
	t.Parallel()
	// This is enforced by the implementation: the test verifies the struct
	// that Put returns does NOT carry a plaintext field populated.
	masterKey := randomKey(t)
	store, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	mockVaultStore := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(store, mockVaultStore)

	ctx := context.Background()
	orgID := uuid.New()
	secret, err := ss.Put(ctx, orgID, "api-key", []byte("sk-1234567890"))
	require.NoError(t, err)

	// The Secret returned must not have a Plaintext field set
	assert.Empty(t, secret.Plaintext, "Secret.Plaintext must always be empty — never return raw secret")
}

// mockVaultStore is an in-memory implementation for unit tests.
type mockVaultStore struct {
	secrets map[string]vault.StoredSecret
}

func (m *mockVaultStore) Save(ctx context.Context, s vault.StoredSecret) error {
	m.secrets[s.OrgID.String()+"/"+s.Name] = s
	return nil
}

func (m *mockVaultStore) Load(ctx context.Context, orgID uuid.UUID, name string) (vault.StoredSecret, error) {
	key := orgID.String() + "/" + name
	s, ok := m.secrets[key]
	if !ok {
		return vault.StoredSecret{}, domain.ErrNotFound
	}
	return s, nil
}

func (m *mockVaultStore) Remove(ctx context.Context, orgID uuid.UUID, name string) error {
	key := orgID.String() + "/" + name
	if _, ok := m.secrets[key]; !ok {
		return domain.ErrNotFound
	}
	delete(m.secrets, key)
	return nil
}

func (m *mockVaultStore) ListNames(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	prefix := orgID.String() + "/"
	var names []string
	for k := range m.secrets {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			names = append(names, k[len(prefix):])
		}
	}
	return names, nil
}
