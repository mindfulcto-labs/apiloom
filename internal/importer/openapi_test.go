package importer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helper to write a temp YAML file and return its path.
func writeTempSpec(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

const minimalSpec = `
openapi: "3.0.3"
info:
  title: Minimal API
  version: "1.0"
servers:
  - url: http://api.example.com
paths:
  /health:
    get:
      operationId: getHealth
      responses:
        "200":
          description: OK
`

const multiPathSpec = `
openapi: "3.0.3"
info:
  title: Users API
  version: "1.0"
servers:
  - url: http://api.example.com
paths:
  /users:
    get:
      operationId: listUsers
      responses:
        "200":
          description: OK
    post:
      operationId: createUser
      responses:
        "201":
          description: Created
  /users/{id}:
    get:
      operationId: getUser
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK
`

const multiServerSpec = `
openapi: "3.0.3"
info:
  title: Multi Server API
  version: "1.0"
servers:
  - url: http://api.example.com
  - url: https://staging.example.com
paths:
  /items:
    get:
      operationId: listItems
      responses:
        "200":
          description: OK
`

const noOperationIDSpec = `
openapi: "3.0.3"
info:
  title: No OpID API
  version: "1.0"
servers:
  - url: http://api.example.com
paths:
  /users/{id}/orders:
    parameters:
      - name: id
        in: path
        required: true
        schema:
          type: string
    get:
      responses:
        "200":
          description: OK
    delete:
      responses:
        "204":
          description: Deleted
`

const swagger2Spec = `
swagger: "2.0"
info:
  title: Old API
  version: "1.0"
host: api.example.com
basePath: /v1
paths:
  /pets:
    get:
      summary: List pets
      responses:
        200:
          description: OK
`

func TestParseOpenAPI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		spec         string
		wantRoutes   int
		wantBackends int
		wantErr      string
	}{
		{
			name:         "minimal spec with 1 path and 1 server",
			spec:         minimalSpec,
			wantRoutes:   1,
			wantBackends: 1,
		},
		{
			name:         "multi-path spec returns 3 routes and 1 backend",
			spec:         multiPathSpec,
			wantRoutes:   3,
			wantBackends: 1,
		},
		{
			name:         "multiple servers returns multiple backends",
			spec:         multiServerSpec,
			wantRoutes:   1,
			wantBackends: 2,
		},
		{
			name:    "invalid YAML returns error",
			spec:    "not: [valid: yaml: {{{}}}",
			wantErr: "parsing OpenAPI spec",
		},
		{
			name:    "OpenAPI 2.x (Swagger) returns error",
			spec:    swagger2Spec,
			wantErr: "OpenAPI 2.x (Swagger)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeTempSpec(t, tt.spec)

			result, err := ParseOpenAPI(path)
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

func TestParseOpenAPI_RouteNameFromOperationID(t *testing.T) {
	t.Parallel()
	path := writeTempSpec(t, minimalSpec)

	result, err := ParseOpenAPI(path)
	require.NoError(t, err)
	require.Len(t, result.Routes, 1)
	assert.Equal(t, "getHealth", result.Routes[0].Name)
}

func TestParseOpenAPI_RouteNameFromMethodPath(t *testing.T) {
	t.Parallel()
	path := writeTempSpec(t, noOperationIDSpec)

	result, err := ParseOpenAPI(path)
	require.NoError(t, err)
	require.Len(t, result.Routes, 2)

	names := make(map[string]bool)
	for _, r := range result.Routes {
		names[r.Name] = true
	}
	assert.True(t, names["get-users-id-orders"], "expected route name get-users-id-orders, got: %v", names)
	assert.True(t, names["delete-users-id-orders"], "expected route name delete-users-id-orders, got: %v", names)
}

func TestParseOpenAPI_BackendNameFromHost(t *testing.T) {
	t.Parallel()
	path := writeTempSpec(t, minimalSpec)

	result, err := ParseOpenAPI(path)
	require.NoError(t, err)
	require.Len(t, result.Backends, 1)
	assert.Equal(t, "api-example-com", result.Backends[0].Name)
}

func TestParseOpenAPI_RouteConfigContainsExpectedFields(t *testing.T) {
	t.Parallel()
	path := writeTempSpec(t, minimalSpec)

	result, err := ParseOpenAPI(path)
	require.NoError(t, err)
	require.Len(t, result.Routes, 1)

	var cfg map[string]interface{}
	require.NoError(t, json.Unmarshal(result.Routes[0].Config, &cfg))

	assert.Equal(t, "/health", cfg["endpoint"])
	assert.Equal(t, "GET", cfg["method"])
	assert.NotNil(t, cfg["backend"], "route config should contain backend reference")
}

func TestParseOpenAPI_FileNotFound(t *testing.T) {
	t.Parallel()
	_, err := ParseOpenAPI("/nonexistent/path/spec.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading spec file")
}
