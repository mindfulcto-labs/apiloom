package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/authz"
	"github.com/flexgateway/flexgateway/internal/config"
)

// authzTestOrgID is a fixed org UUID for authz middleware tests.
var authzTestOrgID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// withOrgContext injects the org ID into the request context.
func withOrgContext(r *http.Request, orgID uuid.UUID) *http.Request {
	ctx := config.ContextWithOrg(r.Context(), orgID)
	return r.WithContext(ctx)
}

// okHandler is a downstream handler that returns 200.
var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

func TestPerRequestAuthzMiddleware(t *testing.T) {
	t.Parallel()

	t.Run("GET request bypasses authz and passes through", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("HEAD request bypasses authz and passes through", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		req := httptest.NewRequest(http.MethodHead, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("OPTIONS request bypasses authz and passes through", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		req := httptest.NewRequest(http.MethodOptions, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("POST with no X-User-ID header returns 403", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		// No X-User-ID header.
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("POST with valid user + valid org + stub authorizer passes through", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		req.Header.Set("X-User-ID", "user-abc")
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("DELETE with Allowed=false returns 403 with problem JSON", func(t *testing.T) {
		t.Parallel()
		// Use a mock authorizer that always denies.
		mock := &mockDenyAuthorizer{}
		mw := PerRequestAuthzMiddleware(mock)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/consumers/abc-123", nil)
		req = withOrgContext(req, authzTestOrgID)
		req.Header.Set("X-User-ID", "user-abc")
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")

		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, float64(403), body["status"])
	})

	t.Run("POST where authorizer returns error -> 500 (fail-closed)", func(t *testing.T) {
		t.Parallel()
		mock := &mockErrorAuthorizer{}
		mw := PerRequestAuthzMiddleware(mock)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		req.Header.Set("X-User-ID", "user-abc")
		rec := httptest.NewRecorder()

		mw(okHandler).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("AuthzResult stored in context after successful check", func(t *testing.T) {
		t.Parallel()
		stub := authz.NewStubAuthorizer(nil)
		mw := PerRequestAuthzMiddleware(stub)

		var capturedResult authz.AuthzResult
		var capturedOk bool
		captureHandler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			capturedResult, capturedOk = authz.GrantFromContext(r.Context())
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/routes", nil)
		req = withOrgContext(req, authzTestOrgID)
		req.Header.Set("X-User-ID", "user-abc")
		rec := httptest.NewRecorder()

		mw(captureHandler).ServeHTTP(rec, req)
		require.True(t, capturedOk, "AuthzResult should be in context")
		assert.True(t, capturedResult.Allowed)
	})
}

func TestResourceFromPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path     string
		expected string
	}{
		{"/api/v1/routes", "route"},
		{"/api/v1/routes/abc-123", "route"},
		{"/api/v1/consumers", "consumer"},
		{"/api/v1/backends", "backend"},
		{"/api/v1/agents", "agent"},
		{"/api/v1/plugins", "plugin"},
		{"/api/v1/webhooks", "webhook"},
		{"/api/v1/unknown-path", "resource"},
		{"/api/v1/", "resource"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			got := resourceFromPath(tt.path)
			assert.Equal(t, tt.expected, got)
		})
	}
}

// mockDenyAuthorizer always returns Allowed=false.
type mockDenyAuthorizer struct{}

func (m *mockDenyAuthorizer) Check(_ context.Context, _ authz.AuthzRequest) (authz.AuthzResult, error) {
	return authz.AuthzResult{Allowed: false, Reason: "mock deny"}, nil
}

// mockErrorAuthorizer always returns an error.
type mockErrorAuthorizer struct{}

func (m *mockErrorAuthorizer) Check(_ context.Context, _ authz.AuthzRequest) (authz.AuthzResult, error) {
	return authz.AuthzResult{}, fmt.Errorf("mock authorizer error")
}
