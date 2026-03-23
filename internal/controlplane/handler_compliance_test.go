package controlplane_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// Note: fakeGuardrailStore is defined in handler_guardrail_test.go (same package)

// --- Router helper ---

func newComplianceTestRouter(store *fakeGuardrailStore) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterComplianceRoutes(r, store)
	return r
}

// --- Tests ---

func TestHandleListComplianceViolations_200(t *testing.T) {
	t.Parallel()
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	store := &fakeGuardrailStore{
		violations: []guardrail.ViolationRecord{
			{
				ID:          uuid.New(),
				OrgID:       orgID,
				RouteID:     uuid.New(),
				GuardrailID: uuid.New(),
				Details:     guardrail.Violation{GuardrailName: "Require JWT", RuleType: guardrail.RuleRequiredBlock},
			},
		},
	}
	r := newComplianceTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/compliance/violations", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	data, ok := resp["data"].([]any)
	require.True(t, ok)
	assert.Len(t, data, 1)
}
