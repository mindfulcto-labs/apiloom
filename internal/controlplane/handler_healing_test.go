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
	"github.com/flexgateway/flexgateway/internal/healing"
)

// --- Fake healing store ---

type fakeHealingStore struct {
	events  map[uuid.UUID]*healing.Event
	listErr error
	getErr  error
}

func newFakeHealingStore() *fakeHealingStore {
	return &fakeHealingStore{events: make(map[uuid.UUID]*healing.Event)}
}

func (f *fakeHealingStore) Save(_ context.Context, e *healing.Event) error {
	f.events[e.ID] = e
	return nil
}

func (f *fakeHealingStore) Get(_ context.Context, id uuid.UUID) (*healing.Event, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	e, ok := f.events[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return e, nil
}

func (f *fakeHealingStore) UpdateState(_ context.Context, id uuid.UUID, state healing.PipelineState) error {
	if e, ok := f.events[id]; ok {
		e.State = state
	}
	return nil
}

func (f *fakeHealingStore) SetApproved(_ context.Context, id uuid.UUID, approverID uuid.UUID) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateApproved
		e.ApprovedBy = &approverID
	}
	return nil
}

func (f *fakeHealingStore) SetCompleted(_ context.Context, id uuid.UUID) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateCompleted
	}
	return nil
}

func (f *fakeHealingStore) SetFailed(_ context.Context, id uuid.UUID, msg string) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateFailed
		e.ErrorMsg = msg
	}
	return nil
}

func (f *fakeHealingStore) SetLearned(_ context.Context, _ uuid.UUID) error { return nil }

func (f *fakeHealingStore) ListPending(_ context.Context, _ uuid.UUID) ([]healing.Event, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	var result []healing.Event
	for _, e := range f.events {
		result = append(result, *e)
	}
	return result, nil
}

// --- Fake pipeline (wraps store only) ---

type fakePipeline struct {
	store      *fakeHealingStore
	approveErr error
}

func (f *fakePipeline) Approve(ctx context.Context, eventID uuid.UUID, approverID uuid.UUID) error {
	if f.approveErr != nil {
		return f.approveErr
	}
	e, err := f.store.Get(ctx, eventID)
	if err != nil {
		return err
	}
	if e.State != healing.StateEscalated && e.State != healing.StateProposed {
		return domain.ErrForbidden
	}
	return f.store.SetApproved(ctx, eventID, approverID)
}

// --- Router helper ---

func newHealingTestRouter(store *fakeHealingStore, pipeline *fakePipeline) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterHealingRoutes(r, store, pipeline)
	return r
}

// --- Tests ---

func TestHandleListHealingEvents_200(t *testing.T) {
	t.Parallel()
	store := newFakeHealingStore()
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	e := &healing.Event{
		ID:         uuid.New(),
		OrgID:      orgID,
		ActionType: healing.ActionCacheClear,
		State:      healing.StateProposed,
	}
	require.NoError(t, store.Save(context.Background(), e))

	r := newHealingTestRouter(store, &fakePipeline{store: store})
	req := httptest.NewRequest(http.MethodGet, "/healing/events", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotNil(t, resp["data"])
}

func TestHandleApproveHealingEvent_200(t *testing.T) {
	t.Parallel()
	store := newFakeHealingStore()
	eventID := uuid.New()
	e := &healing.Event{
		ID:    eventID,
		State: healing.StateEscalated,
	}
	require.NoError(t, store.Save(context.Background(), e))

	pipeline := &fakePipeline{store: store}
	r := newHealingTestRouter(store, pipeline)

	body := `{"approved_by":"` + uuid.New().String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/healing/events/"+eventID.String()+"/approve", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestHandleApproveHealingEvent_404(t *testing.T) {
	t.Parallel()
	store := newFakeHealingStore()
	pipeline := &fakePipeline{store: store}
	r := newHealingTestRouter(store, pipeline)

	body := `{"approved_by":"` + uuid.New().String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/healing/events/"+uuid.New().String()+"/approve", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}
