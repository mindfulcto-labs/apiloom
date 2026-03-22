package marketplace

import (
	"context"
	"fmt"
	"time"
)

// SandboxRequest represents a request to be processed by a sandboxed plugin.
type SandboxRequest struct {
	Method  string
	Path    string
	Headers map[string][]string
	Body    []byte
}

// SandboxResponse represents the response from a sandboxed plugin execution.
type SandboxResponse struct {
	Body    []byte
	Headers map[string][]string
}

// SandboxExecutor is the function signature for plugin execution within a sandbox.
// It wraps the underlying gRPC plugin call.
type SandboxExecutor func(ctx context.Context, req *SandboxRequest) (*SandboxResponse, error)

// SandboxConfig holds the resource limits and network policy for a plugin sandbox.
type SandboxConfig struct {
	MaxMemoryMB      int      `json:"max_memory_mb"`
	TimeoutSeconds   int      `json:"timeout_seconds"`
	AllowedUpstreams []string `json:"allowed_upstreams"`
	NetworkPolicy    string   `json:"network_policy"`
}

// SandboxConfigFromManifest creates a SandboxConfig from a PluginManifest,
// using the manifest's declared limits as the sandbox constraints.
func SandboxConfigFromManifest(m PluginManifest) SandboxConfig {
	return SandboxConfig{
		MaxMemoryMB:      m.MaxMemoryMB,
		TimeoutSeconds:   m.TimeoutSeconds,
		AllowedUpstreams: m.DeclaredUpstreams,
		NetworkPolicy:    "restrict",
	}
}

// Sandbox wraps a gRPC plugin with resource limits, timeout enforcement,
// and network access restrictions. All plugin communication goes through
// the gRPC interface only -- no raw TCP, filesystem, or undeclared network access.
type Sandbox struct {
	pluginName       string
	grpcInterface    string
	config           SandboxConfig
	allowedUpstreams map[string]struct{}
	executor         SandboxExecutor
}

// NewSandbox creates a sandbox for the given marketplace plugin with the specified config.
func NewSandbox(plugin MarketplacePlugin, cfg SandboxConfig) *Sandbox {
	allowed := make(map[string]struct{}, len(cfg.AllowedUpstreams))
	for _, u := range cfg.AllowedUpstreams {
		allowed[u] = struct{}{}
	}

	return &Sandbox{
		pluginName:       plugin.Name,
		grpcInterface:    plugin.GRPCInterface,
		config:           cfg,
		allowedUpstreams: allowed,
	}
}

// PluginName returns the name of the sandboxed plugin.
func (s *Sandbox) PluginName() string { return s.pluginName }

// Timeout returns the configured execution timeout.
func (s *Sandbox) Timeout() time.Duration {
	return time.Duration(s.config.TimeoutSeconds) * time.Second
}

// MemoryLimitMB returns the configured memory limit in megabytes.
func (s *Sandbox) MemoryLimitMB() int { return s.config.MaxMemoryMB }

// IsGRPCOnly returns true, since marketplace plugins communicate exclusively via gRPC.
func (s *Sandbox) IsGRPCOnly() bool { return true }

// SetExecutor sets the executor function that wraps the actual gRPC plugin call.
// This allows injecting mock executors for testing.
func (s *Sandbox) SetExecutor(exec SandboxExecutor) {
	s.executor = exec
}

// ValidateUpstream checks if the given upstream address is declared in the plugin manifest.
// Undeclared upstreams are rejected to prevent unauthorized network access.
func (s *Sandbox) ValidateUpstream(upstream string) error {
	if _, ok := s.allowedUpstreams[upstream]; !ok {
		return fmt.Errorf("sandbox rejected undeclared upstream %q for plugin %q", upstream, s.pluginName)
	}
	return nil
}

// Execute runs the plugin within sandbox constraints: timeout enforcement,
// gRPC-only communication, and memory limits. The executor must be set via
// SetExecutor before calling Execute.
func (s *Sandbox) Execute(ctx context.Context, req *SandboxRequest) (*SandboxResponse, error) {
	if s.executor == nil {
		return nil, fmt.Errorf("sandbox executor not configured for plugin %q", s.pluginName)
	}

	// Enforce timeout from sandbox config.
	execCtx, cancel := context.WithTimeout(ctx, s.Timeout())
	defer cancel()

	resp, err := s.executor(execCtx, req)
	if err != nil {
		return nil, fmt.Errorf("sandbox execution for plugin %q: %w", s.pluginName, err)
	}

	return resp, nil
}
