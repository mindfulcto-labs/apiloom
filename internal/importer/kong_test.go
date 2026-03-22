package importer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeTempYAML writes a temp YAML file and returns its path.
func writeTempYAML(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "kong.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

const kongValidConfig = `
_format_version: "3.0"
services:
  - name: user-service
    host: api.users.example.com
    port: 443
    protocol: https
    routes:
      - name: get-users
        paths:
          - /users
        methods:
          - GET
      - name: create-user
        paths:
          - /users
        methods:
          - POST
  - name: order-service
    host: api.orders.example.com
    port: 8080
    protocol: http
    routes:
      - name: list-orders
        paths:
          - /orders
        methods:
          - GET
`

const kongWithPlugins = `
_format_version: "3.0"
services:
  - name: auth-service
    host: api.auth.example.com
    port: 443
    protocol: https
    routes:
      - name: login
        paths:
          - /login
        methods:
          - POST
    plugins:
      - name: rate-limiting
        config:
          minute: 100
      - name: key-auth
        config: {}
`

const kongV21Config = `
_format_version: "2.1"
services:
  - name: legacy-service
    host: api.legacy.example.com
    port: 80
    protocol: http
    routes:
      - name: health
        paths:
          - /health
        methods:
          - GET
`

const kongNoFormatVersion = `
services:
  - name: broken-service
    host: api.broken.example.com
    routes:
      - name: test
        paths:
          - /test
`

const kongMultipleRoutes = `
_format_version: "3.0"
services:
  - name: api-service
    host: api.example.com
    port: 443
    protocol: https
    routes:
      - name: route-a
        paths:
          - /a
        methods:
          - GET
      - name: route-b
        paths:
          - /b
        methods:
          - POST
          - PUT
      - name: route-c
        paths:
          - /c
`

func TestParseKong(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		content      string
		wantRoutes   int
		wantBackends int
		wantErr      string
	}{
		{
			name:         "valid v3.0 with 2 services and 3 routes",
			content:      kongValidConfig,
			wantRoutes:   3,
			wantBackends: 2,
		},
		{
			name:         "v2.1 format version is accepted",
			content:      kongV21Config,
			wantRoutes:   1,
			wantBackends: 1,
		},
		{
			name:    "missing format version returns error",
			content: kongNoFormatVersion,
			wantErr: "_format_version",
		},
		{
			name:         "service with multiple routes",
			content:      kongMultipleRoutes,
			wantRoutes:   3,
			wantBackends: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeTempYAML(t, tt.content)

			result, err := ParseKong(path)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Len(t, result.Routes, tt.wantRoutes)
			assert.Len(t, result.Backends, tt.wantBackends)
		})
	}
}

func TestParseKong_BackendURL(t *testing.T) {
	t.Parallel()
	path := writeTempYAML(t, kongValidConfig)

	result, err := ParseKong(path)
	require.NoError(t, err)
	require.Len(t, result.Backends, 2)

	cfgs := make(map[string]backendCfg)
	for _, b := range result.Backends {
		var cfg backendCfg
		require.NoError(t, json.Unmarshal(b.Config, &cfg))
		cfgs[b.Name] = cfg
	}

	assert.Equal(t, "https://api.users.example.com:443", cfgs["user-service"].URL)
	assert.Equal(t, "http://api.orders.example.com:8080", cfgs["order-service"].URL)
}

func TestParseKong_RouteConfig(t *testing.T) {
	t.Parallel()
	path := writeTempYAML(t, kongValidConfig)

	result, err := ParseKong(path)
	require.NoError(t, err)
	require.True(t, len(result.Routes) >= 1)

	var cfg map[string]interface{}
	require.NoError(t, json.Unmarshal(result.Routes[0].Config, &cfg))
	assert.NotEmpty(t, cfg["endpoint"])
	assert.NotEmpty(t, cfg["method"])
}

func TestParseKong_PluginWarnings(t *testing.T) {
	t.Parallel()
	path := writeTempYAML(t, kongWithPlugins)

	result, err := ParseKong(path)
	require.NoError(t, err)
	require.Len(t, result.Warnings, 2)
	assert.Contains(t, result.Warnings[0], "plugin")
	assert.Contains(t, result.Warnings[1], "plugin")
}

func TestParseKong_DefaultMethod(t *testing.T) {
	t.Parallel()
	path := writeTempYAML(t, kongMultipleRoutes)

	result, err := ParseKong(path)
	require.NoError(t, err)

	// route-c has no methods specified, should default to GET
	for _, r := range result.Routes {
		if r.Name == "route-c" {
			var cfg map[string]interface{}
			require.NoError(t, json.Unmarshal(r.Config, &cfg))
			assert.Equal(t, "GET", cfg["method"])
		}
	}
}

func TestParseKong_FileNotFound(t *testing.T) {
	t.Parallel()
	_, err := ParseKong("/nonexistent/path/kong.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading kong config")
}
