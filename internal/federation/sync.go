package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	defaultMaxRetries    = 3
	defaultRetryDelay    = 500 * time.Millisecond
	defaultSyncTimeout   = 30 * time.Second
	syncPath             = "/internal/sync"
)

// ConfigLoader provides configuration data for syncing.
type ConfigLoader interface {
	LoadConfig(ctx context.Context) (json.RawMessage, error)
}

// SyncPayload is the JSON body pushed to each data plane cluster.
type SyncPayload struct {
	Version int64           `json:"version"`
	Config  json.RawMessage `json:"config"`
}

// SyncReport summarizes the result of a config sync operation.
type SyncReport struct {
	Version  int64               `json:"version"`
	Clusters []ClusterSyncResult `json:"clusters"`
}

// ClusterSyncResult records the outcome of syncing to a single cluster.
type ClusterSyncResult struct {
	ClusterID   string        `json:"cluster_id"`
	ClusterName string        `json:"cluster_name"`
	Status      string        `json:"status"`
	Duration    time.Duration `json:"duration"`
	Error       string        `json:"error,omitempty"`
}

// SyncerOption configures optional ConfigSyncer behavior.
type SyncerOption func(*ConfigSyncer)

// WithMaxRetries sets the maximum number of retries per cluster on sync failure.
func WithMaxRetries(n int) SyncerOption {
	return func(s *ConfigSyncer) {
		s.maxRetries = n
	}
}

// WithRetryBaseDelay sets the base delay for exponential backoff on sync retry.
func WithRetryBaseDelay(d time.Duration) SyncerOption {
	return func(s *ConfigSyncer) {
		s.retryBaseDelay = d
	}
}

// ConfigSyncer pushes configuration to all active data plane clusters.
type ConfigSyncer struct {
	clusters       *ClusterManager
	loader         ConfigLoader
	client         *http.Client
	maxRetries     int
	retryBaseDelay time.Duration
}

// NewConfigSyncer creates a new ConfigSyncer.
func NewConfigSyncer(clusters *ClusterManager, loader ConfigLoader, opts ...SyncerOption) *ConfigSyncer {
	s := &ConfigSyncer{
		clusters:       clusters,
		loader:         loader,
		client:         &http.Client{Timeout: defaultSyncTimeout},
		maxRetries:     defaultMaxRetries,
		retryBaseDelay: defaultRetryDelay,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// SyncConfig pushes the current configuration to all active clusters in parallel.
// It returns a report with per-cluster results. Individual cluster failures do not
// fail the overall sync — they are recorded in the report.
func (s *ConfigSyncer) SyncConfig(ctx context.Context, version int64) (*SyncReport, error) {
	config, err := s.loader.LoadConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading config for sync: %w", err)
	}

	endpoints := s.clusters.ActiveEndpoints(ctx)
	if len(endpoints) == 0 {
		return &SyncReport{Version: version}, nil
	}

	payload := SyncPayload{
		Version: version,
		Config:  config,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshaling sync payload: %w", err)
	}

	type indexedResult struct {
		index  int
		result ClusterSyncResult
	}

	results := make([]ClusterSyncResult, len(endpoints))
	g, gctx := errgroup.WithContext(ctx)

	for i, ep := range endpoints {
		g.Go(func() error {
			result := s.syncToCluster(gctx, ep, body)
			results[i] = result

			// Update sync version on success.
			if result.Status == "success" {
				s.clusters.mu.Lock()
				if c, ok := s.clusters.clusters[ep.ID]; ok {
					c.SyncVersion = version
				}
				s.clusters.mu.Unlock()
			}
			return nil // Never fail the group; record per-cluster status.
		})
	}

	_ = g.Wait()

	return &SyncReport{
		Version:  version,
		Clusters: results,
	}, nil
}

// syncToCluster pushes config to a single cluster with retries.
func (s *ConfigSyncer) syncToCluster(ctx context.Context, ep ClusterEndpoint, body []byte) ClusterSyncResult {
	start := time.Now()
	var lastErr error

	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			delay := s.retryBaseDelay * time.Duration(1<<uint(attempt-1))
			select {
			case <-ctx.Done():
				return ClusterSyncResult{
					ClusterID:   ep.ID.String(),
					ClusterName: ep.Name,
					Status:      "failed",
					Duration:    time.Since(start),
					Error:       ctx.Err().Error(),
				}
			case <-time.After(delay):
			}
		}

		err := s.pushConfig(ctx, ep.Endpoint, body)
		if err == nil {
			return ClusterSyncResult{
				ClusterID:   ep.ID.String(),
				ClusterName: ep.Name,
				Status:      "success",
				Duration:    time.Since(start),
			}
		}
		lastErr = err
	}

	return ClusterSyncResult{
		ClusterID:   ep.ID.String(),
		ClusterName: ep.Name,
		Status:      "failed",
		Duration:    time.Since(start),
		Error:       lastErr.Error(),
	}
}

// pushConfig sends config payload to a single cluster endpoint.
func (s *ConfigSyncer) pushConfig(ctx context.Context, endpoint string, body []byte) error {
	ctx, cancel := context.WithTimeout(ctx, defaultSyncTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+syncPath, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating sync request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("pushing config to %s: %w", endpoint, err)
	}
	defer resp.Body.Close()
	// Drain body to enable connection reuse.
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sync to %s returned status %d", endpoint, resp.StatusCode)
	}
	return nil
}
