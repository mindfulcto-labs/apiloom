package controlplane

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// OtelExportConfig is the stored OTel export configuration.
type OtelExportConfig struct {
	Enabled             bool              `json:"enabled"`
	Endpoint            string            `json:"endpoint"`
	Protocol            string            `json:"protocol,omitempty"` // "grpc" | "http"
	Headers             map[string]string `json:"headers,omitempty"`
	BatchSize           int               `json:"batch_size,omitempty"`
	FlushIntervalSeconds int              `json:"flush_interval_seconds,omitempty"`
	UpdatedAt           time.Time         `json:"updated_at,omitempty"`
}

// SelfMonitoringStatus is the result of the platform probing its own endpoints.
type SelfMonitoringStatus struct {
	GatewayHealthy      bool      `json:"gateway_healthy"`
	ControlPlaneHealthy bool      `json:"controlplane_healthy"`
	LastCheckedAt       time.Time `json:"last_checked_at"`
	GatewayLatencyMs    int64     `json:"gateway_latency_ms"`
	CPLatencyMs         int64     `json:"controlplane_latency_ms"`
}

// otelConfigCache holds the in-memory config (used when no DB is available in tests).
// In production, config is read/written from the platform_config Postgres table.
var otelConfigCache struct {
	mu  sync.RWMutex
	cfg *OtelExportConfig
}

var selfMonitoringStatus struct {
	mu     sync.RWMutex
	status SelfMonitoringStatus
}

// handleGetOtelConfig handles GET /api/v1/platform/otel-config
func (s *Server) handleGetOtelConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Try Postgres first.
	if s.pool != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var raw []byte
		err := s.pool.QueryRow(ctx,
			`SELECT value FROM platform_config WHERE key = 'otel_export_config'`,
		).Scan(&raw)
		if err == nil {
			var cfg OtelExportConfig
			if err2 := json.Unmarshal(raw, &cfg); err2 == nil {
				// Redact header values — show key names only.
				for k := range cfg.Headers {
					cfg.Headers[k] = "***"
				}
				json.NewEncoder(w).Encode(cfg) //nolint:errcheck
				return
			}
		}
		// No config yet — fall through to return empty config.
	}

	// In-memory cache (test mode or not-yet-configured).
	otelConfigCache.mu.RLock()
	cfg := otelConfigCache.cfg
	otelConfigCache.mu.RUnlock()

	if cfg != nil {
		out := *cfg
		for k := range out.Headers {
			out.Headers[k] = "***"
		}
		json.NewEncoder(w).Encode(out) //nolint:errcheck
		return
	}

	json.NewEncoder(w).Encode(OtelExportConfig{}) //nolint:errcheck
}

// handlePutOtelConfig handles PUT /api/v1/platform/otel-config
func (s *Server) handlePutOtelConfig(w http.ResponseWriter, r *http.Request) {
	var cfg OtelExportConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w,
			`{"type":"https://flexgateway.io/errors/bad-request","title":"Invalid JSON","status":400}`,
			http.StatusBadRequest)
		return
	}

	// Endpoint is required.
	if cfg.Endpoint == "" {
		http.Error(w,
			`{"type":"https://flexgateway.io/errors/validation","title":"endpoint is required","status":400}`,
			http.StatusBadRequest)
		return
	}

	// Endpoint must be HTTPS (credentials in headers would be sent in cleartext over HTTP).
	u, err := url.Parse(cfg.Endpoint)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		http.Error(w,
			`{"type":"https://flexgateway.io/errors/validation","title":"Endpoint must use HTTPS","status":400,"detail":"Plain HTTP is not allowed for OTel export — API keys in headers would be transmitted unencrypted."}`,
			http.StatusBadRequest)
		return
	}

	cfg.UpdatedAt = time.Now().UTC()

	// Persist to Postgres if available.
	if s.pool != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		raw, _ := json.Marshal(cfg)
		_, dbErr := s.pool.Exec(ctx,
			`INSERT INTO platform_config (key, value, updated_at)
			 VALUES ('otel_export_config', $1, NOW())
			 ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = NOW()`,
			raw)
		if dbErr != nil {
			slog.Error("failed to persist otel config", "error", dbErr)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
	} else {
		// Store in-memory (test/no-DB mode).
		otelConfigCache.mu.Lock()
		cfgCopy := cfg
		otelConfigCache.cfg = &cfgCopy
		otelConfigCache.mu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg) //nolint:errcheck
}

// handleGetSelfMonitoring handles GET /api/v1/platform/self-monitoring
func (s *Server) handleGetSelfMonitoring(w http.ResponseWriter, _ *http.Request) {
	selfMonitoringStatus.mu.RLock()
	status := selfMonitoringStatus.status
	selfMonitoringStatus.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status) //nolint:errcheck
}

// StartSelfMonitoring probes gateway and controlplane /healthz every 30 seconds.
// Run this in the server errgroup tied to the lifecycle context.
func (s *Server) StartSelfMonitoring(ctx context.Context, gatewayURL, cpURL string) error {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	client := &http.Client{Timeout: 5 * time.Second}

	probe := func(baseURL string) (bool, int64) {
		start := time.Now()
		resp, err := client.Get(baseURL + "/healthz")
		latency := time.Since(start).Milliseconds()
		if err != nil {
			return false, latency
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK, latency
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			gwOK, gwMs := probe(gatewayURL)
			cpOK, cpMs := probe(cpURL)
			selfMonitoringStatus.mu.Lock()
			selfMonitoringStatus.status = SelfMonitoringStatus{
				GatewayHealthy:      gwOK,
				ControlPlaneHealthy: cpOK,
				LastCheckedAt:       time.Now().UTC(),
				GatewayLatencyMs:    gwMs,
				CPLatencyMs:         cpMs,
			}
			selfMonitoringStatus.mu.Unlock()
			if !gwOK || !cpOK {
				slog.Warn("self-monitoring: unhealthy component",
					"gateway_ok", gwOK,
					"controlplane_ok", cpOK,
				)
			}
		}
	}
}
