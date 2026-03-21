package declarative

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestGatewayManifestYAMLRoundTrip(t *testing.T) {
	t.Parallel()

	original := &GatewayManifest{
		APIVersion: "flexgateway/v1",
		Kind:       "GatewayConfig",
		Metadata: ManifestMetadata{
			Organization: "acme-corp",
		},
		Spec: ManifestSpec{
			Routes: []RouteManifest{
				{
					Name:   "get-users",
					Config: map[string]interface{}{"endpoint": "/users", "method": "GET"},
				},
			},
			Backends: []BackendManifest{
				{
					Name:   "users-api",
					Config: map[string]interface{}{"host": "https://api.example.com"},
				},
			},
		},
	}

	data, err := yaml.Marshal(original)
	require.NoError(t, err)

	var roundTripped GatewayManifest
	err = yaml.Unmarshal(data, &roundTripped)
	require.NoError(t, err)

	assert.Equal(t, original.APIVersion, roundTripped.APIVersion)
	assert.Equal(t, original.Kind, roundTripped.Kind)
	assert.Equal(t, original.Metadata.Organization, roundTripped.Metadata.Organization)
	assert.Len(t, roundTripped.Spec.Routes, 1)
	assert.Equal(t, "get-users", roundTripped.Spec.Routes[0].Name)
	assert.Len(t, roundTripped.Spec.Backends, 1)
	assert.Equal(t, "users-api", roundTripped.Spec.Backends[0].Name)
}

func TestDiff(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		desired        *GatewayManifest
		actualRoutes   []RouteManifest
		actualBackends []BackendManifest
		wantCreates    int
		wantUpdates    int
		wantDeletes    int
	}{
		{
			name: "empty actual with 2 desired routes returns 2 creates",
			desired: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
						{Name: "route-b", Config: map[string]interface{}{"endpoint": "/b"}},
					},
				},
			},
			actualRoutes:   nil,
			actualBackends: nil,
			wantCreates:    2,
			wantUpdates:    0,
			wantDeletes:    0,
		},
		{
			name: "matching route same name and config returns 0 entries",
			desired: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
					},
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			actualBackends: nil,
			wantCreates:    0,
			wantUpdates:    0,
			wantDeletes:    0,
		},
		{
			name: "route with changed config returns 1 update",
			desired: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a-v2"}},
					},
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			actualBackends: nil,
			wantCreates:    0,
			wantUpdates:    1,
			wantDeletes:    0,
		},
		{
			name: "actual route not in desired returns 1 delete",
			desired: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: nil,
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			actualBackends: nil,
			wantCreates:    0,
			wantUpdates:    0,
			wantDeletes:    1,
		},
		{
			name: "mixed creates updates and deletes for backends",
			desired: &GatewayManifest{
				Spec: ManifestSpec{
					Backends: []BackendManifest{
						{Name: "new-backend", Config: map[string]interface{}{"host": "http://new.example.com"}},
						{Name: "updated-backend", Config: map[string]interface{}{"host": "http://updated.example.com"}},
					},
				},
			},
			actualRoutes: nil,
			actualBackends: []BackendManifest{
				{Name: "updated-backend", Config: map[string]interface{}{"host": "http://old.example.com"}},
				{Name: "deleted-backend", Config: map[string]interface{}{"host": "http://deleted.example.com"}},
			},
			wantCreates: 1,
			wantUpdates: 1,
			wantDeletes: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := Diff(tt.desired, tt.actualRoutes, tt.actualBackends)
			require.NotNil(t, result)

			var creates, updates, deletes int
			for _, e := range result.Entries {
				switch e.Action {
				case DiffCreate:
					creates++
				case DiffUpdate:
					updates++
				case DiffDelete:
					deletes++
				}
			}

			assert.Equal(t, tt.wantCreates, creates, "creates")
			assert.Equal(t, tt.wantUpdates, updates, "updates")
			assert.Equal(t, tt.wantDeletes, deletes, "deletes")
		})
	}
}
