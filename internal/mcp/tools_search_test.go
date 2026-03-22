package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSearchMockAPI(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var callCount atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)

		switch r.URL.Path {
		case "/api/v1/routes":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":"r1","name":"users-api","path":"/api/users"},{"id":"r2","name":"orders-api","path":"/api/orders"}],"has_more":false}`))
		case "/api/v1/backends":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":"b1","name":"user-service","host":"users.internal"},{"id":"b2","name":"order-service","host":"orders.internal"}],"has_more":false}`))
		case "/api/v1/consumers":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":"c1","name":"mobile-app","email":"dev@example.com"},{"id":"c2","name":"web-dashboard","email":"web@example.com"}],"has_more":false}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	t.Cleanup(srv.Close)
	return srv, &callCount
}

func TestSearchAll(t *testing.T) {
	srv, callCount := setupSearchMockAPI(t)
	reg := NewRegistry()
	RegisterSearchTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"query":"user"}`
	result, err := reg.Call(context.Background(), "search", json.RawMessage(args))
	require.NoError(t, err)

	// Should have called all 3 endpoints in parallel.
	assert.Equal(t, int32(3), callCount.Load())

	var sr searchResults
	require.NoError(t, json.Unmarshal(result, &sr))
	assert.Equal(t, "user", sr.Query)

	// Routes: "users-api" matches "user".
	assert.NotNil(t, sr.Routes)
	var routes []json.RawMessage
	require.NoError(t, json.Unmarshal(sr.Routes, &routes))
	assert.Len(t, routes, 1)

	// Backends: "user-service" and "users.internal" match "user".
	assert.NotNil(t, sr.Backends)
	var backends []json.RawMessage
	require.NoError(t, json.Unmarshal(sr.Backends, &backends))
	assert.Len(t, backends, 1)

	// Consumers: none match "user".
	assert.NotNil(t, sr.Consumers)
	var consumers []json.RawMessage
	require.NoError(t, json.Unmarshal(sr.Consumers, &consumers))
	assert.Len(t, consumers, 0)
}

func TestSearchByType(t *testing.T) {
	srv, callCount := setupSearchMockAPI(t)
	reg := NewRegistry()
	RegisterSearchTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"query":"order","type":"routes"}`
	result, err := reg.Call(context.Background(), "search", json.RawMessage(args))
	require.NoError(t, err)

	// Only routes endpoint called.
	assert.Equal(t, int32(1), callCount.Load())

	var sr searchResults
	require.NoError(t, json.Unmarshal(result, &sr))
	assert.NotNil(t, sr.Routes)
	assert.Nil(t, sr.Backends)
	assert.Nil(t, sr.Consumers)

	var routes []json.RawMessage
	require.NoError(t, json.Unmarshal(sr.Routes, &routes))
	assert.Len(t, routes, 1) // "orders-api" matches "order"
}

func TestSearchMissingQuery(t *testing.T) {
	srv, _ := setupSearchMockAPI(t)
	reg := NewRegistry()
	RegisterSearchTools(reg, srv.Client(), srv.URL, "test-org")

	_, err := reg.Call(context.Background(), "search", json.RawMessage(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "query is required")
}
