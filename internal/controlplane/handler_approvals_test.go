package controlplane

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/governance"
	"log/slog"
)

func newApprovalTestRouter(t *testing.T) (*chi.Mux, governance.ApprovalStore) {
	t.Helper()
	store := governance.NewMemoryApprovalStore()
	handler := NewApprovalHandler(store, slog.Default())
	r := chi.NewRouter()
	// Inject org context.
	orgID := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.Register(r)
	return r, store
}

func TestApprovalHandler_List(t *testing.T) {
	t.Parallel()

	r, store := newApprovalTestRouter(t)

	// Create an approval first.
	_, err := store.Create(t.Context(), &governance.PendingApproval{
		OrgID:       uuid.New(), // Different org; won't show up.
		ActionType:  governance.ActionDelete,
		RiskLevel:   governance.RiskHigh,
		RequestedBy: "agent@example.com",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/approvals", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var approvals []*governance.PendingApproval
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &approvals))
	// The org context is a different org from the one in the approval.
	assert.Empty(t, approvals)
}

func TestApprovalHandler_Get(t *testing.T) {
	t.Parallel()

	// Create using context org.
	store := governance.NewMemoryApprovalStore()
	handler := NewApprovalHandler(store, slog.Default())
	orgID := uuid.New()

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.Register(r)

	created, err := store.Create(t.Context(), &governance.PendingApproval{
		OrgID:       orgID,
		ActionType:  governance.ActionDelete,
		RiskLevel:   governance.RiskHigh,
		RequestedBy: "agent@example.com",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/approvals/"+created.ID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var approval governance.PendingApproval
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &approval))
	assert.Equal(t, created.ID, approval.ID)
}

func TestApprovalHandler_GetNotFound(t *testing.T) {
	t.Parallel()

	r, _ := newApprovalTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/approvals/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestApprovalHandler_Approve(t *testing.T) {
	t.Parallel()

	store := governance.NewMemoryApprovalStore()
	handler := NewApprovalHandler(store, slog.Default())
	orgID := uuid.New()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.Register(r)

	created, err := store.Create(t.Context(), &governance.PendingApproval{
		OrgID:       orgID,
		ActionType:  governance.ActionDelete,
		RiskLevel:   governance.RiskHigh,
		RequestedBy: "agent@example.com",
	})
	require.NoError(t, err)

	body, _ := json.Marshal(map[string]string{"reason": "looks good"})
	req := httptest.NewRequest(http.MethodPost, "/approvals/"+created.ID.String()+"/approve",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result governance.PendingApproval
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Equal(t, governance.ApprovalApproved, result.Status)
}

func TestApprovalHandler_Reject(t *testing.T) {
	t.Parallel()

	store := governance.NewMemoryApprovalStore()
	handler := NewApprovalHandler(store, slog.Default())
	orgID := uuid.New()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.Register(r)

	created, err := store.Create(t.Context(), &governance.PendingApproval{
		OrgID: orgID, ActionType: governance.ActionDelete, RiskLevel: governance.RiskHigh, RequestedBy: "a",
	})
	require.NoError(t, err)

	body, _ := json.Marshal(map[string]string{"reason": "too risky"})
	req := httptest.NewRequest(http.MethodPost, "/approvals/"+created.ID.String()+"/reject",
		bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	got, _ := store.Get(t.Context(), created.ID)
	assert.Equal(t, governance.ApprovalRejected, got.Status)
}

func TestApprovalHandler_DoubleApproveReturns409(t *testing.T) {
	t.Parallel()

	store := governance.NewMemoryApprovalStore()
	handler := NewApprovalHandler(store, slog.Default())
	orgID := uuid.New()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.Register(r)

	created, err := store.Create(t.Context(), &governance.PendingApproval{
		OrgID: orgID, ActionType: governance.ActionDelete, RiskLevel: governance.RiskHigh, RequestedBy: "a",
	})
	require.NoError(t, err)

	body, _ := json.Marshal(map[string]string{"reason": "ok"})
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/approvals/"+created.ID.String()+"/approve",
			bytes.NewReader(body))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if i == 0 {
			assert.Equal(t, http.StatusOK, w.Code, "first approval should succeed")
		} else {
			assert.Equal(t, http.StatusConflict, w.Code, "second approval should be 409")
		}
	}
}
