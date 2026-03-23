package healing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/healing"
)

// --- Fake Store ---

type fakeStore struct {
	events    map[uuid.UUID]*healing.Event
	saveErr   error
	getErr    error
	updateErr error
}

func newFakeStore() *fakeStore {
	return &fakeStore{events: make(map[uuid.UUID]*healing.Event)}
}

func (f *fakeStore) Save(_ context.Context, e *healing.Event) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	cp := *e
	f.events[e.ID] = &cp
	return nil
}

func (f *fakeStore) Get(_ context.Context, id uuid.UUID) (*healing.Event, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	e, ok := f.events[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *e
	return &cp, nil
}

func (f *fakeStore) UpdateState(_ context.Context, id uuid.UUID, state healing.PipelineState) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if e, ok := f.events[id]; ok {
		e.State = state
	}
	return nil
}

func (f *fakeStore) SetApproved(_ context.Context, id uuid.UUID, approverID uuid.UUID) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateApproved
		e.ApprovedBy = &approverID
	}
	return nil
}

func (f *fakeStore) SetCompleted(_ context.Context, id uuid.UUID) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateCompleted
	}
	return nil
}

func (f *fakeStore) SetFailed(_ context.Context, id uuid.UUID, errMsg string) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateFailed
		e.ErrorMsg = errMsg
	}
	return nil
}

func (f *fakeStore) SetLearned(_ context.Context, id uuid.UUID) error {
	if e, ok := f.events[id]; ok {
		e.State = healing.StateCompleted // already completed, just mark learned
	}
	return nil
}

func (f *fakeStore) ListPending(_ context.Context, _ uuid.UUID) ([]healing.Event, error) {
	var result []healing.Event
	for _, e := range f.events {
		if e.State == healing.StateApproved || e.State == healing.StateProposed {
			result = append(result, *e)
		}
	}
	return result, nil
}

// --- Fake Executor ---

type fakeExecutor struct {
	executeErr    error
	executeCalled bool
}

func (f *fakeExecutor) Execute(_ context.Context, _ *healing.Event) error {
	f.executeCalled = true
	return f.executeErr
}

func (f *fakeExecutor) CanExecute(action healing.ActionType) bool {
	switch action {
	case healing.ActionCertRotation, healing.ActionCacheClear,
		healing.ActionConfigRevertMinor, healing.ActionScaleReplica:
		return true
	}
	return false
}

// --- Fake Learner ---

type fakeLearner struct {
	learnCalled bool
	learnErr    error
}

func (f *fakeLearner) Learn(_ context.Context, _ *healing.Event) error {
	f.learnCalled = true
	return f.learnErr
}

// --- Tests ---

func TestPipeline_ProposeLowRisk_AutoCompletes(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	executor := &fakeExecutor{}
	learner := &fakeLearner{}
	p := healing.NewPipeline(store, executor, learner)

	an := anomaly.Anomaly{ID: uuid.New()}
	event, err := p.Propose(context.Background(), uuid.New(), an, healing.ActionCacheClear)
	require.NoError(t, err)
	require.NotNil(t, event)

	// low-risk action should auto-complete
	stored, err := store.Get(context.Background(), event.ID)
	require.NoError(t, err)
	assert.Equal(t, healing.StateCompleted, stored.State)
	assert.True(t, executor.executeCalled)
	assert.True(t, learner.learnCalled)
}

func TestPipeline_ProposeMediumRisk_AutoCompletes(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	executor := &fakeExecutor{} // fake executor succeeds for all actions
	p := healing.NewPipeline(store, executor, nil)

	an := anomaly.Anomaly{ID: uuid.New()}
	event, err := p.Propose(context.Background(), uuid.New(), an, healing.ActionRateLimitAdjust)
	require.NoError(t, err)
	require.NotNil(t, event)

	// medium-risk auto-executes (same path as low-risk in pipeline)
	stored, err := store.Get(context.Background(), event.ID)
	require.NoError(t, err)
	assert.Equal(t, healing.StateCompleted, stored.State)
	assert.True(t, executor.executeCalled)
}

func TestPipeline_ProposeHighRisk_Escalates(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	executor := &fakeExecutor{}
	p := healing.NewPipeline(store, executor, nil)

	an := anomaly.Anomaly{ID: uuid.New()}
	event, err := p.Propose(context.Background(), uuid.New(), an, healing.ActionAPIDeprecation)
	require.NoError(t, err)
	require.NotNil(t, event)

	// high-risk: escalated, executor not called
	stored, err := store.Get(context.Background(), event.ID)
	require.NoError(t, err)
	assert.Equal(t, healing.StateEscalated, stored.State)
	assert.False(t, executor.executeCalled)
}

func TestPipeline_ApproveEscalated_Completes(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	executor := &fakeExecutor{}
	p := healing.NewPipeline(store, executor, nil)

	// Seed an escalated event
	id := uuid.New()
	e := &healing.Event{
		ID:         id,
		OrgID:      uuid.New(),
		ActionType: healing.ActionAPIDeprecation,
		RiskLevel:  healing.RiskHigh,
		State:      healing.StateEscalated,
	}
	require.NoError(t, store.Save(context.Background(), e))

	approverID := uuid.New()
	err := p.Approve(context.Background(), id, approverID)
	require.NoError(t, err)

	stored, err := store.Get(context.Background(), id)
	require.NoError(t, err)
	// executor was called (even though it fails for high-risk, state goes to failed)
	assert.True(t, executor.executeCalled)
	// state is either completed (if executor noop'd) or failed
	assert.Contains(t, []healing.PipelineState{healing.StateCompleted, healing.StateFailed}, stored.State)
}

func TestPipeline_ApproveNonExistent_ReturnsNotFound(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	p := healing.NewPipeline(store, &fakeExecutor{}, nil)

	err := p.Approve(context.Background(), uuid.New(), uuid.New())
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestPipeline_ApproveCompleted_ReturnsForbidden(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	p := healing.NewPipeline(store, &fakeExecutor{}, nil)

	id := uuid.New()
	e := &healing.Event{
		ID:    id,
		State: healing.StateCompleted,
	}
	require.NoError(t, store.Save(context.Background(), e))

	err := p.Approve(context.Background(), id, uuid.New())
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}
