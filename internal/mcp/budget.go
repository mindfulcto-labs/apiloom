package mcp

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ErrBudgetExceeded is returned when an agent has exhausted a budget.
var ErrBudgetExceeded = errors.New("budget exceeded")

// BudgetType represents a category of budget enforcement.
type BudgetType string

const (
	BudgetOperations BudgetType = "operations"
	BudgetTokens     BudgetType = "tokens"
	BudgetCost       BudgetType = "cost"
)

// AgentBudget holds the budget state for a single agent and budget type.
type AgentBudget struct {
	AgentID     uuid.UUID  `json:"agent_id"`
	BudgetType  BudgetType `json:"budget_type"`
	Limit       float64    `json:"limit"`
	Used        float64    `json:"used"`
	Period      string     `json:"period"` // "hourly" or "daily"
	PeriodStart time.Time  `json:"period_start"`
	PeriodEnd   time.Time  `json:"period_end"`
}

// BudgetStore abstracts budget persistence (Postgres-backed in production).
// Defined in the consumer (mcp) package per project conventions.
type BudgetStore interface {
	GetBudget(ctx context.Context, agentID uuid.UUID, bt BudgetType) (*AgentBudget, error)
	UpsertBudget(ctx context.Context, b *AgentBudget) error
	IncrementUsage(ctx context.Context, agentID uuid.UUID, bt BudgetType, amount float64) (float64, error)
	ResetUsage(ctx context.Context, agentID uuid.UUID, bt BudgetType) error
}

// BudgetManager enforces per-agent behavioral budgets.
type BudgetManager struct {
	store BudgetStore
}

// NewBudgetManager creates a budget manager backed by the given store.
func NewBudgetManager(store BudgetStore) *BudgetManager {
	return &BudgetManager{store: store}
}

// Check returns the remaining budget for the given agent and type.
// Returns math.MaxFloat64 if no budget is configured (unlimited).
func (bm *BudgetManager) Check(ctx context.Context, agentID uuid.UUID, bt BudgetType) (float64, error) {
	b, err := bm.store.GetBudget(ctx, agentID, bt)
	if err != nil {
		return 0, fmt.Errorf("checking %s budget: %w", bt, err)
	}
	if b == nil {
		return math.MaxFloat64, nil // no budget configured = unlimited
	}

	// Check if period has expired and reset if needed.
	if time.Now().After(b.PeriodEnd) {
		if resetErr := bm.store.ResetUsage(ctx, agentID, bt); resetErr != nil {
			return 0, fmt.Errorf("resetting %s budget period: %w", bt, resetErr)
		}
		return b.Limit, nil
	}

	return b.Limit - b.Used, nil
}

// Consume atomically increments usage for the given budget type.
// Returns ErrBudgetExceeded with a descriptive message if the budget would be exceeded.
func (bm *BudgetManager) Consume(ctx context.Context, agentID uuid.UUID, bt BudgetType, amount float64) error {
	b, err := bm.store.GetBudget(ctx, agentID, bt)
	if err != nil {
		return fmt.Errorf("checking %s budget before consume: %w", bt, err)
	}
	if b == nil {
		return nil // no budget configured = unlimited
	}

	// Check if period has expired and reset if needed.
	if time.Now().After(b.PeriodEnd) {
		if resetErr := bm.store.ResetUsage(ctx, agentID, bt); resetErr != nil {
			return fmt.Errorf("resetting %s budget period: %w", bt, resetErr)
		}
		// Re-fetch after reset.
		b, err = bm.store.GetBudget(ctx, agentID, bt)
		if err != nil {
			return fmt.Errorf("re-fetching %s budget after reset: %w", bt, err)
		}
		if b == nil {
			return nil
		}
	}

	_, incErr := bm.store.IncrementUsage(ctx, agentID, bt, amount)
	if incErr != nil {
		if errors.Is(incErr, ErrBudgetExceeded) {
			return fmt.Errorf("%s budget exceeded: %.0f/%.0f %s used. Resets at %s: %w",
				budgetTypeLabel(bt), b.Used, b.Limit, bt,
				b.PeriodEnd.Format(time.RFC3339), ErrBudgetExceeded)
		}
		return fmt.Errorf("incrementing %s budget: %w", bt, incErr)
	}

	return nil
}

