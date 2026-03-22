package mcp

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// memBudgetStore implements BudgetStore in-memory for testing.
type memBudgetStore struct {
	budgets map[string]*AgentBudget // keyed by agentID + budgetType
}

func newMemBudgetStore() *memBudgetStore {
	return &memBudgetStore{budgets: make(map[string]*AgentBudget)}
}

func budgetKey(agentID uuid.UUID, bt BudgetType) string {
	return agentID.String() + ":" + string(bt)
}

func (m *memBudgetStore) GetBudget(_ context.Context, agentID uuid.UUID, bt BudgetType) (*AgentBudget, error) {
	b, ok := m.budgets[budgetKey(agentID, bt)]
	if !ok {
		return nil, nil // not found
	}
	return b, nil
}

func (m *memBudgetStore) UpsertBudget(_ context.Context, b *AgentBudget) error {
	m.budgets[budgetKey(b.AgentID, b.BudgetType)] = b
	return nil
}

func (m *memBudgetStore) IncrementUsage(_ context.Context, agentID uuid.UUID, bt BudgetType, amount float64) (float64, error) {
	k := budgetKey(agentID, bt)
	b, ok := m.budgets[k]
	if !ok {
		return 0, nil
	}
	newUsed := b.Used + amount
	if newUsed > b.Limit {
		return b.Used, ErrBudgetExceeded
	}
	b.Used = newUsed
	return newUsed, nil
}

func (m *memBudgetStore) ResetUsage(_ context.Context, agentID uuid.UUID, bt BudgetType) error {
	k := budgetKey(agentID, bt)
	if b, ok := m.budgets[k]; ok {
		b.Used = 0
		now := time.Now()
		b.PeriodStart = now
		b.PeriodEnd = now.Add(time.Hour)
	}
	return nil
}

func TestBudget_Check_WithinLimit(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()

	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       100,
		Used:        50,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}

	bm := NewBudgetManager(store)
	remaining, err := bm.Check(context.Background(), agentID, BudgetOperations)
	require.NoError(t, err)
	assert.InDelta(t, 50.0, remaining, 0.01)
}

func TestBudget_Consume_Success(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()

	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       100,
		Used:        99,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}

	bm := NewBudgetManager(store)
	err := bm.Consume(context.Background(), agentID, BudgetOperations, 1)
	require.NoError(t, err)

	// Verify usage incremented.
	remaining, err := bm.Check(context.Background(), agentID, BudgetOperations)
	require.NoError(t, err)
	assert.InDelta(t, 0.0, remaining, 0.01)
}

func TestBudget_Consume_Exceeded(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()

	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       10,
		Used:        10,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}

	bm := NewBudgetManager(store)
	err := bm.Consume(context.Background(), agentID, BudgetOperations, 1)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrBudgetExceeded)
	assert.Contains(t, err.Error(), "10/10 operations used")
}

func TestBudget_DefaultsByTrustLevel(t *testing.T) {
	tests := []struct {
		name       string
		trust      domain.TrustLevel
		opsLimit   float64
		tokenLimit float64
		costLimit  float64
	}{
		{"untrusted", domain.TrustUntrusted, 10, 100, 0.10},
		{"basic", domain.TrustBasic, 100, 10000, 10},
		{"elevated", domain.TrustElevated, 1000, 100000, 100},
		{"admin", domain.TrustAdmin, math.MaxFloat64, math.MaxFloat64, math.MaxFloat64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := DefaultBudgets(tt.trust)
			require.Len(t, defaults, 3)

			for _, d := range defaults {
				switch d.BudgetType {
				case BudgetOperations:
					assert.Equal(t, tt.opsLimit, d.Limit)
				case BudgetTokens:
					assert.Equal(t, tt.tokenLimit, d.Limit)
				case BudgetCost:
					assert.Equal(t, tt.costLimit, d.Limit)
				}
			}
		})
	}
}

