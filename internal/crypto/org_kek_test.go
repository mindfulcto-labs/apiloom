package crypto_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/crypto"
)

func TestOrgKEKStore_NewOrgKEKStore(t *testing.T) {
	t.Parallel()

	t.Run("nil RootKEK returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK: nil,
		})
		require.Error(t, err)
		assert.ErrorIs(t, err, crypto.ErrInvalidKEKConfig)
	})

	t.Run("RootKEK wrong length returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK: []byte("too-short"),
		})
		require.Error(t, err)
		assert.ErrorIs(t, err, crypto.ErrInvalidKEKConfig)
	})

	t.Run("valid 32-byte RootKEK succeeds with nil pool", func(t *testing.T) {
		t.Parallel()
		rootKEK := make([]byte, 32)
		store, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK: rootKEK,
		})
		require.NoError(t, err)
		assert.NotNil(t, store)
	})
}

// mockPool simulates a pgxpool.Pool with configurable behavior.
// We use a mock here because integration tests require Docker.
type mockPool struct {
	mu        sync.Mutex
	rows      map[string][]byte // org_id -> wrapped_kek
	queryErr  error
	execErr   error
	callCount int
}

func (m *mockPool) QueryRow(orgID uuid.UUID) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount++
	if m.queryErr != nil {
		return nil, m.queryErr
	}
	wrapped, ok := m.rows[orgID.String()]
	if !ok {
		return nil, errNotFound
	}
	return wrapped, nil
}

func (m *mockPool) Exec(orgID uuid.UUID, wrappedKEK []byte, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.execErr != nil {
		return m.execErr
	}
	if m.rows == nil {
		m.rows = make(map[string][]byte)
	}
	m.rows[orgID.String()] = wrappedKEK
	return nil
}

var errNotFound = errors.New("not found")

func TestOrgKEKStore_GetOrCreate_UnitTests(t *testing.T) {
	t.Parallel()

	rootKEK := make([]byte, 32)
	for i := range rootKEK {
		rootKEK[i] = byte(i + 1)
	}

	t.Run("GetOrCreate returns KEKProvider for org", func(t *testing.T) {
		t.Parallel()
		store, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK:  rootKEK,
			CacheTTL: 5 * time.Minute,
		})
		require.NoError(t, err)

		orgID := uuid.New()
		// Without a DB, GetOrCreate should fall back to in-memory generation.
		// Since pool is nil, it should use a deterministic fallback or generate.
		// Test that it returns a usable KEKProvider.
		provider, err := store.GetOrCreate(context.Background(), orgID)
		require.NoError(t, err)
		require.NotNil(t, provider)

		// Verify the provider can wrap/unwrap.
		testDEK := make([]byte, 32)
		for i := range testDEK {
			testDEK[i] = byte(i)
		}
		wrapped, err := provider.WrapKey(testDEK)
		require.NoError(t, err)
		unwrapped, err := provider.UnwrapKey(wrapped)
		require.NoError(t, err)
		assert.Equal(t, testDEK, unwrapped)
	})

	t.Run("GetOrCreate called twice returns same KEKProvider (cached)", func(t *testing.T) {
		t.Parallel()
		store, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK:  rootKEK,
			CacheTTL: 5 * time.Minute,
		})
		require.NoError(t, err)

		orgID := uuid.New()
		provider1, err := store.GetOrCreate(context.Background(), orgID)
		require.NoError(t, err)

		provider2, err := store.GetOrCreate(context.Background(), orgID)
		require.NoError(t, err)

		// Both should wrap/unwrap to the same result.
		testKey := make([]byte, 32)
		wrapped, err := provider1.WrapKey(testKey)
		require.NoError(t, err)
		_, err = provider2.UnwrapKey(wrapped)
		require.NoError(t, err)
	})

	t.Run("two different org IDs return different KEKProviders", func(t *testing.T) {
		t.Parallel()
		store, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK:  rootKEK,
			CacheTTL: 5 * time.Minute,
		})
		require.NoError(t, err)

		orgA := uuid.New()
		orgB := uuid.New()
		providerA, err := store.GetOrCreate(context.Background(), orgA)
		require.NoError(t, err)
		providerB, err := store.GetOrCreate(context.Background(), orgB)
		require.NoError(t, err)

		// Wrap with org A, try to unwrap with org B — should fail.
		testKey := make([]byte, 32)
		wrapped, err := providerA.WrapKey(testKey)
		require.NoError(t, err)
		_, err = providerB.UnwrapKey(wrapped)
		// Must error — different KEKs.
		require.Error(t, err, "different org KEKs must not be interchangeable")
	})

	t.Run("nil orgID returns error", func(t *testing.T) {
		t.Parallel()
		store, err := crypto.NewOrgKEKStore(nil, crypto.OrgKEKStoreConfig{
			RootKEK: rootKEK,
		})
		require.NoError(t, err)

		_, err = store.GetOrCreate(context.Background(), uuid.Nil)
		require.Error(t, err)
	})
}
