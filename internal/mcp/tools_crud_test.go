package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAPI creates an httptest server that records requests and returns canned responses.
type requestLog struct {
	Method string
	Path   string
	Body   string
}

func setupMockAPI(t *testing.T) (*httptest.Server, *[]requestLog) {
	t.Helper()
	var log []requestLog

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := ""
		if r.Body != nil {
			b := make([]byte, 10<<10)
			n, _ := r.Body.Read(b)
			body = string(b[:n])
		}
		log = append(log, requestLog{Method: r.Method, Path: r.URL.RequestURI(), Body: body})

		// Check org header.
		assert.Equal(t, "test-org", r.Header.Get("X-Organization-ID"))

		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/routes":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":"r1","name":"test-route"}],"has_more":false}`))
		case r.Method == "GET" && r.URL.Path == "/api/v1/routes/r1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"r1","name":"test-route"}`))
		case r.Method == "POST" && r.URL.Path == "/api/v1/routes":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"r2","name":"new-route"}`))
		case r.Method == "PUT" && r.URL.Path == "/api/v1/routes/r1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"r1","name":"updated-route"}`))
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/routes/r1":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "POST" && r.URL.Path == "/api/v1/import/openapi":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"imported":3}`))
		case r.Method == "GET" && r.URL.Path == "/api/v1/consumers":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":"c1","name":"test-consumer"}],"has_more":false}`))
		case r.Method == "POST" && r.URL.Path == "/api/v1/consumers/c1/keys":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"key":"fgk_abc123","api_key":{"id":"k1"}}`))
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/consumers/c1/keys/k1":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))

	t.Cleanup(srv.Close)
	return srv, &log
}

func TestToolListRoutes(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	result, err := reg.Call(context.Background(), "list-routes", json.RawMessage(`{"limit":10}`))
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Len(t, *log, 1)
	assert.Equal(t, "GET", (*log)[0].Method)
	assert.Contains(t, (*log)[0].Path, "/api/v1/routes")
	assert.Contains(t, (*log)[0].Path, "limit=10")
}

func TestToolGetRoute(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	result, err := reg.Call(context.Background(), "get-route", json.RawMessage(`{"id":"r1"}`))
	require.NoError(t, err)
	assert.Contains(t, string(result), "test-route")

	assert.Equal(t, "GET", (*log)[0].Method)
	assert.Equal(t, "/api/v1/routes/r1", (*log)[0].Path)
}

func TestToolCreateRoute(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"name":"new-route","config":{"endpoint":"/test"}}`
	result, err := reg.Call(context.Background(), "create-route", json.RawMessage(args))
	require.NoError(t, err)
	assert.Contains(t, string(result), "new-route")

	assert.Equal(t, "POST", (*log)[0].Method)
	assert.Equal(t, "/api/v1/routes", (*log)[0].Path)
	assert.Contains(t, (*log)[0].Body, "new-route")
}

func TestToolUpdateRoute(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"id":"r1","name":"updated-route","config":{"endpoint":"/v2"}}`
	result, err := reg.Call(context.Background(), "update-route", json.RawMessage(args))
	require.NoError(t, err)
	assert.Contains(t, string(result), "updated-route")

	assert.Equal(t, "PUT", (*log)[0].Method)
	assert.Equal(t, "/api/v1/routes/r1", (*log)[0].Path)
}

func TestToolDeleteRoute(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	result, err := reg.Call(context.Background(), "delete-route", json.RawMessage(`{"id":"r1"}`))
	require.NoError(t, err)
	assert.Contains(t, string(result), "ok")

	assert.Equal(t, "DELETE", (*log)[0].Method)
	assert.Equal(t, "/api/v1/routes/r1", (*log)[0].Path)
}

func TestToolImportOpenAPI(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"url":"https://example.com/openapi.json"}`
	result, err := reg.Call(context.Background(), "import-openapi", json.RawMessage(args))
	require.NoError(t, err)
	assert.Contains(t, string(result), "imported")

	assert.Equal(t, "POST", (*log)[0].Method)
	assert.Equal(t, "/api/v1/import/openapi", (*log)[0].Path)
}

func TestToolListConsumers(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	result, err := reg.Call(context.Background(), "list-consumers", json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, string(result), "test-consumer")

	assert.Equal(t, "GET", (*log)[0].Method)
	assert.Contains(t, (*log)[0].Path, "/api/v1/consumers")
}

func TestToolManageConsumerKeys_Create(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"action":"create","consumer_id":"c1"}`
	result, err := reg.Call(context.Background(), "manage-consumer-keys", json.RawMessage(args))
	require.NoError(t, err)
	assert.Contains(t, string(result), "fgk_abc123")

	assert.Equal(t, "POST", (*log)[0].Method)
	assert.Equal(t, "/api/v1/consumers/c1/keys", (*log)[0].Path)
}

func TestToolManageConsumerKeys_Revoke(t *testing.T) {
	srv, log := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"action":"revoke","consumer_id":"c1","key_id":"k1"}`
	result, err := reg.Call(context.Background(), "manage-consumer-keys", json.RawMessage(args))
	require.NoError(t, err)
	assert.Contains(t, string(result), "ok")

	assert.Equal(t, "DELETE", (*log)[0].Method)
	assert.Equal(t, "/api/v1/consumers/c1/keys/k1", (*log)[0].Path)
}

func TestToolManageConsumerKeys_InvalidAction(t *testing.T) {
	srv, _ := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	args := `{"action":"invalid","consumer_id":"c1"}`
	_, err := reg.Call(context.Background(), "manage-consumer-keys", json.RawMessage(args))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "action must be")
}

func TestToolGetRoute_MissingID(t *testing.T) {
	srv, _ := setupMockAPI(t)
	reg := NewRegistry()
	RegisterCRUDTools(reg, srv.Client(), srv.URL, "test-org")

	_, err := reg.Call(context.Background(), "get-route", json.RawMessage(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "id is required")
}
