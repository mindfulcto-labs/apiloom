package federation

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClusterStatus_String(t *testing.T) {
	tests := []struct {
		status ClusterStatus
		want   string
	}{
		{ClusterStatusActive, "active"},
		{ClusterStatusDraining, "draining"},
		{ClusterStatusDisconnected, "disconnected"},
		{ClusterStatus(99), "unknown"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.status.String())
	}
}

func TestClusterManager_RegisterCluster(t *testing.T) {
	mgr := NewClusterManager()

	cluster := &Cluster{
		Name:     "us-east-1-prod",
		Endpoint: "https://dp-east.example.com:8443",
		Region:   "us-east-1",
	}

	registered, err := mgr.RegisterCluster(context.Background(), cluster)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, registered.ID)
	assert.Equal(t, "us-east-1-prod", registered.Name)
	assert.Equal(t, ClusterStatusActive, registered.Status)
	assert.False(t, registered.CreatedAt.IsZero())
	assert.False(t, registered.LastHeartbeat.IsZero())
}

func TestClusterManager_RegisterCluster_DuplicateName(t *testing.T) {
	mgr := NewClusterManager()
	cluster := &Cluster{
		Name:     "dup-cluster",
		Endpoint: "https://dp1.example.com",
		Region:   "us-west-2",
	}

	_, err := mgr.RegisterCluster(context.Background(), cluster)
	require.NoError(t, err)

	_, err = mgr.RegisterCluster(context.Background(), &Cluster{
		Name:     "dup-cluster",
		Endpoint: "https://dp2.example.com",
		Region:   "eu-west-1",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestClusterManager_RegisterCluster_Validation(t *testing.T) {
	mgr := NewClusterManager()

	tests := []struct {
		name    string
		cluster *Cluster
		wantErr string
	}{
		{"empty name", &Cluster{Endpoint: "https://x.com", Region: "us-east-1"}, "name is required"},
		{"empty endpoint", &Cluster{Name: "c1", Region: "us-east-1"}, "endpoint is required"},
		{"empty region", &Cluster{Name: "c1", Endpoint: "https://x.com"}, "region is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mgr.RegisterCluster(context.Background(), tt.cluster)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestClusterManager_DeregisterCluster(t *testing.T) {
	mgr := NewClusterManager()
	c, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name:     "to-remove",
		Endpoint: "https://dp.example.com",
		Region:   "us-east-1",
	})
	require.NoError(t, err)

	err = mgr.DeregisterCluster(context.Background(), c.ID)
	require.NoError(t, err)

	clusters, err := mgr.ListClusters(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, clusters)
}

func TestClusterManager_DeregisterCluster_NotFound(t *testing.T) {
	mgr := NewClusterManager()
	err := mgr.DeregisterCluster(context.Background(), uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestClusterManager_ListClusters(t *testing.T) {
	mgr := NewClusterManager()

	for _, name := range []string{"cluster-a", "cluster-b", "cluster-c"} {
		_, err := mgr.RegisterCluster(context.Background(), &Cluster{
			Name:     name,
			Endpoint: "https://" + name + ".example.com",
			Region:   "us-east-1",
		})
		require.NoError(t, err)
	}

	clusters, err := mgr.ListClusters(context.Background(), nil)
	require.NoError(t, err)
	assert.Len(t, clusters, 3)
}

func TestClusterManager_ListClusters_FilterByStatus(t *testing.T) {
	mgr := NewClusterManager()

	c1, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "active-1", Endpoint: "https://a.example.com", Region: "us-east-1",
	})
	require.NoError(t, err)

	_, err = mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "active-2", Endpoint: "https://b.example.com", Region: "us-west-2",
	})
	require.NoError(t, err)

	// Mark first cluster as draining.
	mgr.mu.Lock()
	mgr.clusters[c1.ID].Status = ClusterStatusDraining
	mgr.mu.Unlock()

	status := ClusterStatusActive
	clusters, err := mgr.ListClusters(context.Background(), &ClusterFilter{Status: &status})
	require.NoError(t, err)
	assert.Len(t, clusters, 1)
	assert.Equal(t, "active-2", clusters[0].Name)
}

func TestClusterManager_UpdateHeartbeat(t *testing.T) {
	mgr := NewClusterManager()
	c, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "hb-cluster", Endpoint: "https://dp.example.com", Region: "us-east-1",
	})
	require.NoError(t, err)

	// Wait a tiny bit so heartbeat time advances.
	time.Sleep(time.Millisecond)

	err = mgr.UpdateHeartbeat(context.Background(), c.ID)
	require.NoError(t, err)

	mgr.mu.RLock()
	updated := mgr.clusters[c.ID]
	mgr.mu.RUnlock()

	assert.True(t, updated.LastHeartbeat.After(c.LastHeartbeat))
}

func TestClusterManager_UpdateHeartbeat_NotFound(t *testing.T) {
	mgr := NewClusterManager()
	err := mgr.UpdateHeartbeat(context.Background(), uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestClusterManager_MarkDisconnected(t *testing.T) {
	mgr := NewClusterManager()

	_, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "old-cluster", Endpoint: "https://dp.example.com", Region: "us-east-1",
	})
	require.NoError(t, err)

	// Set heartbeat to the past.
	mgr.mu.Lock()
	for _, c := range mgr.clusters {
		c.LastHeartbeat = time.Now().Add(-5 * time.Minute)
	}
	mgr.mu.Unlock()

	count := mgr.MarkDisconnected(context.Background(), 1*time.Minute)
	assert.Equal(t, 1, count)

	clusters, err := mgr.ListClusters(context.Background(), nil)
	require.NoError(t, err)
	assert.Equal(t, ClusterStatusDisconnected, clusters[0].Status)
}

func TestClusterManager_MarkDisconnected_SkipsDraining(t *testing.T) {
	mgr := NewClusterManager()

	c, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "draining-cluster", Endpoint: "https://dp.example.com", Region: "us-east-1",
	})
	require.NoError(t, err)

	mgr.mu.Lock()
	mgr.clusters[c.ID].Status = ClusterStatusDraining
	mgr.clusters[c.ID].LastHeartbeat = time.Now().Add(-5 * time.Minute)
	mgr.mu.Unlock()

	count := mgr.MarkDisconnected(context.Background(), 1*time.Minute)
	assert.Equal(t, 0, count)
}

func TestClusterManager_ActiveEndpoints(t *testing.T) {
	mgr := NewClusterManager()

	_, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "ep-1", Endpoint: "https://dp1.example.com", Region: "us-east-1",
	})
	require.NoError(t, err)

	c2, err := mgr.RegisterCluster(context.Background(), &Cluster{
		Name: "ep-2", Endpoint: "https://dp2.example.com", Region: "us-west-2",
	})
	require.NoError(t, err)

	// Mark one disconnected.
	mgr.mu.Lock()
	mgr.clusters[c2.ID].Status = ClusterStatusDisconnected
	mgr.mu.Unlock()

	endpoints := mgr.ActiveEndpoints(context.Background())
	assert.Len(t, endpoints, 1)
	assert.Equal(t, "https://dp1.example.com", endpoints[0].Endpoint)
}
