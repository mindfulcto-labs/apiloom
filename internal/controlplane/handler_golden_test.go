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
	"github.com/flexgateway/flexgateway/internal/golden"
)

// --- Fake golden store ---

type fakeGoldenStore struct {
	templates map[string]*golden.Template
}

func newFakeGoldenStore(templates ...*golden.Template) *fakeGoldenStore {
	fs := &fakeGoldenStore{templates: make(map[string]*golden.Template)}
	for _, t := range templates {
		fs.templates[t.Slug] = t
	}
	return fs
}

func (f *fakeGoldenStore) Get(_ context.Context, _ uuid.UUID, slug string) (*golden.Template, error) {
	t, ok := f.templates[slug]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}

func (f *fakeGoldenStore) List(_ context.Context, _ uuid.UUID) ([]golden.Template, error) {
	var result []golden.Template
	for _, t := range f.templates {
		result = append(result, *t)
	}
	return result, nil
}

func (f *fakeGoldenStore) Create(_ context.Context, t *golden.Template) error {
	f.templates[t.Slug] = t
	return nil
}

func (f *fakeGoldenStore) Delete(_ context.Context, _ uuid.UUID, id uuid.UUID) error {
	for k, t := range f.templates {
		if t.ID == id {
			delete(f.templates, k)
			return nil
		}
	}
	return domain.ErrNotFound
}

// --- Fake applier ---

type fakeApplier struct {
	applyErr error
	result   *golden.ApplyResult
}

func (f *fakeApplier) Apply(_ context.Context, req golden.ApplyRequest) (*golden.ApplyResult, error) {
	if f.applyErr != nil {
		return nil, f.applyErr
	}
	if f.result != nil {
		return f.result, nil
	}
	return &golden.ApplyResult{
		RouteID:     uuid.New(),
		RouteName:   req.RouteName,
		Endpoint:    req.Endpoint,
		BlocksAdded: []string{"auth-jwt"},
	}, nil
}

// --- Router helper ---

func newGoldenTestRouter(store *fakeGoldenStore, applier *fakeApplier) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterGoldenRoutes(r, store, applier)
	return r
}

// --- Tests ---

func TestHandleListGoldenPaths_200(t *testing.T) {
	t.Parallel()
	tmpl := &golden.Template{
		ID:   uuid.New(),
		Slug: "rest-api-standard",
		Name: "Standard REST API",
	}
	store := newFakeGoldenStore(tmpl)
	r := newGoldenTestRouter(store, &fakeApplier{})

	req := httptest.NewRequest(http.MethodGet, "/golden-paths", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotNil(t, resp["data"])
}

func TestHandleApplyGoldenPath_201(t *testing.T) {
	t.Parallel()
	tmpl := &golden.Template{ID: uuid.New(), Slug: "rest-api-standard"}
	store := newFakeGoldenStore(tmpl)
	r := newGoldenTestRouter(store, &fakeApplier{})

	body := `{"route_name":"payments-api","endpoint":"/payments","backend_url":"http://backend"}`
	req := httptest.NewRequest(http.MethodPost, "/golden-paths/rest-api-standard/apply", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestHandleApplyGoldenPath_404_UnknownSlug(t *testing.T) {
	t.Parallel()
	store := newFakeGoldenStore()
	applier := &fakeApplier{applyErr: domain.ErrNotFound}
	r := newGoldenTestRouter(store, applier)

	body := `{"route_name":"my-api","endpoint":"/api","backend_url":"http://backend"}`
	req := httptest.NewRequest(http.MethodPost, "/golden-paths/nonexistent/apply", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}
