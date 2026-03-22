package federation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigSyncer_SyncConfig(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/internal/sync", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var payload SyncPayload
		err := json.NewDecoder(r.Body).Decode(&payload)
		require.NoError(t, err)
		assert.Equal(t, int64(42), payload.Version)
		assert.NotEmpty(t, payload.Config)

		received.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewClusterManager()
	_, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "sync-target", Endpoint: server.URL, Region: "us-east-1",
	})
	require.NoError(t, err)

	loader := &stubConfigLoader{config: json.RawMessage(`{"routes":[]}`)}
	syncer := NewConfigSyncer(mgr, loader)

	report, err := syncer.SyncConfig(context.Background(), 42)
	require.NoError(t, err)
	assert.Equal(t, int64(42), report.Version)
	assert.Len(t, report.Clusters, 1)
	assert.Equal(t, "success", report.Clusters[0].Status)
	assert.Equal(t, int32(1), received.Load())
}

func TestConfigSyncer_SyncConfig_ParallelPush(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		received.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewClusterManager()
	for i := 0; i < 5; i++ {
		_, err := mgr.RegisterCluster(context.Background(), &Cluster{
			Name:     "cluster-" + string(rune('a'+i)),
			Endpoint: server.URL,
			Region:   "us-east-1",
		})
		require.NoError(t, err)
	}

	loader := &stubConfigLoader{config: json.RawMessage(`{}`)}
	syncer := NewConfigSyncer(mgr, loader)

	report, err := syncer.SyncConfig(context.Background(), 1)
	require.NoError(t, err)
	assert.Len(t, report.Clusters, 5)
	assert.Equal(t, int32(5), received.Load())
}

func TestConfigSyncer_SyncConfig_FailedCluster(t *testing.T) {
	failServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failServer.Close()

	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()

	mgr := NewClusterManager()
	_, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "fail-cluster", Endpoint: failServer.URL, Region: "us-east-1",
	})
	require.NoError(t, err)

	_, err = mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "ok-cluster", Endpoint: okServer.URL, Region: "us-west-2",
	})
	require.NoError(t, err)

	loader := &stubConfigLoader{config: json.RawMessage(`{}`)}
	syncer := NewConfigSyncer(mgr, loader,
		WithMaxRetries(1),
		WithRetryBaseDelay(time.Millisecond),
	)

	report, err := syncer.SyncConfig(context.Background(), 1)
	require.NoError(t, err)
	assert.Len(t, report.Clusters, 2)

	var failResult, okResult *ClusterSyncResult
	for i := range report.Clusters {
		if report.Clusters[i].ClusterName == "fail-cluster" {
			failResult = &report.Clusters[i]
		}
		if report.Clusters[i].ClusterName == "ok-cluster" {
			okResult = &report.Clusters[i]
		}
	}

	require.NotNil(t, failResult)
	assert.Equal(t, "failed", failResult.Status)
	assert.NotEmpty(t, failResult.Error)

	require.NotNil(t, okResult)
	assert.Equal(t, "success", okResult.Status)
}

func TestConfigSyncer_SyncConfig_SkipsInactiveClusters(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		received.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewClusterManager()
	active, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "active", Endpoint: server.URL, Region: "us-east-1",
	})
	require.NoError(t, err)
	_ = active

	disconnected, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "disconnected", Endpoint: server.URL, Region: "us-west-2",
	})
	require.NoError(t, err)

	mgr.mu.Lock()
	mgr.clusters[disconnected.ID].Status = ClusterStatusDisconnected
	mgr.mu.Unlock()

	loader := &stubConfigLoader{config: json.RawMessage(`{}`)}
	syncer := NewConfigSyncer(mgr, loader)

	report, err := syncer.SyncConfig(context.Background(), 1)
	require.NoError(t, err)
	assert.Len(t, report.Clusters, 1)
	assert.Equal(t, int32(1), received.Load())
}

func TestConfigSyncer_SyncConfig_UpdatesSyncVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewClusterManager()
	c, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "version-track", Endpoint: server.URL, Region: "us-east-1",
	})
	require.NoError(t, err)

	loader := &stubConfigLoader{config: json.RawMessage(`{}`)}
	syncer := NewConfigSyncer(mgr, loader)

	_, err = syncer.SyncConfig(context.Background(), 42)
	require.NoError(t, err)

	mgr.mu.RLock()
	assert.Equal(t, int64(42), mgr.clusters[c.ID].SyncVersion)
	mgr.mu.RUnlock()
}

// stubConfigLoader provides a fixed config for testing.
type stubConfigLoader struct {
	config json.RawMessage
}

func (s *stubConfigLoader) LoadConfig(_ context.Context) (json.RawMessage, error) {
	return s.config, nil
}
