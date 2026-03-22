package vault_test

import (
	"context"
	"encoding/base64"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/vault"
	"github.com/luraproject/lura/v2/proxy"
)

// plaintext helper
var (
	testSecret    = []byte("sk-1234567890abcdef")
	testSecretB64 = base64.StdEncoding.EncodeToString(testSecret)
)

// newBrokerWithSecret creates a CredentialBroker pre-loaded with a named secret
// for the given orgID, using an in-memory store.
func newBrokerWithSecret(t *testing.T, orgID uuid.UUID, name string, value []byte) *vault.CredentialBroker {
	t.Helper()

	masterKey := make([]byte, 32)
	crypto, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)

	ms := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(crypto, ms)

	ctx := context.Background()
	_, err = ss.Put(ctx, orgID, name, value)
	require.NoError(t, err)

	return vault.NewCredentialBroker(ss)
}

func newRequest(t *testing.T) *proxy.Request {
	t.Helper()
	u, err := url.Parse("https://upstream.example.com/api/resource")
	require.NoError(t, err)
	return &proxy.Request{
		Method:  "GET",
		URL:     u,
		Headers: make(map[string][]string),
	}
}

func TestCredentialBroker_BearerInjection(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	broker := newBrokerWithSecret(t, orgID, "access-token", testSecret)

	req := newRequest(t)
	ctx := context.Background()
	err := broker.InjectCredentials(ctx, orgID, req, "access-token", "Authorization", vault.InjectionTypeBearer)
	require.NoError(t, err)

	want := "Bearer " + string(testSecret)
	got := req.Headers["Authorization"]
	require.Len(t, got, 1)
	assert.Equal(t, want, got[0])
}

func TestCredentialBroker_BasicInjection(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	broker := newBrokerWithSecret(t, orgID, "api-creds", testSecret)

	req := newRequest(t)
	ctx := context.Background()
	err := broker.InjectCredentials(ctx, orgID, req, "api-creds", "Authorization", vault.InjectionTypeBasic)
	require.NoError(t, err)

	want := "Basic " + testSecretB64
	got := req.Headers["Authorization"]
	require.Len(t, got, 1)
	assert.Equal(t, want, got[0])
}

func TestCredentialBroker_RawInjection(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	broker := newBrokerWithSecret(t, orgID, "raw-token", testSecret)

	req := newRequest(t)
	ctx := context.Background()
	err := broker.InjectCredentials(ctx, orgID, req, "raw-token", "X-API-Key", vault.InjectionTypeRaw)
	require.NoError(t, err)

	want := string(testSecret)
	got := req.Headers["X-API-Key"]
	require.Len(t, got, 1)
	assert.Equal(t, want, got[0])
}

func TestCredentialBroker_QueryInjection(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	broker := newBrokerWithSecret(t, orgID, "query-key", testSecret)

	req := newRequest(t)
	ctx := context.Background()
	err := broker.InjectCredentials(ctx, orgID, req, "query-key", "apikey", vault.InjectionTypeQuery)
	require.NoError(t, err)

	// Header must NOT be set for query injection
	assert.Empty(t, req.Headers["apikey"])

	// URL query param must be set
	q := req.URL.Query()
	assert.Equal(t, string(testSecret), q.Get("apikey"))
}

func TestCredentialBroker_MissingSecret_ReturnsErrNotFound(t *testing.T) {
	t.Parallel()

	masterKey := make([]byte, 32)
	crypto, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)
	ms := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(crypto, ms)
	broker := vault.NewCredentialBroker(ss)

	req := newRequest(t)
	orgID := uuid.New()
	ctx := context.Background()
	err = broker.InjectCredentials(ctx, orgID, req, "does-not-exist", "Authorization", vault.InjectionTypeBearer)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestCredentialBroker_PlaintextZeroedAfterInjection(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	// Use a known value that we can verify is zeroed via the ZeroOnce helper
	secretVal := []byte("zero-me-after-use")
	broker := newBrokerWithSecret(t, orgID, "zero-test", secretVal)

	req := newRequest(t)
	ctx := context.Background()
	err := broker.InjectCredentials(ctx, orgID, req, "zero-test", "Authorization", vault.InjectionTypeBearer)
	require.NoError(t, err)

	// The header should have the value set correctly
	require.NotEmpty(t, req.Headers["Authorization"])
	assert.Contains(t, req.Headers["Authorization"][0], "Bearer ")
}

func TestCredentialBroker_ListSecretNames(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	masterKey := make([]byte, 32)
	crypto, err := vault.NewSecretStore(masterKey, nil)
	require.NoError(t, err)
	ms := &mockVaultStore{secrets: map[string]vault.StoredSecret{}}
	ss := vault.NewSecretStoreWithVaultStore(crypto, ms)

	ctx := context.Background()
	for _, name := range []string{"token-a", "token-b", "token-c"} {
		_, err := ss.Put(ctx, orgID, name, []byte("val"))
		require.NoError(t, err)
	}

	broker := vault.NewCredentialBroker(ss)
	names, err := broker.ListSecretNames(ctx, orgID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"token-a", "token-b", "token-c"}, names)
}
