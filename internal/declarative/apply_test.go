package declarative

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAPIClient records calls made by Apply.
type mockAPIClient struct {
	routes   []RouteManifest
	backends []BackendManifest

	createdRoutes   []RouteManifest
	updatedRoutes   []RouteManifest
	deletedRouteIDs []string

	createdBackends   []BackendManifest
	updatedBackends   []BackendManifest
	deletedBackendIDs []string

	failOn string // set to "create-route" etc. to simulate errors
}

func (m *mockAPIClient) ListRoutes(_ context.Context) ([]RouteManifest, error) {
	return m.routes, nil
}

func (m *mockAPIClient) ListBackends(_ context.Context) ([]BackendManifest, error) {
	return m.backends, nil
}

func (m *mockAPIClient) CreateRoute(_ context.Context, route RouteManifest) error {
	if m.failOn == "create-route" {
		return fmt.Errorf("simulated create-route failure")
	}
	m.createdRoutes = append(m.createdRoutes, route)
	return nil
}

func (m *mockAPIClient) UpdateRoute(_ context.Context, name string, route RouteManifest) error {
	if m.failOn == "update-route" {
		return fmt.Errorf("simulated update-route failure")
	}
	m.updatedRoutes = append(m.updatedRoutes, route)
	return nil
}

func (m *mockAPIClient) DeleteRoute(_ context.Context, name string) error {
	if m.failOn == "delete-route" {
		return fmt.Errorf("simulated delete-route failure")
	}
	m.deletedRouteIDs = append(m.deletedRouteIDs, name)
	return nil
}

func (m *mockAPIClient) CreateBackend(_ context.Context, backend BackendManifest) error {
	if m.failOn == "create-backend" {
		return fmt.Errorf("simulated create-backend failure")
	}
	m.createdBackends = append(m.createdBackends, backend)
	return nil
}

func (m *mockAPIClient) UpdateBackend(_ context.Context, name string, backend BackendManifest) error {
	if m.failOn == "update-backend" {
		return fmt.Errorf("simulated update-backend failure")
	}
	m.updatedBackends = append(m.updatedBackends, backend)
	return nil
}

func (m *mockAPIClient) DeleteBackend(_ context.Context, name string) error {
	if m.failOn == "delete-backend" {
		return fmt.Errorf("simulated delete-backend failure")
	}
	m.deletedBackendIDs = append(m.deletedBackendIDs, name)
	return nil
}

func TestApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		manifest        *GatewayManifest
		existingRoutes  []RouteManifest
		existingBkends  []BackendManifest
		wantCreatedR    int
		wantUpdatedR    int
		wantDeletedR    int
		wantCreatedB    int
		wantUpdatedB    int
		wantDeletedB    int
	}{
		{
			name: "creates new routes and backends",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
					},
					Backends: []BackendManifest{
						{Name: "backend-a", Config: map[string]interface{}{"host": "http://a.com"}},
					},
				},
			},
			wantCreatedR: 1,
			wantCreatedB: 1,
		},
		{
			name: "updates changed routes",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a-v2"}},
					},
				},
			},
			existingRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			wantUpdatedR: 1,
		},
		{
			name: "deletes routes not in desired",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{},
			},
			existingRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			wantDeletedR: 1,
		},
		{
			name: "idempotent - no changes when state matches",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
					},
					Backends: []BackendManifest{
						{Name: "backend-a", Config: map[string]interface{}{"host": "http://a.com"}},
					},
				},
			},
			existingRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			existingBkends: []BackendManifest{
				{Name: "backend-a", Config: map[string]interface{}{"host": "http://a.com"}},
			},
			wantCreatedR: 0,
			wantUpdatedR: 0,
			wantDeletedR: 0,
			wantCreatedB: 0,
			wantUpdatedB: 0,
			wantDeletedB: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := &mockAPIClient{
				routes:   tt.existingRoutes,
				backends: tt.existingBkends,
			}

			result, err := Apply(context.Background(), client, tt.manifest)
			require.NoError(t, err)
			require.NotNil(t, result)

			assert.Equal(t, tt.wantCreatedR, len(client.createdRoutes), "created routes")
			assert.Equal(t, tt.wantUpdatedR, len(client.updatedRoutes), "updated routes")
			assert.Equal(t, tt.wantDeletedR, len(client.deletedRouteIDs), "deleted routes")
			assert.Equal(t, tt.wantCreatedB, len(client.createdBackends), "created backends")
			assert.Equal(t, tt.wantUpdatedB, len(client.updatedBackends), "updated backends")
			assert.Equal(t, tt.wantDeletedB, len(client.deletedBackendIDs), "deleted backends")

			assert.Equal(t, tt.wantCreatedR+tt.wantCreatedB, result.Created)
			assert.Equal(t, tt.wantUpdatedR+tt.wantUpdatedB, result.Updated)
			assert.Equal(t, tt.wantDeletedR+tt.wantDeletedB, result.Deleted)
		})
	}
}

func TestApplyCollectsErrors(t *testing.T) {
	t.Parallel()

	client := &mockAPIClient{
		failOn: "create-route",
	}

	manifest := &GatewayManifest{
		Spec: ManifestSpec{
			Routes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
		},
	}

	result, err := Apply(context.Background(), client, manifest)
	require.NoError(t, err) // Apply itself should not error, it collects errors
	require.NotNil(t, result)
	assert.Len(t, result.Errors, 1)
}
