package controlplane_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// --- Fake guardrail store ---

type fakeGuardrailStore struct {
	guardrails []guardrail.Guardrail
	violations []guardrail.ViolationRecord
}

func (f *fakeGuardrailStore) ListEnabled(_ context.Context, orgID uuid.UUID) ([]guardrail.Guardrail, error) {
	var result []guardrail.Guardrail
	for _, g := range f.guardrails {
		if g.OrgID == orgID {
			result = append(result, g)
		}
	}
	return result, nil
}

func (f *fakeGuardrailStore) SaveViolation(_ context.Context, v *guardrail.ViolationRecord) error {
	f.violations = append(f.violations, *v)
	return nil
}

func (f *fakeGuardrailStore) ResolveViolation(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return nil
}

func (f *fakeGuardrailStore) ListViolations(_ context.Context, orgID uuid.UUID, _ bool) ([]guardrail.ViolationRecord, error) {
	var result []guardrail.ViolationRecord
	for _, v := range f.violations {
		if v.OrgID == orgID {
			result = append(result, v)
		}
	}
	return result, nil
}

func (f *fakeGuardrailStore) Create(_ context.Context, g *guardrail.Guardrail) error {
	f.guardrails = append(f.guardrails, *g)
	return nil
}

func (f *fakeGuardrailStore) Delete(_ context.Context, _ uuid.UUID, id uuid.UUID) error {
	for i, g := range f.guardrails {
		if g.ID == id {
			// Check if system guardrail
			if g.OrgID == uuid.MustParse("00000000-0000-0000-0000-000000000000") {
				return domain.ErrForbidden
			}
			f.guardrails = append(f.guardrails[:i], f.guardrails[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

// --- Router helper ---

func newGuardrailTestRouter(store *fakeGuardrailStore) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterGuardrailRoutes(r, store)
	return r
}

// --- Tests ---

func TestHandleListGuardrails_200(t *testing.T) {
	t.Parallel()
	store := &fakeGuardrailStore{
		guardrails: []guardrail.Guardrail{
			{ID: uuid.New(), OrgID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Name: "Test", RuleType: guardrail.RuleRequiredBlock, RuleValue: "auth-jwt", IsEnabled: true},
		},
	}
	r := newGuardrailTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/guardrails", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	data, ok := resp["data"].([]any)
	require.True(t, ok)
	assert.Len(t, data, 1)
}

func TestHandleCreateGuardrail_201(t *testing.T) {
	t.Parallel()
	store := &fakeGuardrailStore{}
	r := newGuardrailTestRouter(store)

	body := `{"name":"Test rule","rule_type":"required_block","rule_value":"auth-jwt"}`
	req := httptest.NewRequest(http.MethodPost, "/guardrails", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestHandleCreateGuardrail_400_InvalidRuleType(t *testing.T) {
	t.Parallel()
	store := &fakeGuardrailStore{}
	r := newGuardrailTestRouter(store)

	body := `{"name":"Test rule","rule_type":"not_a_real_type","rule_value":"auth-jwt"}`
	req := httptest.NewRequest(http.MethodPost, "/guardrails", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestHandleDeleteGuardrail_403_SystemGuardrail(t *testing.T) {
	t.Parallel()
	systemGuardrailID := uuid.New()
	store := &fakeGuardrailStore{
		guardrails: []guardrail.Guardrail{
			{ID: systemGuardrailID, OrgID: uuid.MustParse("00000000-0000-0000-0000-000000000000"), Name: "System", RuleType: guardrail.RuleRequiredBlock, RuleValue: "auth-jwt"},
		},
	}
	r := newGuardrailTestRouter(store)

	req := httptest.NewRequest(http.MethodDelete, "/guardrails/"+systemGuardrailID.String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code)
}
