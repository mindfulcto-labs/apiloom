package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock ClusterManager satisfying clusterManagerIface
// ---------------------------------------------------------------------------

type mockFederationClusterManager struct {
	clusters map[string]*federationCluster
}

func newMockFederationClusterManager() *mockFederationClusterManager {
	return &mockFederationClusterManager{
		clusters: make(map[string]*federationCluster),
	}
}

func (m *mockFederationClusterManager) RegisterCluster(_ context.Context, cfg registerClusterRequest) (*federationCluster, error) {
	if _, exists := m.clusters[cfg.ID]; exists {
		return nil, errFederationAlreadyExists
	}
	c := &federationCluster{
		ID:              cfg.ID,
		Name:            cfg.Name,
		ControlPlaneURL: cfg.ControlPlaneURL,
		Region:          cfg.Region,
		Tags:            cfg.Tags,
		Health:          "healthy",
		LastSeen:        time.Now(),
		RegisteredAt:    time.Now(),
	}
	m.clusters[cfg.ID] = c
	return c, nil
}

func (m *mockFederationClusterManager) ListClusters(_ context.Context) ([]federationCluster, error) {
	out := make([]federationCluster, 0, len(m.clusters))
	for _, c := range m.clusters {
		out = append(out, *c)
	}
	return out, nil
}

func (m *mockFederationClusterManager) DeregisterCluster(_ context.Context, id string) error {
	if _, exists := m.clusters[id]; !exists {
		return errFederationNotFound
	}
	delete(m.clusters, id)
	return nil
}

// ---------------------------------------------------------------------------
// Mock ConfigSyncer satisfying federationConfigSyncerIface
// ---------------------------------------------------------------------------

type mockFederationConfigSyncer struct {
	syncCalled bool
}

func (m *mockFederationConfigSyncer) Sync(_ context.Context) (*federationSyncResult, error) {
	m.syncCalled = true
	return &federationSyncResult{
		SyncedClusters: 2,
		FailedClusters: 0,
		Errors:         nil,
	}, nil
}

// ---------------------------------------------------------------------------
// Test router builder
// ---------------------------------------------------------------------------

func newFederationTestRouter(t *testing.T) (*chi.Mux, *mockFederationClusterManager, *mockFederationConfigSyncer) {
	t.Helper()
	mgr := newMockFederationClusterManager()
	syncer := &mockFederationConfigSyncer{}
	h := newFederationHandler(mgr, syncer)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		h.RegisterFederationRoutes(r)
	})
	return r, mgr, syncer
}

// ---------------------------------------------------------------------------
// POST /api/v1/federation/clusters — register cluster
// ---------------------------------------------------------------------------

func TestFederation_RegisterCluster_ValidBody(t *testing.T) {
	t.Parallel()
	r, _, _ := newFederationTestRouter(t)

	body, _ := json.Marshal(registerClusterRequest{
		ID:              uuid.New().String(),
		Name:            "cluster-eu-west",
		ControlPlaneURL: "https://eu-west.apiloom.io",
		Token:           "tok_secret",
		Region:          "eu-west-1",
		Tags:            map[string]string{"env": "prod"},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/federation/clusters", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp federationCluster
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "cluster-eu-west", resp.Name)
	assert.Equal(t, "eu-west-1", resp.Region)
}

func TestFederation_RegisterCluster_DuplicateID(t *testing.T) {
	t.Parallel()
	r, mgr, _ := newFederationTestRouter(t)

	id := uuid.New().String()
	// Pre-populate
	_, err := mgr.RegisterCluster(context.Background(), registerClusterRequest{
		ID:              id,
		Name:            "existing",
		ControlPlaneURL: "https://example.com",
		Token:           "tok",
		Region:          "us-east-1",
	})
	require.NoError(t, err)

	body, _ := json.Marshal(registerClusterRequest{
		ID:              id,
		Name:            "duplicate",
		ControlPlaneURL: "https://other.com",
		Token:           "tok2",
		Region:          "us-east-1",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/federation/clusters", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestFederation_RegisterCluster_MissingFields(t *testing.T) {
	t.Parallel()
	r, _, _ := newFederationTestRouter(t)

	// Missing required fields (no Name, no Region)
	body, _ := json.Marshal(map[string]string{
		"control_plane_url": "https://example.com",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/federation/clusters", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------------------------------------------------------------------------
// GET /api/v1/federation/clusters — list clusters
// ---------------------------------------------------------------------------

func TestFederation_ListClusters_Empty(t *testing.T) {
	t.Parallel()
	r, _, _ := newFederationTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/federation/clusters", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp []federationCluster
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp, 0)
}

func TestFederation_ListClusters_WithItems(t *testing.T) {
	t.Parallel()
	r, mgr, _ := newFederationTestRouter(t)

	_, err := mgr.RegisterCluster(context.Background(), registerClusterRequest{
		ID:              uuid.New().String(),
		Name:            "cluster-1",
		ControlPlaneURL: "https://c1.example.com",
		Token:           "tok",
		Region:          "us-east-1",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/federation/clusters", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp []federationCluster
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp, 1)
	assert.Equal(t, "cluster-1", resp[0].Name)
}

// ---------------------------------------------------------------------------
// DELETE /api/v1/federation/clusters/{id} — deregister cluster
// ---------------------------------------------------------------------------

func TestFederation_DeregisterCluster_Success(t *testing.T) {
	t.Parallel()
	r, mgr, _ := newFederationTestRouter(t)

	id := uuid.New().String()
	_, err := mgr.RegisterCluster(context.Background(), registerClusterRequest{
		ID:              id,
		Name:            "to-delete",
		ControlPlaneURL: "https://example.com",
		Token:           "tok",
		Region:          "ap-southeast-1",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/federation/clusters/"+id, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestFederation_DeregisterCluster_NotFound(t *testing.T) {
	t.Parallel()
	r, _, _ := newFederationTestRouter(t)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/federation/clusters/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ---------------------------------------------------------------------------
// POST /api/v1/federation/sync — trigger config sync
// ---------------------------------------------------------------------------

func TestFederation_Sync_Success(t *testing.T) {
	t.Parallel()
	r, _, syncer := newFederationTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/federation/sync", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, syncer.syncCalled)

	var resp federationSyncResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 2, resp.SyncedClusters)
}

// ---------------------------------------------------------------------------
// Body size limit
// ---------------------------------------------------------------------------

func TestFederation_RegisterCluster_OversizedBody(t *testing.T) {
	t.Parallel()
	r, _, _ := newFederationTestRouter(t)

	// Generate >10KB body
	bigBody := make([]byte, 11*1024)
	for i := range bigBody {
		bigBody[i] = 'x'
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/federation/clusters", bytes.NewReader(bigBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
