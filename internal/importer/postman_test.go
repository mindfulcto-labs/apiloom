package importer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeTempJSON writes a temp JSON file and returns its path.
func writeTempJSON(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "collection.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

const postmanV21Collection = `{
	"info": {
		"name": "Pet Store API",
		"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
	},
	"variable": [
		{"key": "baseUrl", "value": "http://api.petstore.com"}
	],
	"item": [
		{
			"name": "Get All Pets",
			"request": {
				"method": "GET",
				"url": {
					"raw": "{{baseUrl}}/pets",
					"host": ["{{baseUrl}}"],
					"path": ["pets"]
				}
			}
		},
		{
			"name": "Create Pet",
			"request": {
				"method": "POST",
				"url": {
					"raw": "{{baseUrl}}/pets",
					"host": ["{{baseUrl}}"],
					"path": ["pets"]
				}
			}
		}
	]
}`

const postmanNestedFolders = `{
	"info": {
		"name": "Nested API",
		"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
	},
	"variable": [
		{"key": "baseUrl", "value": "http://api.example.com"}
	],
	"item": [
		{
			"name": "Users",
			"item": [
				{
					"name": "Get All",
					"request": {
						"method": "GET",
						"url": {
							"raw": "{{baseUrl}}/users",
							"host": ["{{baseUrl}}"],
							"path": ["users"]
						}
					}
				},
				{
					"name": "Admin",
					"item": [
						{
							"name": "Delete User",
							"request": {
								"method": "DELETE",
								"url": {
									"raw": "{{baseUrl}}/users/admin",
									"host": ["{{baseUrl}}"],
									"path": ["users", "admin"]
								}
							}
						}
					]
				}
			]
		}
	]
}`

const postmanWithAuth = `{
	"info": {
		"name": "Auth API",
		"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
	},
	"variable": [
		{"key": "baseUrl", "value": "http://api.example.com"}
	],
	"item": [
		{
			"name": "Protected Endpoint",
			"request": {
				"method": "GET",
				"url": {
					"raw": "{{baseUrl}}/secret",
					"host": ["{{baseUrl}}"],
					"path": ["secret"]
				},
				"auth": {
					"type": "bearer",
					"bearer": [{"key": "token", "value": "abc123"}]
				}
			}
		}
	]
}`

const postmanV1Collection = `{
	"id": "some-id",
	"name": "Old Collection",
	"order": [],
	"requests": []
}`

const postmanNoBaseURL = `{
	"info": {
		"name": "No Base URL API",
		"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
	},
	"item": [
		{
			"name": "Health",
			"request": {
				"method": "GET",
				"url": {
					"raw": "http://myhost.example.com:8080/health",
					"protocol": "http",
					"host": ["myhost", "example", "com"],
					"port": "8080",
					"path": ["health"]
				}
			}
		}
	]
}`

func TestParsePostman(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		content      string
		wantRoutes   int
		wantBackends int
		wantErr      string
	}{
		{
			name:         "valid v2.1 collection with 2 requests",
			content:      postmanV21Collection,
			wantRoutes:   2,
			wantBackends: 1,
		},
		{
			name:         "nested folders are flattened",
			content:      postmanNestedFolders,
			wantRoutes:   2,
			wantBackends: 1,
		},
		{
			name:    "v1.0 collection returns error",
			content: postmanV1Collection,
			wantErr: "Postman Collection v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeTempJSON(t, tt.content)

			result, err := ParsePostman(path)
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

func TestParsePostman_NestedFolderNames(t *testing.T) {
	t.Parallel()
	path := writeTempJSON(t, postmanNestedFolders)

	result, err := ParsePostman(path)
	require.NoError(t, err)
	require.Len(t, result.Routes, 2)

	names := make(map[string]bool)
	for _, r := range result.Routes {
		names[r.Name] = true
	}
	assert.True(t, names["Users-Get-All"], "expected 'Users-Get-All', got: %v", names)
	assert.True(t, names["Users-Admin-Delete-User"], "expected 'Users-Admin-Delete-User', got: %v", names)
}

func TestParsePostman_BackendFromBaseURL(t *testing.T) {
	t.Parallel()
	path := writeTempJSON(t, postmanV21Collection)

	result, err := ParsePostman(path)
	require.NoError(t, err)
	require.Len(t, result.Backends, 1)
	assert.Equal(t, "api-petstore-com", result.Backends[0].Name)

	var cfg backendCfg
	require.NoError(t, json.Unmarshal(result.Backends[0].Config, &cfg))
	assert.Equal(t, "http://api.petstore.com", cfg.URL)
}

func TestParsePostman_AuthWarnings(t *testing.T) {
	t.Parallel()
	path := writeTempJSON(t, postmanWithAuth)

	result, err := ParsePostman(path)
	require.NoError(t, err)
	require.Len(t, result.Warnings, 1)
	assert.Contains(t, result.Warnings[0], "auth configured")
}

func TestParsePostman_RouteConfig(t *testing.T) {
	t.Parallel()
	path := writeTempJSON(t, postmanV21Collection)

	result, err := ParsePostman(path)
	require.NoError(t, err)
	require.Len(t, result.Routes, 2)

	var cfg map[string]interface{}
	require.NoError(t, json.Unmarshal(result.Routes[0].Config, &cfg))
	assert.NotEmpty(t, cfg["endpoint"])
	assert.NotEmpty(t, cfg["method"])
}

func TestParsePostman_BackendFromRequestURL(t *testing.T) {
	t.Parallel()
	path := writeTempJSON(t, postmanNoBaseURL)

	result, err := ParsePostman(path)
	require.NoError(t, err)
	require.Len(t, result.Backends, 1)

	var cfg backendCfg
	require.NoError(t, json.Unmarshal(result.Backends[0].Config, &cfg))
	assert.Equal(t, "http://myhost.example.com:8080", cfg.URL)
}

func TestParsePostman_FileNotFound(t *testing.T) {
	t.Parallel()
	_, err := ParsePostman("/nonexistent/path/collection.json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading collection file")
}
