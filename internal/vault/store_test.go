package vault_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/vault"
)

// TestVaultStoreInterface verifies the VaultStore interface is correctly shaped.
// This is purely a compile-time check embedded in a test to ensure the interface
// is what the rest of the package expects.
func TestVaultStoreInterface(t *testing.T) {
	t.Parallel()

	// mockVaultStore (defined in vault_test.go) must implement VaultStore
	var _ vault.VaultStore = (*mockVaultStore)(nil)
}

func TestMockVaultStore_SaveAndLoad(t *testing.T) {
	t.Parallel()

	store := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ctx := context.Background()
	orgID := uuid.New()

	s := vault.StoredSecret{
		ID:             uuid.New(),
		OrgID:          orgID,
		Name:           "db-password",
		EncryptedValue: "deadbeef",
		Nonce:          "abcdef123456",
	}

	err := store.Save(ctx, s)
	require.NoError(t, err)

	loaded, err := store.Load(ctx, orgID, "db-password")
	require.NoError(t, err)
	assert.Equal(t, s, loaded)
}

func TestMockVaultStore_LoadNotFound(t *testing.T) {
	t.Parallel()

	store := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ctx := context.Background()
	orgID := uuid.New()

	_, err := store.Load(ctx, orgID, "missing")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMockVaultStore_Remove(t *testing.T) {
	t.Parallel()

	store := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ctx := context.Background()
	orgID := uuid.New()

	s := vault.StoredSecret{
		ID:             uuid.New(),
		OrgID:          orgID,
		Name:           "temp",
		EncryptedValue: "cafebabe",
		Nonce:          "112233445566",
	}

	err := store.Save(ctx, s)
	require.NoError(t, err)

	err = store.Remove(ctx, orgID, "temp")
	require.NoError(t, err)

	_, err = store.Load(ctx, orgID, "temp")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMockVaultStore_ListNames(t *testing.T) {
	t.Parallel()

	store := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ctx := context.Background()
	orgID := uuid.New()
	otherOrg := uuid.New()

	for _, name := range []string{"alpha", "beta", "gamma"} {
		err := store.Save(ctx, vault.StoredSecret{
			ID:             uuid.New(),
			OrgID:          orgID,
			Name:           name,
			EncryptedValue: "x",
			Nonce:          "y",
		})
		require.NoError(t, err)
	}
	// save secret for different org — should not appear
	err := store.Save(ctx, vault.StoredSecret{
		ID:             uuid.New(),
		OrgID:          otherOrg,
		Name:           "other",
		EncryptedValue: "x",
		Nonce:          "y",
	})
	require.NoError(t, err)

	names, err := store.ListNames(ctx, orgID)
	require.NoError(t, err)
	assert.Len(t, names, 3)
	assert.ElementsMatch(t, []string{"alpha", "beta", "gamma"}, names)
}
