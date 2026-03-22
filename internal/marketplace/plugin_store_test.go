package marketplace

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginStoreCreateAndGet(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	partnerID := uuid.New()

	plugin, err := NewMarketplacePlugin(partnerID, "Test Plugin", "A test plugin", "1.0.0", "security", "localhost:9001", PluginManifest{
		MaxMemoryMB:       128,
		TimeoutSeconds:    5,
		DeclaredUpstreams: []string{"api.example.com:443"},
	})
	require.NoError(t, err)

	err = store.CreatePlugin(ctx, plugin)
	require.NoError(t, err)

	got, err := store.GetPlugin(ctx, plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, plugin.ID, got.ID)
	assert.Equal(t, plugin.Name, got.Name)
	assert.Equal(t, plugin.GRPCInterface, got.GRPCInterface)
}

func TestPluginStoreGetNotFound(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()

	_, err := store.GetPlugin(ctx, uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestPluginStoreListPlugins(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	partnerID := uuid.New()

	for i := 0; i < 5; i++ {
		p, err := NewMarketplacePlugin(partnerID, "Plugin "+string(rune('A'+i)), "desc", "1.0", "security", "localhost:9001", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
		require.NoError(t, err)
		require.NoError(t, store.CreatePlugin(ctx, p))
	}

	plugins, err := store.ListPlugins(ctx, PluginFilter{Limit: 3})
	require.NoError(t, err)
	assert.Len(t, plugins, 3)
}

func TestPluginStoreSearchPlugins(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	partnerID := uuid.New()

	p1, _ := NewMarketplacePlugin(partnerID, "Rate Limiter", "Advanced rate limiting", "1.0", "security", "localhost:9001", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	p1.Status = PluginStatusPublished
	require.NoError(t, store.CreatePlugin(ctx, p1))

	p2, _ := NewMarketplacePlugin(partnerID, "Auth Plugin", "OAuth authentication", "1.0", "auth", "localhost:9002", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	p2.Status = PluginStatusPublished
	require.NoError(t, store.CreatePlugin(ctx, p2))

	p3, _ := NewMarketplacePlugin(partnerID, "Draft Plugin", "Still in draft", "0.1", "security", "localhost:9003", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	// stays in draft
	require.NoError(t, store.CreatePlugin(ctx, p3))

	// Search should only return published plugins.
	results, err := store.SearchPlugins(ctx, "rate", "", 10, 0)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Rate Limiter", results[0].Name)

	// Search by category.
	results, err = store.SearchPlugins(ctx, "", "auth", 10, 0)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Auth Plugin", results[0].Name)
}

func TestPluginStoreInstallAndUninstall(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	orgID := uuid.New()
	partnerID := uuid.New()

	plugin, _ := NewMarketplacePlugin(partnerID, "Test Plugin", "desc", "1.0", "security", "localhost:9001", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	require.NoError(t, store.CreatePlugin(ctx, plugin))

	install, err := store.InstallPlugin(ctx, orgID, plugin.ID, "1.0")
	require.NoError(t, err)
	assert.Equal(t, orgID, install.OrgID)
	assert.Equal(t, plugin.ID, install.PluginID)
	assert.Equal(t, InstallStatusActive, install.Status)

	installed, err := store.ListInstalled(ctx, orgID)
	require.NoError(t, err)
	assert.Len(t, installed, 1)

	err = store.UninstallPlugin(ctx, orgID, plugin.ID)
	require.NoError(t, err)

	installed, err = store.ListInstalled(ctx, orgID)
	require.NoError(t, err)
	assert.Len(t, installed, 0)
}

func TestPluginStoreUninstallNotFound(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()

	err := store.UninstallPlugin(ctx, uuid.New(), uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestPluginStoreRating(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	pluginID := uuid.New()
	partnerID := uuid.New()

	plugin, _ := NewMarketplacePlugin(partnerID, "Test Plugin", "desc", "1.0", "security", "localhost:9001", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	plugin.ID = pluginID
	require.NoError(t, store.CreatePlugin(ctx, plugin))

	org1 := uuid.New()
	org2 := uuid.New()

	r1, err := store.RatePlugin(ctx, org1, pluginID, 4, "Good plugin")
	require.NoError(t, err)
	assert.Equal(t, 4, r1.Score)

	r2, err := store.RatePlugin(ctx, org2, pluginID, 2, "Needs work")
	require.NoError(t, err)
	assert.Equal(t, 2, r2.Score)

	ratings, err := store.GetRatings(ctx, pluginID)
	require.NoError(t, err)
	assert.Len(t, ratings, 2)

	avg := ComputeAvgRating(ratings)
	assert.InDelta(t, 3.0, avg, 0.001)
}

func TestPluginStoreRatingInvalidScore(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()

	_, err := store.RatePlugin(ctx, uuid.New(), uuid.New(), 0, "bad")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "score must be between 1 and 5")
}

func TestPluginStoreFilterByCategory(t *testing.T) {
	store := NewInMemoryPluginStore()
	ctx := context.Background()
	partnerID := uuid.New()

	p1, _ := NewMarketplacePlugin(partnerID, "Sec Plugin", "desc", "1.0", "security", "localhost:9001", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	require.NoError(t, store.CreatePlugin(ctx, p1))

	p2, _ := NewMarketplacePlugin(partnerID, "Auth Plugin", "desc", "1.0", "auth", "localhost:9002", PluginManifest{MaxMemoryMB: 64, TimeoutSeconds: 3})
	require.NoError(t, store.CreatePlugin(ctx, p2))

	plugins, err := store.ListPlugins(ctx, PluginFilter{Category: "security", Limit: 10})
	require.NoError(t, err)
	assert.Len(t, plugins, 1)
	assert.Equal(t, "security", plugins[0].Category)
}
