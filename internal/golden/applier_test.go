package golden_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/golden"
)

// --- Fake Store ---

type fakeStore struct {
	templates map[string]*golden.Template
	getErr    error
}

func newFakeStore(templates ...*golden.Template) *fakeStore {
	fs := &fakeStore{templates: make(map[string]*golden.Template)}
	for _, t := range templates {
		fs.templates[t.Slug] = t
	}
	return fs
}

func (f *fakeStore) Get(_ context.Context, _ uuid.UUID, slug string) (*golden.Template, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	t, ok := f.templates[slug]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}

func (f *fakeStore) List(_ context.Context, _ uuid.UUID) ([]golden.Template, error) {
	var result []golden.Template
	for _, t := range f.templates {
		result = append(result, *t)
	}
	return result, nil
}

func (f *fakeStore) Create(_ context.Context, t *golden.Template) error {
	f.templates[t.Slug] = t
	return nil
}

func (f *fakeStore) Delete(_ context.Context, _ uuid.UUID, id uuid.UUID) error {
	for k, t := range f.templates {
		if t.ID == id {
			delete(f.templates, k)
			return nil
		}
	}
	return domain.ErrNotFound
}

// --- Fake RouteCreator ---

type fakeRouteCreator struct {
	createdRoutes  []golden.CreatedRoute
	createErr      error
	attachErr      error
	attachErrAfter int // error after N attachments
	attachCount    int
}

func (f *fakeRouteCreator) CreateRoute(_ context.Context, name, endpoint, backendURL string, orgID uuid.UUID, defaults map[string]any) (uuid.UUID, error) {
	if f.createErr != nil {
		return uuid.Nil, f.createErr
	}
	id := uuid.New()
	f.createdRoutes = append(f.createdRoutes, golden.CreatedRoute{
		ID: id, Name: name, Endpoint: endpoint,
	})
	return id, nil
}

func (f *fakeRouteCreator) AttachBlock(_ context.Context, routeID uuid.UUID, blockName string, config map[string]any) error {
	if f.attachErr != nil && (f.attachErrAfter == 0 || f.attachCount >= f.attachErrAfter) {
		return f.attachErr
	}
	f.attachCount++
	return nil
}

// --- Test helpers ---

func restAPITemplate() *golden.Template {
	return &golden.Template{
		ID:    uuid.New(),
		OrgID: uuid.Nil, // system template
		Slug:  "rest-api-standard",
		Name:  "Standard REST API",
		Blocks: []golden.TemplateBlock{
			{Name: "auth-jwt", ConfigOverride: map[string]any{}},
			{Name: "ratelimit", ConfigOverride: map[string]any{"requests_per_minute": 1000}},
			{Name: "cors", ConfigOverride: map[string]any{}},
			{Name: "sizelimit", ConfigOverride: map[string]any{"max_body_bytes": 10485760}},
		},
		Defaults: map[string]any{"timeout_ms": 30000},
	}
}

// --- Tests ---

func TestApplier_Apply_ValidRestAPI(t *testing.T) {
	t.Parallel()
	store := newFakeStore(restAPITemplate())
	creator := &fakeRouteCreator{}
	applier := golden.NewApplier(store, creator)

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "rest-api-standard",
		RouteName:    "payments-api",
		Endpoint:     "/payments/v2",
		BackendURL:   "http://payments-service:8080",
	}

	result, err := applier.Apply(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "payments-api", result.RouteName)
	assert.Equal(t, "/payments/v2", result.Endpoint)
	assert.Len(t, result.BlocksAdded, 4)
	assert.Equal(t, []string{"auth-jwt", "ratelimit", "cors", "sizelimit"}, result.BlocksAdded)
	assert.Equal(t, 4, creator.attachCount)
}

func TestApplier_Apply_UnknownSlug_ReturnsNotFound(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	applier := golden.NewApplier(store, &fakeRouteCreator{})

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "nonexistent-template",
		RouteName:    "my-api",
		Endpoint:     "/my-api",
		BackendURL:   "http://backend:8080",
	}

	_, err := applier.Apply(context.Background(), req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestApplier_Apply_InvalidRouteName_Short(t *testing.T) {
	t.Parallel()
	store := newFakeStore(restAPITemplate())
	applier := golden.NewApplier(store, &fakeRouteCreator{})

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "rest-api-standard",
		RouteName:    "ab", // too short
		Endpoint:     "/api",
		BackendURL:   "http://backend:8080",
	}

	_, err := applier.Apply(context.Background(), req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidConfig))
}

func TestApplier_Apply_InvalidEndpoint_NoLeadingSlash(t *testing.T) {
	t.Parallel()
	store := newFakeStore(restAPITemplate())
	applier := golden.NewApplier(store, &fakeRouteCreator{})

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "rest-api-standard",
		RouteName:    "valid-name",
		Endpoint:     "api/no-slash", // missing leading /
		BackendURL:   "http://backend:8080",
	}

	_, err := applier.Apply(context.Background(), req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidConfig))
}

func TestApplier_Apply_EmptyBackendURL(t *testing.T) {
	t.Parallel()
	store := newFakeStore(restAPITemplate())
	applier := golden.NewApplier(store, &fakeRouteCreator{})

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "rest-api-standard",
		RouteName:    "valid-name",
		Endpoint:     "/api",
		BackendURL:   "", // empty
	}

	_, err := applier.Apply(context.Background(), req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidConfig))
}

func TestApplier_Apply_StoreError_Propagates(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	store.getErr = errors.New("db down")
	applier := golden.NewApplier(store, &fakeRouteCreator{})

	req := golden.ApplyRequest{
		OrgID:        uuid.New(),
		TemplateSlug: "rest-api-standard",
		RouteName:    "valid-name",
		Endpoint:     "/api",
		BackendURL:   "http://backend",
	}

	_, err := applier.Apply(context.Background(), req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db down")
}
