package terraform

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProviderReturnsNonNil(t *testing.T) {
	p := Provider()
	require.NotNil(t, p)
}

func TestNewProviderAlias(t *testing.T) {
	p := NewProvider()
	require.NotNil(t, p)
}

func TestProviderHasExpectedResources(t *testing.T) {
	p := Provider()

	expected := []string{
		"flexgateway_route",
		"flexgateway_backend",
		"flexgateway_consumer",
	}

	for _, name := range expected {
		_, ok := p.ResourcesMap[name]
		require.True(t, ok, "missing resource: %s", name)
	}
}

func TestProviderSchemaHasRequiredFields(t *testing.T) {
	p := Provider()

	require.Contains(t, p.Schema, "api_url")
	require.Contains(t, p.Schema, "org_id")
	require.Contains(t, p.Schema, "api_key")

	require.True(t, p.Schema["org_id"].Required, "org_id should be required")
	require.True(t, p.Schema["api_key"].Sensitive, "api_key should be sensitive")
}

func TestResourceRouteSchema(t *testing.T) {
	r := ResourceRoute()
	require.NotNil(t, r)

	s := r.Schema
	require.Contains(t, s, "name")
	require.True(t, s["name"].Required, "name should be required")
	require.True(t, s["name"].ForceNew, "name should be ForceNew")
	require.Contains(t, s, "config")
	require.True(t, s["config"].Required, "config should be required")
	require.Contains(t, s, "metadata")
}

func TestResourceBackendSchema(t *testing.T) {
	r := ResourceBackend()
	require.NotNil(t, r)

	s := r.Schema
	require.Contains(t, s, "name")
	require.True(t, s["name"].Required)
	require.Contains(t, s, "config")
	require.Contains(t, s, "metadata")
}

func TestResourceConsumerSchema(t *testing.T) {
	r := ResourceConsumer()
	require.NotNil(t, r)

	s := r.Schema
	require.Contains(t, s, "name")
	require.True(t, s["name"].Required)
	require.Contains(t, s, "org")
	require.True(t, s["org"].Required)
	require.Contains(t, s, "rate_limit")
}

func TestCRUDStubsReturnNotImplemented(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
	}{
		{"route_create", func() error { return routeCreate(nil, nil) }},
		{"route_read", func() error { return routeRead(nil, nil) }},
		{"route_update", func() error { return routeUpdate(nil, nil) }},
		{"route_delete", func() error { return routeDelete(nil, nil) }},
		{"backend_create", func() error { return backendCreate(nil, nil) }},
		{"backend_read", func() error { return backendRead(nil, nil) }},
		{"backend_update", func() error { return backendUpdate(nil, nil) }},
		{"backend_delete", func() error { return backendDelete(nil, nil) }},
		{"consumer_create", func() error { return consumerCreate(nil, nil) }},
		{"consumer_read", func() error { return consumerRead(nil, nil) }},
		{"consumer_update", func() error { return consumerUpdate(nil, nil) }},
		{"consumer_delete", func() error { return consumerDelete(nil, nil) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn()
			require.Error(t, err)
			require.Contains(t, err.Error(), "not implemented")
		})
	}
}
