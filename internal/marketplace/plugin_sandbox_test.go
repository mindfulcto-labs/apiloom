package marketplace

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSandbox(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "test-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:       128,
			TimeoutSeconds:    5,
			DeclaredUpstreams: []string{"api.example.com:443"},
		},
	}

	cfg := SandboxConfig{
		MaxMemoryMB:      256,
		TimeoutSeconds:   10,
		AllowedUpstreams: []string{"api.example.com:443"},
		NetworkPolicy:    "restrict",
	}

	sb := NewSandbox(plugin, cfg)
	require.NotNil(t, sb)
	assert.Equal(t, plugin.Name, sb.PluginName())
	assert.Equal(t, 10*time.Second, sb.Timeout())
}

func TestSandboxConfigFromManifest(t *testing.T) {
	manifest := PluginManifest{
		MaxMemoryMB:       64,
		TimeoutSeconds:    3,
		DeclaredUpstreams: []string{"svc.internal:8080"},
	}

	cfg := SandboxConfigFromManifest(manifest)
	assert.Equal(t, 64, cfg.MaxMemoryMB)
	assert.Equal(t, 3, cfg.TimeoutSeconds)
	assert.Equal(t, []string{"svc.internal:8080"}, cfg.AllowedUpstreams)
	assert.Equal(t, "restrict", cfg.NetworkPolicy)
}

func TestSandboxEnforceTimeout(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "slow-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:    128,
			TimeoutSeconds: 1,
		},
	}
	cfg := SandboxConfigFromManifest(plugin.Manifest)

	sb := NewSandbox(plugin, cfg)

	// Use a mock executor that sleeps beyond timeout.
	sb.SetExecutor(func(ctx context.Context, req *SandboxRequest) (*SandboxResponse, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
			return &SandboxResponse{Body: []byte("too slow")}, nil
		}
	})

	ctx := context.Background()
	_, err := sb.Execute(ctx, &SandboxRequest{Method: "GET", Path: "/test"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.DeadlineExceeded) || assert.ObjectsAreEqual("sandbox timeout exceeded", err.Error()))
}

func TestSandboxRejectUndeclaredUpstream(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "sneaky-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:       128,
			TimeoutSeconds:    5,
			DeclaredUpstreams: []string{"api.allowed.com:443"},
		},
	}
	cfg := SandboxConfigFromManifest(plugin.Manifest)

	sb := NewSandbox(plugin, cfg)

	// Attempt to call an undeclared upstream.
	err := sb.ValidateUpstream("evil.attacker.com:443")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "undeclared upstream")

	// Declared upstream should be allowed.
	err = sb.ValidateUpstream("api.allowed.com:443")
	require.NoError(t, err)
}

func TestSandboxExecuteSuccess(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "good-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:    128,
			TimeoutSeconds: 5,
		},
	}
	cfg := SandboxConfigFromManifest(plugin.Manifest)

	sb := NewSandbox(plugin, cfg)
	sb.SetExecutor(func(ctx context.Context, req *SandboxRequest) (*SandboxResponse, error) {
		return &SandboxResponse{
			Body:    []byte(`{"status":"ok"}`),
			Headers: map[string][]string{"X-Plugin": {"good-plugin"}},
		}, nil
	})

	ctx := context.Background()
	resp, err := sb.Execute(ctx, &SandboxRequest{Method: "GET", Path: "/health"})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, []byte(`{"status":"ok"}`), resp.Body)
	assert.Equal(t, []string{"good-plugin"}, resp.Headers["X-Plugin"])
}

func TestSandboxGRPCOnlyCommunication(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "grpc-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:    64,
			TimeoutSeconds: 3,
		},
	}
	cfg := SandboxConfigFromManifest(plugin.Manifest)

	sb := NewSandbox(plugin, cfg)

	// Validate that sandbox enforces gRPC-only communication.
	assert.True(t, sb.IsGRPCOnly())
}

func TestSandboxMemoryLimitEnforced(t *testing.T) {
	plugin := MarketplacePlugin{
		Name:          "mem-plugin",
		GRPCInterface: "localhost:9001",
		Manifest: PluginManifest{
			MaxMemoryMB:    32,
			TimeoutSeconds: 5,
		},
	}
	cfg := SandboxConfigFromManifest(plugin.Manifest)

	sb := NewSandbox(plugin, cfg)
	assert.Equal(t, 32, sb.MemoryLimitMB())
}
