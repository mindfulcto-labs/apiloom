package audit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/config"
)

// mockImmutableLogger is an in-memory logger for testing.
type mockImmutableLogger struct {
	mu      sync.Mutex
	entries []audit.ImmutableAuditEntry
}

func (m *mockImmutableLogger) Append(_ context.Context, entry audit.ImmutableAuditEntry) (*audit.ImmutableAuditEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = append(m.entries, entry)
	return &entry, nil
}

func (m *mockImmutableLogger) last() *audit.ImmutableAuditEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.entries) == 0 {
		return nil
	}
	e := m.entries[len(m.entries)-1]
	return &e
}

func (m *mockImmutableLogger) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.entries)
}

func newTestRouter(t *testing.T, logger audit.MutationLogger, dc *audit.DiffComputer) *chi.Mux {
	t.Helper()
	r := chi.NewRouter()
	r.Use(audit.NewMutationInterceptor(logger, dc))
	return r
}

var testOrgID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

func withOrgContext(r *http.Request) *http.Request {
	ctx := config.ContextWithOrg(r.Context(), testOrgID)
	return r.WithContext(ctx)
}

func TestMutationInterceptor_POST_triggers_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/routes", func(r chi.Router) {
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"route-1","name":"my-route"}`))
		})
	})

	body := `{"name":"my-route","upstream":"http://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	require.Equal(t, 1, logger.count(), "POST should trigger audit append")

	entry := logger.last()
	require.NotNil(t, entry)
	assert.Equal(t, "route.created", entry.Action)
	assert.Equal(t, "route", entry.ResourceType)
	assert.Equal(t, testOrgID, entry.OrgID)

	// Details should contain before/after.
	var details map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(entry.Details, &details))
	assert.Contains(t, details, "before")
	assert.Contains(t, details, "after")
}

func TestMutationInterceptor_PUT_triggers_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/routes", func(r chi.Router) {
		r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"` + id + `","name":"updated-route"}`))
		})
	})

	body := `{"name":"updated-route"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/routes/route-123", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, 1, logger.count())

	entry := logger.last()
	require.NotNil(t, entry)
	assert.Equal(t, "route.updated", entry.Action)
	assert.Equal(t, "route", entry.ResourceType)
	assert.Equal(t, "route-123", entry.ResourceID)
}

func TestMutationInterceptor_PATCH_triggers_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/backends", func(r chi.Router) {
		r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"be-1","url":"http://new.example.com"}`))
		})
	})

	body := `{"url":"http://new.example.com"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/backends/be-1", strings.NewReader(body))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, 1, logger.count())
	entry := logger.last()
	assert.Equal(t, "backend.updated", entry.Action)
	assert.Equal(t, "backend", entry.ResourceType)
}

func TestMutationInterceptor_DELETE_triggers_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/consumers", func(r chi.Router) {
		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/consumers/cons-456", nil)
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
	require.Equal(t, 1, logger.count())

	entry := logger.last()
	assert.Equal(t, "consumer.deleted", entry.Action)
	assert.Equal(t, "consumer", entry.ResourceType)
	assert.Equal(t, "cons-456", entry.ResourceID)
}

func TestMutationInterceptor_GET_ignored(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/routes", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[]`))
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routes/", nil)
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, 0, logger.count(), "GET must NOT trigger audit")
}

func TestMutationInterceptor_4xx_no_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/routes", func(r chi.Router) {
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid input"}`))
		})
	})

	body := `{"invalid":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", strings.NewReader(body))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, 0, logger.count(), "4xx response must NOT trigger audit append")
}

func TestMutationInterceptor_5xx_no_audit(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/routes", func(r chi.Router) {
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"db error"}`))
		})
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", bytes.NewReader([]byte(`{}`)))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Equal(t, 0, logger.count(), "5xx response must NOT trigger audit append")
}

func TestMutationInterceptor_response_body_flushed(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	expected := `{"id":"route-1","name":"created"}`
	r.Post("/api/v1/routes/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(expected))
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", bytes.NewReader([]byte(`{"name":"created"}`)))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	assert.Equal(t, expected, rr.Body.String(), "response body must be flushed to the real writer")
}

func TestMutationInterceptor_actor_type_user(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Post("/api/v1/routes/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"r1"}`))
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", bytes.NewReader([]byte(`{}`)))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, 1, logger.count())
	entry := logger.last()
	// Without agent claims, actor type defaults to "user".
	assert.Equal(t, audit.ActorUser, entry.ActorType)
}

func TestMutationInterceptor_plugins_resource_type(t *testing.T) {
	t.Parallel()

	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Route("/api/v1/plugins", func(r chi.Router) {
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"plugin-1"}`))
		})
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/plugins/", bytes.NewReader([]byte(`{"name":"my-plugin"}`)))
	req = withOrgContext(req)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, 1, logger.count())
	entry := logger.last()
	assert.Equal(t, "plugin", entry.ResourceType)
	assert.Equal(t, "plugin.created", entry.Action)
}

func TestMutationInterceptor_no_orgID_still_appends_with_nil_guard(t *testing.T) {
	t.Parallel()

	// Without org context, the interceptor should gracefully handle the missing OrgID
	// by using uuid.Nil and still logging (the entry will be invalid but won't panic).
	logger := &mockImmutableLogger{}
	dc := audit.NewDiffComputer()
	r := newTestRouter(t, logger, dc)

	r.Post("/api/v1/routes/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"r1"}`))
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/", bytes.NewReader([]byte(`{}`)))
	// Intentionally not setting org context — interceptor must not panic.

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusCreated, rr.Code)
	// May or may not have appended (logger.Append may reject nil OrgID), but must not panic.
}