func TestBudget_PeriodByTrustLevel(t *testing.T) {
	// Untrusted and basic: hourly. Elevated and admin: daily.
	assert.Equal(t, "hourly", DefaultBudgets(domain.TrustUntrusted)[0].Period)
	assert.Equal(t, "hourly", DefaultBudgets(domain.TrustBasic)[0].Period)
	assert.Equal(t, "daily", DefaultBudgets(domain.TrustElevated)[0].Period)
	assert.Equal(t, "daily", DefaultBudgets(domain.TrustAdmin)[0].Period)
}

func TestBudget_PeriodReset(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()

	// Budget with expired period.
	expired := time.Now().Add(-2 * time.Hour)
	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       100,
		Used:        100,
		Period:      "hourly",
		PeriodStart: expired,
		PeriodEnd:   expired.Add(time.Hour),
	}

	bm := NewBudgetManager(store)
	// Check should detect expired period and report full budget remaining.
	remaining, err := bm.Check(context.Background(), agentID, BudgetOperations)
	require.NoError(t, err)
	assert.InDelta(t, 100.0, remaining, 0.01)
}

func TestBudget_ConsumeTokensAndCost(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()

	store.budgets[budgetKey(agentID, BudgetTokens)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetTokens,
		Limit:       10000,
		Used:        0,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}
	store.budgets[budgetKey(agentID, BudgetCost)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetCost,
		Limit:       10.0,
		Used:        0,
		Period:      "daily",
		PeriodStart: now,
		PeriodEnd:   now.Add(24 * time.Hour),
	}

	bm := NewBudgetManager(store)

	// Consume tokens.
	err := bm.Consume(context.Background(), agentID, BudgetTokens, 500)
	require.NoError(t, err)
	remaining, _ := bm.Check(context.Background(), agentID, BudgetTokens)
	assert.InDelta(t, 9500.0, remaining, 0.01)

	// Consume cost.
	err = bm.Consume(context.Background(), agentID, BudgetCost, 2.50)
	require.NoError(t, err)
	remaining, _ = bm.Check(context.Background(), agentID, BudgetCost)
	assert.InDelta(t, 7.50, remaining, 0.01)
}

func TestBudget_NoBudgetSetReturnsUnlimited(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()

	bm := NewBudgetManager(store)
	// No budget configured -- should return unlimited (no error).
	remaining, err := bm.Check(context.Background(), agentID, BudgetOperations)
	require.NoError(t, err)
	assert.Equal(t, math.MaxFloat64, remaining)
}

func TestBudget_GetBudgets(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()

	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       100,
		Used:        25,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}
	store.budgets[budgetKey(agentID, BudgetTokens)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetTokens,
		Limit:       10000,
		Used:        0,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   now.Add(time.Hour),
	}

	bm := NewBudgetManager(store)
	budgets, err := bm.GetBudgets(context.Background(), agentID)
	require.NoError(t, err)
	assert.Len(t, budgets, 2)
}

func TestBudget_SetOverride(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()

	bm := NewBudgetManager(store)
	err := bm.SetBudgetOverride(context.Background(), agentID, BudgetOperations, 500, "daily")
	require.NoError(t, err)

	// Verify the override was stored.
	remaining, err := bm.Check(context.Background(), agentID, BudgetOperations)
	require.NoError(t, err)
	assert.InDelta(t, 500.0, remaining, 0.01)
}

func TestBudget_ExceededErrorMessage(t *testing.T) {
	store := newMemBudgetStore()
	agentID := uuid.New()
	now := time.Now()
	resetAt := now.Add(time.Hour)

	store.budgets[budgetKey(agentID, BudgetOperations)] = &AgentBudget{
		AgentID:     agentID,
		BudgetType:  BudgetOperations,
		Limit:       50,
		Used:        50,
		Period:      "hourly",
		PeriodStart: now,
		PeriodEnd:   resetAt,
	}

	bm := NewBudgetManager(store)
	err := bm.Consume(context.Background(), agentID, BudgetOperations, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "50/50 operations used")
	assert.Contains(t, err.Error(), "Resets at")
}
