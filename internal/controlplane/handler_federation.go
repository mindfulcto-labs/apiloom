package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// ---------------------------------------------------------------------------
// Sentinel errors
// ---------------------------------------------------------------------------

var (
	errFederationAlreadyExists = errors.New("cluster already exists")
	errFederationNotFound      = errors.New("cluster not found")
)

// ---------------------------------------------------------------------------
// Domain types
// ---------------------------------------------------------------------------

// registerClusterRequest is the JSON body for POST /api/v1/federation/clusters.
type registerClusterRequest struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	ControlPlaneURL string            `json:"control_plane_url"`
	Token           string            `json:"token"`
	Region          string            `json:"region"`
	Tags            map[string]string `json:"tags,omitempty"`
}

// federationCluster is the cluster object returned by the federation API.
type federationCluster struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	ControlPlaneURL string            `json:"control_plane_url"`
	Region          string            `json:"region"`
	Tags            map[string]string `json:"tags,omitempty"`
	Health          string            `json:"health"`
	LastSeen        time.Time         `json:"last_seen"`
	RegisteredAt    time.Time         `json:"registered_at"`
}

// federationSyncResult is the response body for POST /api/v1/federation/sync.
type federationSyncResult struct {
	SyncedClusters int      `json:"synced_clusters"`
	FailedClusters int      `json:"failed_clusters"`
	Errors         []string `json:"errors,omitempty"`
}

// ---------------------------------------------------------------------------
// Interfaces (dependency inversion — enables mock in tests)
// ---------------------------------------------------------------------------

// clusterManagerIface defines the operations the federation handler needs.
type clusterManagerIface interface {
	RegisterCluster(ctx context.Context, cfg registerClusterRequest) (*federationCluster, error)
	ListClusters(ctx context.Context) ([]federationCluster, error)
	DeregisterCluster(ctx context.Context, id string) error
}

// federationConfigSyncerIface defines the sync trigger the handler needs.
type federationConfigSyncerIface interface {
	Sync(ctx context.Context) (*federationSyncResult, error)
}

// ---------------------------------------------------------------------------
// In-memory ClusterManager implementing clusterManagerIface
// ---------------------------------------------------------------------------

// inMemoryFederationManager stores registered clusters in memory.
type inMemoryFederationManager struct {
	clusters map[string]*federationCluster
}

// newInMemoryFederationManager creates an empty in-memory cluster manager.
func newInMemoryFederationManager() *inMemoryFederationManager {
	return &inMemoryFederationManager{
		clusters: make(map[string]*federationCluster),
	}
}

func (m *inMemoryFederationManager) RegisterCluster(_ context.Context, cfg registerClusterRequest) (*federationCluster, error) {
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

func (m *inMemoryFederationManager) ListClusters(_ context.Context) ([]federationCluster, error) {
	out := make([]federationCluster, 0, len(m.clusters))
	for _, c := range m.clusters {
		out = append(out, *c)
	}
	return out, nil
}

func (m *inMemoryFederationManager) DeregisterCluster(_ context.Context, id string) error {
	if _, exists := m.clusters[id]; !exists {
		return errFederationNotFound
	}
	delete(m.clusters, id)
	return nil
}

// ---------------------------------------------------------------------------
// Nop syncer (used when no real syncer is wired)
// ---------------------------------------------------------------------------

type nopFederationSyncer struct{}

func (n *nopFederationSyncer) Sync(_ context.Context) (*federationSyncResult, error) {
	return &federationSyncResult{}, nil
}

// ---------------------------------------------------------------------------
// Federation HTTP handler
// ---------------------------------------------------------------------------

const federationBodyMaxBytes = 10 * 1024 // 10 KB

// federationHandler handles all federation REST endpoints.
type federationHandler struct {
	mgr    clusterManagerIface
	syncer federationConfigSyncerIface
	log    *slog.Logger
}

// newFederationHandler creates a new federationHandler.
func newFederationHandler(mgr clusterManagerIface, syncer federationConfigSyncerIface) *federationHandler {
	return &federationHandler{
		mgr:    mgr,
		syncer: syncer,
		log:    slog.Default(),
	}
}

// RegisterFederationRoutes mounts federation endpoints on the provided chi.Router.
// Caller is responsible for mounting under /api/v1 with appropriate auth middleware.
func (h *federationHandler) RegisterFederationRoutes(r chi.Router) {
	r.Post("/federation/clusters", h.handleClusterRegister)
	r.Get("/federation/clusters", h.handleClusterList)
	r.Delete("/federation/clusters/{id}", h.handleClusterDeregister)
	r.Post("/federation/sync", h.handleFederationSync)
}

// handleClusterRegister handles POST /api/v1/federation/clusters.
// Registers a new remote cluster. Returns 201 on success, 409 if already exists.
func (h *federationHandler) handleClusterRegister(w http.ResponseWriter, r *http.Request) {
	lr := io.LimitReader(r.Body, federationBodyMaxBytes+1)
	raw, err := io.ReadAll(lr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "failed to read request body")
		return
	}
	if int64(len(raw)) > federationBodyMaxBytes {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "request body exceeds 10KB limit")
		return
	}

	var req registerClusterRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "invalid JSON body")
		return
	}

	// Validate required fields.
	if req.Name == "" || req.ControlPlaneURL == "" || req.Region == "" {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "name, control_plane_url, and region are required")
		return
	}

	cluster, err := h.mgr.RegisterCluster(r.Context(), req)
	if err != nil {
		if errors.Is(err, errFederationAlreadyExists) {
			WriteProblem(w, http.StatusConflict, "conflict", "cluster with this ID already exists")
			return
		}
		h.log.Error("register cluster failed", "error", err)
		WriteProblem(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	WriteJSON(w, http.StatusCreated, cluster)
}

// handleClusterList handles GET /api/v1/federation/clusters.
// Returns the list of registered clusters with health status.
func (h *federationHandler) handleClusterList(w http.ResponseWriter, r *http.Request) {
	clusters, err := h.mgr.ListClusters(r.Context())
	if err != nil {
		h.log.Error("list clusters failed", "error", err)
		WriteProblem(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	// Return empty array (not null) when no clusters registered.
	if clusters == nil {
		clusters = []federationCluster{}
	}
	WriteJSON(w, http.StatusOK, clusters)
}

// handleClusterDeregister handles DELETE /api/v1/federation/clusters/{id}.
// Returns 204 on success, 404 if not found.
func (h *federationHandler) handleClusterDeregister(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "cluster id is required")
		return
	}

	if err := h.mgr.DeregisterCluster(r.Context(), id); err != nil {
		if errors.Is(err, errFederationNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "cluster not found")
			return
		}
		h.log.Error("deregister cluster failed", "error", err)
		WriteProblem(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleFederationSync handles POST /api/v1/federation/sync.
// Triggers a config push to all registered clusters and returns the SyncResult JSON.
func (h *federationHandler) handleFederationSync(w http.ResponseWriter, r *http.Request) {
	result, err := h.syncer.Sync(r.Context())
	if err != nil {
		h.log.Error("federation sync failed", "error", err)
		WriteProblem(w, http.StatusInternalServerError, "internal", "sync failed")
		return
	}
	WriteJSON(w, http.StatusOK, result)
}
