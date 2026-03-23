package compliance

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// CheckerConfig holds tunable parameters for the compliance checker.
type CheckerConfig struct {
	Interval time.Duration // scan interval (default 60s)
}

// DefaultConfig returns the default checker configuration.
func DefaultConfig() CheckerConfig {
	return CheckerConfig{Interval: 60 * time.Second}
}

// RouteScanner fetches current route configurations for an org.
// Defined in consumer package per interfaces-in-consumer rule.
type RouteScanner interface {
	ScanRoutes(ctx context.Context, orgID uuid.UUID) ([]guardrail.RouteConfig, error)
}

// EngineChecker is the minimal engine interface the checker requires.
// Defined in consumer package per interfaces-in-consumer rule.
type EngineChecker interface {
	Check(ctx context.Context, route guardrail.RouteConfig) ([]guardrail.Violation, error)
}

// Checker continuously scans org routes against active guardrails,
// persisting new violations and resolving cleared ones.
type Checker struct {
	engine  EngineChecker
	store   guardrail.Store
	scanner RouteScanner
	cfg     CheckerConfig
	log     *slog.Logger
}

// NewChecker creates a Checker with the provided dependencies.
func NewChecker(engine EngineChecker, store guardrail.Store, scanner RouteScanner, cfg CheckerConfig) *Checker {
	return &Checker{
		engine:  engine,
		store:   store,
		scanner: scanner,
		cfg:     cfg,
		log:     slog.Default(),
	}
}

// Run starts a background scan loop using errgroup. It calls ScanOnce on each tick.
// Errors from ScanOnce are logged but do not stop the loop.
// Stops cleanly when ctx is cancelled.
func (c *Checker) Run(ctx context.Context, orgID uuid.UUID) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		ticker := time.NewTicker(c.cfg.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				if err := c.ScanOnce(ctx, orgID); err != nil {
					c.log.ErrorContext(ctx, "compliance: scan failed (transient)", "org_id", orgID, "err", err)
				}
			}
		}
	})
	return g.Wait()
}

// ScanOnce performs a single compliance scan for the given org.
// It computes the delta between current violations and stored violations,
// saving new ones and resolving cleared ones.
func (c *Checker) ScanOnce(ctx context.Context, orgID uuid.UUID) error {
	routes, err := c.scanner.ScanRoutes(ctx, orgID)
	if err != nil {
		return fmt.Errorf("scanning routes for org %s: %w", orgID, err)
	}

	// Build current violation set: map (routeID, guardrailID) → Violation
	current := make(map[[2]uuid.UUID]guardrail.Violation)
	for _, route := range routes {
		violations, err := c.engine.Check(ctx, route)
		if err != nil {
			return fmt.Errorf("checking guardrails for route %s: %w", route.RouteID, err)
		}
		for _, v := range violations {
			key := [2]uuid.UUID{route.RouteID, v.GuardrailID}
			current[key] = v
		}
	}

	// Load previously stored active violations.
	stored, err := c.store.ListViolations(ctx, orgID, true)
	if err != nil {
		return fmt.Errorf("loading stored violations for org %s: %w", orgID, err)
	}

	storedSet := make(map[[2]uuid.UUID]guardrail.ViolationRecord, len(stored))
	for _, v := range stored {
		key := [2]uuid.UUID{v.RouteID, v.GuardrailID}
		storedSet[key] = v
	}

	// NEW violations (in current, not in stored): save.
	for key, v := range current {
		if _, exists := storedSet[key]; !exists {
			rec := &guardrail.ViolationRecord{
				ID:          uuid.New(),
				OrgID:       orgID,
				RouteID:     key[0],
				GuardrailID: key[1],
				DetectedAt:  time.Now().UTC(),
				Details:     v,
			}
			if saveErr := c.store.SaveViolation(ctx, rec); saveErr != nil {
				c.log.ErrorContext(ctx, "compliance: failed to save violation", "err", saveErr)
			}
		}
	}

	// RESOLVED violations (in stored, not in current): resolve.
	for key, v := range storedSet {
		if _, exists := current[key]; !exists {
			if resolveErr := c.store.ResolveViolation(ctx, v.RouteID, v.GuardrailID); resolveErr != nil {
				c.log.ErrorContext(ctx, "compliance: failed to resolve violation", "err", resolveErr)
			}
		}
	}

	return nil
}
