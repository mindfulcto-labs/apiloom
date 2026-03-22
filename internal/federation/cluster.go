// Package federation implements multi-cluster federation management, config sync,
// and A2A (Agent-to-Agent) protocol support for FlexGateway.
package federation

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ClusterStatus represents the lifecycle state of a data plane cluster.
type ClusterStatus int

const (
	// ClusterStatusActive indicates the cluster is healthy and accepting traffic.
	ClusterStatusActive ClusterStatus = iota
	// ClusterStatusDraining indicates the cluster is being removed gracefully.
	ClusterStatusDraining
	// ClusterStatusDisconnected indicates the cluster missed heartbeats.
	ClusterStatusDisconnected
)

// String returns the string representation of the cluster status.
func (s ClusterStatus) String() string {
	switch s {
	case ClusterStatusActive:
		return "active"
	case ClusterStatusDraining:
		return "draining"
	case ClusterStatusDisconnected:
		return "disconnected"
	default:
		return "unknown"
	}
}

// Cluster represents a registered data plane cluster.
type Cluster struct {
	ID            uuid.UUID     `json:"id"`
	Name          string        `json:"name"`
	Endpoint      string        `json:"endpoint"`
	Region        string        `json:"region"`
	Status        ClusterStatus `json:"status"`
	LastHeartbeat time.Time     `json:"last_heartbeat"`
	SyncVersion   int64         `json:"sync_version"`
	CreatedAt     time.Time     `json:"created_at"`
}

// ClusterFilter allows filtering cluster listings.
type ClusterFilter struct {
	Status *ClusterStatus
	Region *string
}

// ClusterEndpoint holds a cluster ID and its sync endpoint.
type ClusterEndpoint struct {
	ID       uuid.UUID
	Name     string
	Endpoint string
}

// ClusterManager provides in-memory multi-cluster registration and lifecycle management.
// For production use with Postgres persistence, wrap with a store implementation.
type ClusterManager struct {
	mu       sync.RWMutex
	clusters map[uuid.UUID]*Cluster
	byName   map[string]uuid.UUID
}

// NewClusterManager creates a new in-memory ClusterManager.
func NewClusterManager() *ClusterManager {
	return &ClusterManager{
		clusters: make(map[uuid.UUID]*Cluster),
		byName:   make(map[string]uuid.UUID),
	}
}

// RegisterCluster adds a new data plane cluster. Returns error if name already exists.
func (m *ClusterManager) RegisterCluster(_ context.Context, c *Cluster) (*Cluster, error) {
	if c.Name == "" {
		return nil, fmt.Errorf("registering cluster: name is required")
	}
	if c.Endpoint == "" {
		return nil, fmt.Errorf("registering cluster: endpoint is required")
	}
	if c.Region == "" {
		return nil, fmt.Errorf("registering cluster: region is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.byName[c.Name]; exists {
		return nil, fmt.Errorf("cluster %q: already exists", c.Name)
	}

	now := time.Now()
	registered := &Cluster{
		ID:            uuid.New(),
		Name:          c.Name,
		Endpoint:      c.Endpoint,
		Region:        c.Region,
		Status:        ClusterStatusActive,
		LastHeartbeat: now,
		CreatedAt:     now,
	}

	m.clusters[registered.ID] = registered
	m.byName[registered.Name] = registered.ID

	// Return a copy.
	out := *registered
	return &out, nil
}

// DeregisterCluster removes a cluster by ID. Returns error if not found.
func (m *ClusterManager) DeregisterCluster(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	c, ok := m.clusters[id]
	if !ok {
		return fmt.Errorf("cluster %s: not found", id)
	}

	delete(m.byName, c.Name)
	delete(m.clusters, id)
	return nil
}

// ListClusters returns all clusters, optionally filtered.
func (m *ClusterManager) ListClusters(_ context.Context, filter *ClusterFilter) ([]Cluster, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]Cluster, 0, len(m.clusters))
	for _, c := range m.clusters {
		if filter != nil {
			if filter.Status != nil && c.Status != *filter.Status {
				continue
			}
			if filter.Region != nil && c.Region != *filter.Region {
				continue
			}
		}
		result = append(result, *c)
	}
	return result, nil
}

// UpdateHeartbeat updates the last heartbeat time for a cluster.
func (m *ClusterManager) UpdateHeartbeat(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	c, ok := m.clusters[id]
	if !ok {
		return fmt.Errorf("cluster %s: not found", id)
	}

	c.LastHeartbeat = time.Now()
	if c.Status == ClusterStatusDisconnected {
		c.Status = ClusterStatusActive
	}
	return nil
}

// MarkDisconnected marks all active clusters whose heartbeat is older than threshold
// as disconnected. Returns the number of clusters marked.
func (m *ClusterManager) MarkDisconnected(_ context.Context, threshold time.Duration) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := time.Now().Add(-threshold)
	count := 0
	for _, c := range m.clusters {
		if c.Status == ClusterStatusActive && c.LastHeartbeat.Before(cutoff) {
			c.Status = ClusterStatusDisconnected
			count++
		}
	}
	return count
}

// ActiveEndpoints returns endpoints for all active clusters.
func (m *ClusterManager) ActiveEndpoints(_ context.Context) []ClusterEndpoint {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var endpoints []ClusterEndpoint
	for _, c := range m.clusters {
		if c.Status == ClusterStatusActive {
			endpoints = append(endpoints, ClusterEndpoint{
				ID:       c.ID,
				Name:     c.Name,
				Endpoint: c.Endpoint,
			})
		}
	}
	return endpoints
}
