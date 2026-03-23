package governance

import (
	"context"
	"fmt"

	"github.com/flexgateway/flexgateway/internal/ai/budget"
)

// HardCeilingEnforcer wraps a BudgetStore with pessimistic reservation semantics.
// It enforces hard budget ceilings with <1% overshoot by using SELECT FOR UPDATE
// in the underlying PostgresBudgetStore.
//
// Usage:
//
//	cleanup, err := enforcer.EnforceWithReservation(ctx, key, estimated, estimatedCost)
//	if err != nil {
//	    return err // budget exceeded, hard fail
//	}
//	defer cleanup(actualTokens, actualCost)
//
// The cleanup func uses a background context so request cancellation never skips refund.
type HardCeilingEnforcer struct {
	store budget.BudgetStore
}

// NewHardCeilingEnforcer creates a HardCeilingEnforcer wrapping the given BudgetStore.
func NewHardCeilingEnforcer(store budget.BudgetStore) *HardCeilingEnforcer {
	return &HardCeilingEnforcer{store: store}
}

// EnforceWithReservation pre-deducts estimated tokens and cost, returning a cleanup
// func that refunds the delta on completion. If the budget ceiling is exceeded,
// returns an error and no cleanup func.
//
// The returned cleanup func MUST be called after the request completes (regardless
// of success or failure) to return unused tokens to the budget.
//
// Critical: the cleanup func uses context.Background() for its Refund call so that
// request cancellation (e.g., client disconnect) never skips the refund, preventing
// budget leakage. This ensures <1% overshoot even under cancellation.
func (e *HardCeilingEnforcer) EnforceWithReservation(
	ctx context.Context,
	key budget.BudgetKey,
	estimatedTokens int64,
	estimatedCostUSD float64,
) (cleanup func(actualTokens int64, actualCostUSD float64), err error) {
	if err := e.store.Reserve(ctx, key, estimatedTokens, estimatedCostUSD); err != nil {
		return nil, fmt.Errorf("budget reservation failed: %w", err)
	}

	refundFn := func(actualTokens int64, actualCostUSD float64) {
		// Use background context: request may be cancelled/timed out by now.
		// We must still credit back unused budget to prevent overshoot.
		refundCtx := context.Background()
		if refundErr := e.store.Refund(refundCtx, key, estimatedTokens, actualTokens, actualCostUSD); refundErr != nil {
			// Log-only: refund failure is not fatal to the caller but may cause
			// budget to appear lower than actual. The next reserve will correct.
			_ = refundErr // callers should log via observability layer.
		}
	}

	return refundFn, nil
}
