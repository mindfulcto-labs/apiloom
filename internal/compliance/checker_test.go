package compliance_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// --- Fake RouteScanner ---

type fakeScanner struct {
	routes  []guardrail.RouteConfig
	scanErr error
}

func (f *fakeScanner) ScanRoutes(_ context.Context, _ uuid.UUID) ([]guardrail.RouteConfig, error) {
	return f.routes, f.scanErr
}

// --- Fake Engine ---

type fakeEngine struct {
	// violations maps RouteID → violations to return
	violations map[uuid.UUID][]guardrail.Violation
	checkErr   error
}

func (f *fakeEngine) Check(_ context.Context, route guardrail.RouteConfig) ([]guardrail.Violation, error) {
	if f.checkErr != nil {
		return nil, f.checkErr
	}
	return f.violations[route.RouteID], nil
}

// --- Fake Store ---

type fakeViolationStore struct {
	saved    []guardrail.ViolationRecord
	resolved [][2]uuid.UUID // [routeID, guardrailID] pairs
	listErr  error
}

func (f *fakeViolationStore) ListEnabled(_ context.Context, _ uuid.UUID) ([]guardrail.Guardrail, error) {
	return nil, nil
}

func (f *fakeViolationStore) SaveViolation(_ context.Context, v *guardrail.ViolationRecord) error {
	f.saved = append(f.saved, *v)
	return nil
}

func (f *fakeViolationStore) ResolveViolation(_ context.Context, routeID uuid.UUID, guardrailID uuid.UUID) error {
	f.resolved = append(f.resolved, [2]uuid.UUID{routeID, guardrailID})
	return nil
}

func (f *fakeViolationStore) ListViolations(_ context.Context, _ uuid.UUID, _ bool) ([]guardrail.ViolationRecord, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.saved, nil
}

func (f *fakeViolationStore) Create(_ context.Context, _ *guardrail.Guardrail) error { return nil }

func (f *fakeViolationStore) Delete(_ context.Context, _ uuid.UUID, _ uuid.UUID) error { return nil }

// --- Tests ---

func TestChecker_ScanOnce_NewViolations(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	routeID := uuid.New()
	guardrailID := uuid.New()

	scanner := &fakeScanner{
		routes: []guardrail.RouteConfig{
			{RouteID: routeID, OrgID: orgID, BlockNames: []string{}},
		},
	}
	engine := &fakeEngine{
		violations: map[uuid.UUID][]guardrail.Violation{
			routeID: {
				{GuardrailID: guardrailID, GuardrailName: "Require JWT", RuleType: guardrail.RuleRequiredBlock, RuleValue: "auth-jwt"},
			},
		},
	}
	store := &fakeViolationStore{}

	checker := compliance.NewChecker(engine, store, scanner, compliance.DefaultConfig())
	err := checker.ScanOnce(context.Background(), orgID)
	require.NoError(t, err)

	assert.Len(t, store.saved, 1)
	assert.Equal(t, routeID, store.saved[0].RouteID)
	assert.Equal(t, guardrailID, store.saved[0].GuardrailID)
}

func TestChecker_ScanOnce_ResolvedViolations(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	routeID := uuid.New()
	guardrailID := uuid.New()

	// Scanner sees route with auth-jwt now (resolved)
	scanner := &fakeScanner{
		routes: []guardrail.RouteConfig{
			{RouteID: routeID, OrgID: orgID, BlockNames: []string{"auth-jwt"}},
		},
	}
	// Engine finds no violations (compliant now)
	engine := &fakeEngine{violations: map[uuid.UUID][]guardrail.Violation{}}

	// But we have a previously stored violation
	prevViolation := guardrail.ViolationRecord{
		ID:          uuid.New(),
		OrgID:       orgID,
		RouteID:     routeID,
		GuardrailID: guardrailID,
		DetectedAt:  time.Now().Add(-5 * time.Minute),
		Details:     guardrail.Violation{GuardrailID: guardrailID},
	}
	store := &fakeViolationStore{saved: []guardrail.ViolationRecord{prevViolation}}

	checker := compliance.NewChecker(engine, store, scanner, compliance.DefaultConfig())
	err := checker.ScanOnce(context.Background(), orgID)
	require.NoError(t, err)

	// Should have called ResolveViolation for the now-compliant route
	assert.Len(t, store.resolved, 1)
	assert.Equal(t, routeID, store.resolved[0][0])
	assert.Equal(t, guardrailID, store.resolved[0][1])
}

func TestChecker_ScanOnce_UnchangedViolations_NoOp(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	routeID := uuid.New()
	guardrailID := uuid.New()

	scanner := &fakeScanner{
		routes: []guardrail.RouteConfig{
			{RouteID: routeID, OrgID: orgID, BlockNames: []string{}},
		},
	}
	engine := &fakeEngine{
		violations: map[uuid.UUID][]guardrail.Violation{
			routeID: {{GuardrailID: guardrailID, RuleType: guardrail.RuleRequiredBlock}},
		},
	}
	prevViolation := guardrail.ViolationRecord{
		ID:          uuid.New(),
		OrgID:       orgID,
		RouteID:     routeID,
		GuardrailID: guardrailID,
		DetectedAt:  time.Now().Add(-1 * time.Minute),
		Details:     guardrail.Violation{GuardrailID: guardrailID},
	}
	store := &fakeViolationStore{saved: []guardrail.ViolationRecord{prevViolation}}

	checker := compliance.NewChecker(engine, store, scanner, compliance.DefaultConfig())
	err := checker.ScanOnce(context.Background(), orgID)
	require.NoError(t, err)

	// No new saves, no resolves — unchanged
	assert.Len(t, store.saved, 1) // still the original
	assert.Empty(t, store.resolved)
}

func TestChecker_ScanOnce_ScannerError_Propagates(t *testing.T) {
	t.Parallel()
	scanner := &fakeScanner{scanErr: errors.New("db down")}
	store := &fakeViolationStore{}
	engine := &fakeEngine{}

	checker := compliance.NewChecker(engine, store, scanner, compliance.DefaultConfig())
	err := checker.ScanOnce(context.Background(), uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db down")
}

func TestChecker_ScanOnce_EngineError_Propagates(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	scanner := &fakeScanner{
		routes: []guardrail.RouteConfig{{RouteID: uuid.New(), OrgID: orgID}},
	}
	engine := &fakeEngine{checkErr: errors.New("engine failure")}
	store := &fakeViolationStore{}

	checker := compliance.NewChecker(engine, store, scanner, compliance.DefaultConfig())
	err := checker.ScanOnce(context.Background(), orgID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "engine failure")
}

func TestChecker_Run_StopsOnContextCancel(t *testing.T) {
	t.Parallel()
	scanner := &fakeScanner{routes: nil}
	engine := &fakeEngine{}
	store := &fakeViolationStore{}

	cfg := compliance.CheckerConfig{Interval: 100 * time.Millisecond}
	checker := compliance.NewChecker(engine, store, scanner, cfg)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- checker.Run(ctx, uuid.New())
	}()

	// Cancel after a short time
	cancel()

	require.Eventually(t, func() bool {
		select {
		case err := <-done:
			assert.ErrorIs(t, err, context.Canceled)
			return true
		default:
			return false
		}
	}, 2*time.Second, 10*time.Millisecond)
}
