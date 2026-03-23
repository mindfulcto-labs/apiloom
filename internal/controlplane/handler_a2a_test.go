package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/gateway/a2a"
	"log/slog"
)

func newA2APolicyTestRouter(t *testing.T) (*chi.Mux, a2a.TrustPolicyStore) {
	t.Helper()
	store := a2a.NewInMemoryTrustStore()
	handler := NewA2APolicyHandler(store, slog.Default())
	r := chi.NewRouter()
	handler.Register(r)
	return r, store
}

func TestA2APolicyHandler_CreateValidBody(t *testing.T) {
	t.Parallel()

	r, _ := newA2APolicyTestRouter(t)

	callerID := uuid.New()
	targetID := uuid.New()

	body, _ := json.Marshal(map[string]any{
		"caller_id":             callerID.String(),
		"target_id":             targetID.String(),
		"min_trust_level":       "basic",
		"allowed_capabilities":  []string{"search"},
	})

	req := httptest.NewRequest(http.MethodPost, "/a2a/policies", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestA2APolicyHandler_CreateInvalidCallerUUID(t *testing.T) {
	t.Parallel()

	r, _ := newA2APolicyTestRouter(t)

	body, _ := json.Marshal(map[string]any{
		"caller_id":       "not-a-uuid",
		"target_id":       uuid.New().String(),
		"min_trust_level": "basic",
	})

	req := httptest.NewRequest(http.MethodPost, "/a2a/policies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestA2APolicyHandler_CreateInvalidTrustLevel(t *testing.T) {
	t.Parallel()

	r, _ := newA2APolicyTestRouter(t)

	body, _ := json.Marshal(map[string]any{
		"caller_id":       uuid.New().String(),
		"target_id":       uuid.New().String(),
		"min_trust_level": "super",
	})

	req := httptest.NewRequest(http.MethodPost, "/a2a/policies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestA2APolicyHandler_Get(t *testing.T) {
	t.Parallel()

	r, store := newA2APolicyTestRouter(t)

	callerID := uuid.New()
	targetID := uuid.New()
	err := store.UpsertPolicy(context.Background(), &a2a.AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: domain.TrustBasic,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet,
		"/a2a/policies?caller_id="+callerID.String()+"&target_id="+targetID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestA2APolicyHandler_GetMissing(t *testing.T) {
	t.Parallel()

	r, _ := newA2APolicyTestRouter(t)

	req := httptest.NewRequest(http.MethodGet,
		"/a2a/policies?caller_id="+uuid.New().String()+"&target_id="+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestA2APolicyHandler_Delete(t *testing.T) {
	t.Parallel()

	r, store := newA2APolicyTestRouter(t)

	callerID := uuid.New()
	targetID := uuid.New()
	err := store.UpsertPolicy(context.Background(), &a2a.AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: domain.TrustBasic,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodDelete,
		"/a2a/policies/"+callerID.String()+"/"+targetID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestA2APolicyHandler_GetInvalidCallerUUID(t *testing.T) {
	t.Parallel()

	r, _ := newA2APolicyTestRouter(t)

	req := httptest.NewRequest(http.MethodGet,
		"/a2a/policies?caller_id=invalid&target_id="+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
