package guardrail_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// --- Fake Store ---

type fakeStore struct {
	guardrails  []guardrail.Guardrail
	violations  []guardrail.ViolationRecord
	listErr     error
}

func newFakeStore(rules ...guardrail.Guardrail) *fakeStore {
	return &fakeStore{guardrails: rules}
}

func (f *fakeStore) ListEnabled(_ context.Context, orgID uuid.UUID) ([]guardrail.Guardrail, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	sysOrgID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	var result []guardrail.Guardrail
	for _, g := range f.guardrails {
		if g.OrgID == orgID || g.OrgID == sysOrgID {
			result = append(result, g)
		}
	}
	return result, nil
}

func (f *fakeStore) SaveViolation(_ context.Context, v *guardrail.ViolationRecord) error {
	f.violations = append(f.violations, *v)
	return nil
}

func (f *fakeStore) ResolveViolation(_ context.Context, routeID uuid.UUID, guardrailID uuid.UUID) error {
	for i, v := range f.violations {
		if v.RouteID == routeID && v.GuardrailID == guardrailID {
			now := v.DetectedAt
			f.violations[i].ResolvedAt = &now
		}
	}
	return nil
}

func (f *fakeStore) ListViolations(_ context.Context, orgID uuid.UUID, _ bool) ([]guardrail.ViolationRecord, error) {
	var result []guardrail.ViolationRecord
	for _, v := range f.violations {
		if v.OrgID == orgID {
			result = append(result, v)
		}
	}
	return result, nil
}

func (f *fakeStore) Create(_ context.Context, g *guardrail.Guardrail) error {
	f.guardrails = append(f.guardrails, *g)
	return nil
}

func (f *fakeStore) Delete(_ context.Context, orgID uuid.UUID, id uuid.UUID) error {
	for i, g := range f.guardrails {
		if g.ID == id && g.OrgID == orgID {
			f.guardrails = append(f.guardrails[:i], f.guardrails[i+1:]...)
			return nil
		}
	}
	return nil
}

// --- Helpers ---

func orgGuardrail(orgID uuid.UUID, name string, ruleType guardrail.RuleType, ruleValue string) guardrail.Guardrail {
	return guardrail.Guardrail{
		ID:        uuid.New(),
		OrgID:     orgID,
		Name:      name,
		RuleType:  ruleType,
		RuleValue: ruleValue,
		IsEnabled: true,
	}
}

func sysGuardrail(name string, ruleType guardrail.RuleType, ruleValue string) guardrail.Guardrail {
	return orgGuardrail(uuid.MustParse("00000000-0000-0000-0000-000000000000"), name, ruleType, ruleValue)
}

// --- Engine tests ---

func TestEngine_RequiredBlock_Compliant(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore(orgGuardrail(orgID, "Require JWT", guardrail.RuleRequiredBlock, "auth-jwt"))
	engine := guardrail.NewEngine(store)

	route := guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      orgID,
		BlockNames: []string{"auth-jwt", "ratelimit"},
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	assert.Empty(t, violations)
}

func TestEngine_RequiredBlock_Violation(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore(orgGuardrail(orgID, "Require JWT", guardrail.RuleRequiredBlock, "auth-jwt"))
	engine := guardrail.NewEngine(store)

	route := guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      orgID,
		BlockNames: []string{"ratelimit"}, // no auth-jwt
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, guardrail.RuleRequiredBlock, violations[0].RuleType)
	assert.Equal(t, "auth-jwt", violations[0].RuleValue)
}

func TestEngine_ForbiddenBlock_Violation(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore(orgGuardrail(orgID, "No debug logging", guardrail.RuleForbiddenBlock, "debug-logging"))
	engine := guardrail.NewEngine(store)

	route := guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      orgID,
		BlockNames: []string{"auth-jwt", "debug-logging"},
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, guardrail.RuleForbiddenBlock, violations[0].RuleType)
}

func TestEngine_MaxTimeoutMS_Violation(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore(orgGuardrail(orgID, "Max timeout 30s", guardrail.RuleMaxTimeoutMS, "30000"))
	engine := guardrail.NewEngine(store)

	route := guardrail.RouteConfig{
		RouteID:   uuid.New(),
		OrgID:     orgID,
		TimeoutMS: 60000, // exceeds 30000
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, guardrail.RuleMaxTimeoutMS, violations[0].RuleType)
}

func TestEngine_MultipleViolations_AllReturned(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore(
		orgGuardrail(orgID, "Require JWT", guardrail.RuleRequiredBlock, "auth-jwt"),
		orgGuardrail(orgID, "Max timeout", guardrail.RuleMaxTimeoutMS, "30000"),
	)
	engine := guardrail.NewEngine(store)

	route := guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      orgID,
		BlockNames: []string{}, // no auth-jwt
		TimeoutMS:  60000,
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	assert.Len(t, violations, 2)
}

func TestEngine_StoreError_Propagated(t *testing.T) {
	t.Parallel()
	orgID := uuid.New()
	store := newFakeStore()
	store.listErr = errors.New("db error")
	engine := guardrail.NewEngine(store)

	_, err := engine.Check(context.Background(), guardrail.RouteConfig{OrgID: orgID})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db error")
}

func TestEngine_SystemGuardrailAppliesToAllOrgs(t *testing.T) {
	t.Parallel()
	// System guardrail (zero UUID org) applies even to other orgs
	store := newFakeStore(sysGuardrail("Require JWT", guardrail.RuleRequiredBlock, "auth-jwt"))
	engine := guardrail.NewEngine(store)

	differentOrg := uuid.New()
	route := guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      differentOrg,
		BlockNames: []string{"ratelimit"}, // no auth-jwt
	}

	violations, err := engine.Check(context.Background(), route)
	require.NoError(t, err)
	assert.Len(t, violations, 1) // system guardrail fires
}