// GetBudgets returns all configured budgets for an agent.
func (bm *BudgetManager) GetBudgets(ctx context.Context, agentID uuid.UUID) ([]*AgentBudget, error) {
	var budgets []*AgentBudget
	for _, bt := range []BudgetType{BudgetOperations, BudgetTokens, BudgetCost} {
		b, err := bm.store.GetBudget(ctx, agentID, bt)
		if err != nil {
			return nil, fmt.Errorf("fetching %s budget: %w", bt, err)
		}
		if b != nil {
			budgets = append(budgets, b)
		}
	}
	return budgets, nil
}

// SetBudgetOverride creates or updates a per-agent budget override.
func (bm *BudgetManager) SetBudgetOverride(ctx context.Context, agentID uuid.UUID, bt BudgetType, limit float64, period string) error {
	now := time.Now()
	periodEnd := periodEndFromNow(now, period)

	b := &AgentBudget{
		AgentID:     agentID,
		BudgetType:  bt,
		Limit:       limit,
		Used:        0,
		Period:      period,
		PeriodStart: now,
		PeriodEnd:   periodEnd,
	}

	if err := bm.store.UpsertBudget(ctx, b); err != nil {
		return fmt.Errorf("setting %s budget override: %w", bt, err)
	}
	return nil
}

// DefaultBudgets returns the default budget limits for a given trust level.
func DefaultBudgets(trust domain.TrustLevel) []AgentBudget {
	switch trust {
	case domain.TrustUntrusted:
		return budgetTier(10, 100, 0.10, "hourly")
	case domain.TrustBasic:
		return budgetTier(100, 10000, 10, "hourly")
	case domain.TrustElevated:
		return budgetTier(1000, 100000, 100, "daily")
	case domain.TrustAdmin:
		return budgetTier(math.MaxFloat64, math.MaxFloat64, math.MaxFloat64, "daily")
	default:
		// Unknown trust level: strictest defaults.
		return budgetTier(10, 100, 0.10, "hourly")
	}
}

// InitializeBudgets creates default budgets for an agent based on trust level.
// This is called when an agent session is first established.
func (bm *BudgetManager) InitializeBudgets(ctx context.Context, agentID uuid.UUID, trust domain.TrustLevel) error {
	defaults := DefaultBudgets(trust)
	now := time.Now()

	for i := range defaults {
		d := &defaults[i]
		d.AgentID = agentID
		d.PeriodStart = now
		d.PeriodEnd = periodEndFromNow(now, d.Period)

		// Only set if no budget already exists (don't overwrite overrides).
		existing, err := bm.store.GetBudget(ctx, agentID, d.BudgetType)
		if err != nil {
			return fmt.Errorf("checking existing %s budget: %w", d.BudgetType, err)
		}
		if existing == nil {
			if err := bm.store.UpsertBudget(ctx, d); err != nil {
				return fmt.Errorf("initializing %s budget: %w", d.BudgetType, err)
			}
		}
	}
	return nil
}

// budgetTier builds a set of three budget types with the given limits.
func budgetTier(ops, tokens, cost float64, period string) []AgentBudget {
	return []AgentBudget{
		{BudgetType: BudgetOperations, Limit: ops, Period: period},
		{BudgetType: BudgetTokens, Limit: tokens, Period: period},
		{BudgetType: BudgetCost, Limit: cost, Period: period},
	}
}

// periodEndFromNow calculates the period end time from now.
func periodEndFromNow(now time.Time, period string) time.Time {
	switch period {
	case "daily":
		return now.Add(24 * time.Hour)
	default: // "hourly"
		return now.Add(time.Hour)
	}
}

// budgetTypeLabel returns a human-readable label for error messages.
func budgetTypeLabel(bt BudgetType) string {
	switch bt {
	case BudgetOperations:
		return "Operation"
	case BudgetTokens:
		return "Token"
	case BudgetCost:
		return "Cost"
	default:
		return string(bt)
	}
}
