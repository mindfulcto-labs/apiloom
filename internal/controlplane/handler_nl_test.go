package controlplane_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newNLRouter creates a chi router with NL routes registered.
func newNLRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(controlplane.OrgContextMiddleware)
	controlplane.RegisterNLRoutes(r)
	return r
}

// orgHeader returns a valid X-Organization-ID header value.
func orgHeader() string {
	return uuid.New().String()
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/query
// ---------------------------------------------------------------------------

func TestNLHandler_QuerySuccess(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"question":"why is payments slow?"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	assert.NotEmpty(t, resp["answer"])
	assert.NotEmpty(t, resp["turn_id"])
	assert.Contains(t, []any{"graph", "metric", "hybrid"}, resp["query_type"])
	assert.NotNil(t, resp["confidence"])

	// Must have at least one suggested action.
	actions, ok := resp["suggested_actions"].([]any)
	require.True(t, ok, "suggested_actions must be an array")
	assert.NotEmpty(t, actions)
}

func TestNLHandler_HasLowAndHighRiskActions(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"question":"show me all route anomalies"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	actions, ok := resp["suggested_actions"].([]any)
	require.True(t, ok)

	var riskLevels []string
	for _, a := range actions {
		action, ok := a.(map[string]any)
		require.True(t, ok)
		riskLevels = append(riskLevels, action["risk_level"].(string))
	}
	assert.Contains(t, riskLevels, "low")
	assert.Contains(t, riskLevels, "high")
}

func TestNLHandler_EmptyQuestion(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"question":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLHandler_QuestionTooLong(t *testing.T) {
	t.Parallel()

	longQ := make([]byte, 2001)
	for i := range longQ {
		longQ[i] = 'a'
	}
	body, _ := json.Marshal(map[string]string{"question": string(longQ)})

	r := newNLRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLHandler_MissingOrg(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"question":"test"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	// No X-Organization-ID.
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLHandler_InvalidJSON(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/query", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/actions/execute
// ---------------------------------------------------------------------------

func TestNLActionsExecute_Success(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"action_id":"550e8400-e29b-41d4-a716-446655440000","payload":{"key":"value"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/actions/execute", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "queued", resp["status"])
	assert.NotEmpty(t, resp["action_id"])
}

func TestNLActionsExecute_MissingActionID(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"action_id":"","payload":{}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/actions/execute", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLActionsExecute_InvalidUUID(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"action_id":"not-a-uuid","payload":{}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/actions/execute", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------------------------------------------------------------------------
// GET /api/v1/nl/queries/history
// ---------------------------------------------------------------------------

func TestNLQueryHistory_ReturnsArray(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nl/queries/history", nil)
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotNil(t, resp) // Returns empty array, not null.
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/queries/save
// ---------------------------------------------------------------------------

func TestNLSaveQuery_Success(t *testing.T) {
	t.Parallel()

	r := newNLRouter()
	body := `{"name":"Slow payments","question":"why is payments slow?"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/queries/save", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp["id"])
	assert.Equal(t, "Slow payments", resp["name"])
	assert.Equal(t, "why is payments slow?", resp["question"])
}

func TestNLSaveQuery_NameTooLong(t *testing.T) {
	t.Parallel()

	longName := make([]byte, 101)
	for i := range longName {
		longName[i] = 'a'
	}
	body, _ := json.Marshal(map[string]string{
		"name":     string(longName),
		"question": "test question",
	})

	r := newNLRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/queries/save", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLSaveQuery_QuestionTooLong(t *testing.T) {
	t.Parallel()

	longQ := make([]byte, 2001)
	for i := range longQ {
		longQ[i] = 'a'
	}
	body, _ := json.Marshal(map[string]string{
		"name":     "My query",
		"question": string(longQ),
	})

	r := newNLRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nl/queries/save", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgHeader())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
