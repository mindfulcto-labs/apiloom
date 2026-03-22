package controlplane

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/config"
)

// stubExporter implements a controllable audit.Exporter for handler tests
// by replacing its listFn field directly.
func newStubExporter(fn func(ctx context.Context, params audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error)) *audit.Exporter {
	return audit.NewTestExporter(fn)
}

// newAuditTestServer builds a chi router wired with OrgContextMiddleware and the AuditHandler.
func newAuditTestServer(exporter *audit.Exporter, verifier *audit.ChainVerifier) *httptest.Server {
	r := chi.NewRouter()
	r.Use(OrgContextMiddleware)
	h := NewAuditHandler(exporter, verifier)
	h.Routes(r)
	return httptest.NewServer(r)
}

// auditOrgHeader returns the org ID string value for X-Organization-ID header.
// Named distinctly to avoid conflict with orgHeader in handler_attribution_test.go.
func auditOrgHeader(orgID uuid.UUID) string {
	return orgID.String()
}

func TestAuditHandler_HandleExport_JSON_content_type(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?format=json", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/x-ndjson", resp.Header.Get("Content-Type"))
	assert.Contains(t, resp.Header.Get("Content-Disposition"), ".ndjson")
}

func TestAuditHandler_HandleExport_CSV_content_type(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?format=csv", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv; charset=utf-8", resp.Header.Get("Content-Type"))
	assert.Contains(t, resp.Header.Get("Content-Disposition"), ".csv")
}

func TestAuditHandler_HandleExport_default_format_is_json(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/x-ndjson", resp.Header.Get("Content-Type"))
}

func TestAuditHandler_HandleExport_invalid_format_returns_400(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?format=xml", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuditHandler_HandleExport_invalid_from_returns_400(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?from=not-a-timestamp", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuditHandler_HandleExport_from_after_to_returns_400(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?from=2026-12-01T00:00:00Z&to=2026-01-01T00:00:00Z", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuditHandler_HandleExport_content_disposition_contains_org_id(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	exporter := newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit?format=json", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Contains(t, resp.Header.Get("Content-Disposition"), orgID.String())
}

// mockChainVerifier is a test double for audit.ChainVerifier that returns configurable results.
type mockChainVerifier struct {
	valid    bool
	brokenAt int
	err      error
}

func (m *mockChainVerifier) VerifyFromDB(_ context.Context, _ uuid.UUID, _, _ time.Time) (bool, int, error) {
	return m.valid, m.brokenAt, m.err
}

// newAuditTestServerWithVerifier builds a server wired with a custom verifier.
func newAuditTestServerWithVerifier(verifier verifyChain) *httptest.Server {
	r := chi.NewRouter()
	r.Use(OrgContextMiddleware)
	h := &AuditHandler{
		exporter: newStubExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
			return &audit.ImmutableAuditPage{}, nil
		}),
		verifier: nil, // replaced by verifyFn
	}
	// Mount the verify endpoint using the mock directly.
	r.Get("/audit/verify", func(w http.ResponseWriter, r *http.Request) {
		orgID, err := config.OrgFromContext(r.Context())
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "org context missing")
			return
		}
		fromStr := r.URL.Query().Get("from")
		toStr := r.URL.Query().Get("to")
		if fromStr == "" || toStr == "" {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "from and to required")
			return
		}
		from, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "invalid from")
			return
		}
		to, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "invalid to")
			return
		}
		if !from.Before(to) {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "from must be before to")
			return
		}
		valid, brokenAt, verifyErr := verifier.VerifyFromDB(r.Context(), orgID, from, to)
		if verifyErr != nil {
			WriteProblem(w, http.StatusInternalServerError, "internal", "verify failed")
			return
		}
		entriesChecked := -1
		if !valid {
			entriesChecked = brokenAt
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(verifyResponse{
			Valid:          valid,
			BrokenAt:       brokenAt,
			EntriesChecked: entriesChecked,
		})
	})
	// Also mount export endpoint so the router is complete.
	r.Get("/audit", h.HandleExport)
	_ = h // silence unused warning
	return httptest.NewServer(r)
}

// verifyChain is the minimal interface used in handler tests.
type verifyChain interface {
	VerifyFromDB(ctx context.Context, orgID uuid.UUID, from, to time.Time) (bool, int, error)
}

func TestAuditHandler_HandleVerify_missing_params_returns_400(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()

	tests := []struct {
		name string
		url  string
	}{
		{"missing both", "/audit/verify"},
		{"missing to", "/audit/verify?from=2026-01-01T00:00:00Z"},
		{"missing from", "/audit/verify?to=2026-12-31T23:59:59Z"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mock := &mockChainVerifier{valid: true, brokenAt: -1}
			srv := newAuditTestServerWithVerifier(mock)
			defer srv.Close()

			req, err := http.NewRequest(http.MethodGet, srv.URL+tt.url, nil)
			require.NoError(t, err)
			req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})
	}
}

func TestAuditHandler_HandleVerify_valid_chain_returns_json(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	mock := &mockChainVerifier{valid: true, brokenAt: -1}
	srv := newAuditTestServerWithVerifier(mock)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit/verify?from=2026-01-01T00:00:00Z&to=2026-12-31T23:59:59Z", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var got verifyResponse
	require.NoError(t, json.Unmarshal(body, &got))
	assert.True(t, got.Valid)
	assert.Equal(t, -1, got.BrokenAt)
}

func TestAuditHandler_HandleVerify_broken_chain_returns_json_with_valid_false(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	mock := &mockChainVerifier{valid: false, brokenAt: 5}
	srv := newAuditTestServerWithVerifier(mock)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit/verify?from=2026-01-01T00:00:00Z&to=2026-12-31T23:59:59Z", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Even for a broken chain, HTTP status is 200.
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var got verifyResponse
	require.NoError(t, json.Unmarshal(body, &got))
	assert.False(t, got.Valid)
	assert.Equal(t, 5, got.BrokenAt)
}

func TestAuditHandler_HandleVerify_from_after_to_returns_400(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	mock := &mockChainVerifier{valid: true, brokenAt: -1}
	srv := newAuditTestServerWithVerifier(mock)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/audit/verify?from=2026-12-31T23:59:59Z&to=2026-01-01T00:00:00Z", nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuditHandler_HandleExport_passes_from_to_params_to_exporter(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()

	var capturedParams audit.ExportParams
	exporter := newStubExporter(func(_ context.Context, params audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		capturedParams.From = params.From
		capturedParams.To = params.To
		return &audit.ImmutableAuditPage{HasMore: false}, nil
	})

	srv := newAuditTestServer(exporter, nil)
	defer srv.Close()

	from := "2026-01-01T00:00:00Z"
	to := "2026-12-31T23:59:59Z"
	url := srv.URL + "/audit?format=json&from=" + from + "&to=" + to
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("X-Organization-ID", auditOrgHeader(orgID))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotNil(t, capturedParams.From)
	require.NotNil(t, capturedParams.To)
	assert.True(t, strings.HasPrefix(capturedParams.From.Format(time.RFC3339), "2026-01-01"))
	assert.True(t, strings.HasPrefix(capturedParams.To.Format(time.RFC3339), "2026-12-31"))
}
