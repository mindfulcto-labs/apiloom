package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
)

// -- mock ---------------------------------------------------------------

type mockDashboardStore struct {
	dashboards     map[uuid.UUID]*obs.Dashboard
	setDefaultLog  []string // tracks method calls for SetDefault test
}

func newMockDashboardStore() *mockDashboardStore {
	return &mockDashboardStore{
		dashboards: map[uuid.UUID]*obs.Dashboard{},
	}
}

func (m *mockDashboardStore) List(_ context.Context, _ uuid.UUID) ([]obs.Dashboard, error) {
	out := make([]obs.Dashboard, 0, len(m.dashboards))
	for _, d := range m.dashboards {
		out = append(out, *d)
	}
	return out, nil
}

func (m *mockDashboardStore) Create(_ context.Context, d obs.Dashboard) (*obs.Dashboard, error) {
	// Check for duplicate name
	for _, existing := range m.dashboards {
		if existing.Name == d.Name {
			return nil, domain.ErrAlreadyExists
		}
	}
	d.ID = uuid.New()
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	if d.Widgets == nil {
		d.Widgets = []obs.WidgetConfig{}
	}
	m.dashboards[d.ID] = &d
	return &d, nil
}

func (m *mockDashboardStore) Get(_ context.Context, id uuid.UUID) (*obs.Dashboard, error) {
	d, ok := m.dashboards[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return d, nil
}

func (m *mockDashboardStore) GetDefault(_ context.Context, _ uuid.UUID) (*obs.Dashboard, error) {
	for _, d := range m.dashboards {
		if d.IsDefault {
			return d, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockDashboardStore) Update(_ context.Context, id uuid.UUID, updates obs.DashboardUpdate) (*obs.Dashboard, error) {
	d, ok := m.dashboards[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if updates.Name != nil {
		d.Name = *updates.Name
	}
	if updates.IsDefault != nil {
		if *updates.IsDefault {
			// Unset all others first (log for assertion)
			m.setDefaultLog = append(m.setDefaultLog, "unset_all")
			for _, other := range m.dashboards {
				other.IsDefault = false
			}
		}
		d.IsDefault = *updates.IsDefault
		m.setDefaultLog = append(m.setDefaultLog, "set_target")
	}
	if updates.Widgets != nil {
		d.Widgets = updates.Widgets
	}
	d.UpdatedAt = time.Now()
	return d, nil
}

func (m *mockDashboardStore) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.dashboards[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.dashboards, id)
	return nil
}

// -- tests --------------------------------------------------------------

func TestObsDashboards_List(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	_, _ = store.Create(context.Background(), obs.Dashboard{
		Name:    "My Dashboard",
		Widgets: []obs.WidgetConfig{},
	})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/dashboards", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Data []obs.Dashboard `json:"data"`
	}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Data, 1)
}

func TestObsDashboards_Create(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	body := `{"name":"Payment Health","widgets":[]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/dashboards", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp obs.Dashboard
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "Payment Health", resp.Name)
	assert.NotEqual(t, uuid.Nil, resp.ID)
}

func TestObsDashboards_CreateDuplicateName_409(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	_, _ = store.Create(context.Background(), obs.Dashboard{Name: "Existing", Widgets: []obs.WidgetConfig{}})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	body := `{"name":"Existing","widgets":[]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/dashboards", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestObsDashboards_Get(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	created, _ := store.Create(context.Background(), obs.Dashboard{Name: "Test", Widgets: []obs.WidgetConfig{}})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/dashboards/"+created.ID.String(), nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.Dashboard
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "Test", resp.Name)
}

func TestObsDashboards_Patch_UpdateWidgets(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	created, _ := store.Create(context.Background(), obs.Dashboard{Name: "Test", Widgets: []obs.WidgetConfig{}})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	body := `{"widgets":[{"id":"w1","type":"metric_card","title":"RPS","col":0,"row":0,"w":3,"h":1}]}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/obs/dashboards/"+created.ID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.Dashboard
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Widgets, 1)
	assert.Equal(t, "metric_card", resp.Widgets[0].Type)
}

func TestObsDashboards_Patch_SetDefault(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	created, _ := store.Create(context.Background(), obs.Dashboard{Name: "My Board", Widgets: []obs.WidgetConfig{}})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	body := `{"is_default":true}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/obs/dashboards/"+created.ID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	// Verify that "unset_all" was logged before "set_target"
	require.GreaterOrEqual(t, len(store.setDefaultLog), 2)
	assert.Equal(t, "unset_all", store.setDefaultLog[0])
	assert.Equal(t, "set_target", store.setDefaultLog[1])
}

func TestObsDashboards_Delete(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	created, _ := store.Create(context.Background(), obs.Dashboard{Name: "ToDelete", Widgets: []obs.WidgetConfig{}})

	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/obs/dashboards/"+created.ID.String(), nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	// Verify it's gone
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/obs/dashboards/"+created.ID.String(), nil)
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusNotFound, w2.Code)
}

func TestObsDashboards_GetDefault_404(t *testing.T) {
	t.Parallel()

	store := newMockDashboardStore()
	h := NewObsDashboardsHandler(store)
	mux := http.NewServeMux()
	RegisterObsDashboardsRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/dashboards/default", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
