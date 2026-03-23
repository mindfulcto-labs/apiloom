package healing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// Pipeline orchestrates the self-healing state machine:
// detect → propose → execute/escalate → learn.
type Pipeline struct {
	store    Store
	executor Executor
	learner  Learner
	log      *slog.Logger
}

// NewPipeline creates a Pipeline with the provided dependencies.
// learner may be nil; in that case the learn step is skipped.
func NewPipeline(store Store, executor Executor, learner Learner) *Pipeline {
	return &Pipeline{
		store:    store,
		executor: executor,
		learner:  learner,
		log:      slog.Default(),
	}
}

// Propose creates a new healing event for the given anomaly and action type,
// then immediately executes it if low or medium risk, or escalates if high/critical.
func (p *Pipeline) Propose(ctx context.Context, orgID uuid.UUID, an anomaly.Anomaly, action ActionType) (*Event, error) {
	risk := riskFor(action)
	e := &Event{
		ID:         uuid.New(),
		OrgID:      orgID,
		AnomalyID:  an.ID,
		ActionType: action,
		RiskLevel:  risk,
		State:      StateProposed,
		Evidence: Evidence{
			Anomaly: an,
			Metrics: make(map[string]float64),
		},
		ProposedAt: time.Now().UTC(),
	}

	if err := p.store.Save(ctx, e); err != nil {
		return nil, fmt.Errorf("saving healing event: %w", err)
	}

	switch risk {
	case RiskLow, RiskMedium:
		p.executeSync(ctx, e)
	default:
		// High and critical: escalate, require human approval.
		if err := p.store.UpdateState(ctx, e.ID, StateEscalated); err != nil {
			return nil, fmt.Errorf("escalating healing event: %w", err)
		}
		e.State = StateEscalated
	}

	return e, nil
}

// Approve transitions an escalated (or proposed) event to executing, then runs it.
func (p *Pipeline) Approve(ctx context.Context, eventID uuid.UUID, approverID uuid.UUID) error {
	e, err := p.store.Get(ctx, eventID)
	if err != nil {
		return fmt.Errorf("loading healing event: %w", err)
	}

	if e.State != StateProposed && e.State != StateEscalated {
		return fmt.Errorf("healing event %s is in state %q: %w", eventID, e.State, domain.ErrForbidden)
	}

	if err := p.store.SetApproved(ctx, eventID, approverID); err != nil {
		return fmt.Errorf("approving healing event: %w", err)
	}
	e.State = StateApproved

	p.executeSync(ctx, e)
	return nil
}

// executeSync transitions the event to executing, calls the executor, then
// marks completed or failed. It also calls the learner on success.
// This is synchronous to guarantee the 60-second SLA for low-risk actions.
func (p *Pipeline) executeSync(ctx context.Context, e *Event) {
	if err := p.store.UpdateState(ctx, e.ID, StateExecuting); err != nil {
		p.log.ErrorContext(ctx, "healing: failed to set executing state", "event_id", e.ID, "err", err)
		return
	}

	execErr := p.executor.Execute(ctx, e)
	if execErr != nil {
		if failErr := p.store.SetFailed(ctx, e.ID, execErr.Error()); failErr != nil {
			p.log.ErrorContext(ctx, "healing: failed to mark event failed", "event_id", e.ID, "err", failErr)
		}
		return
	}

	if err := p.store.SetCompleted(ctx, e.ID); err != nil {
		p.log.ErrorContext(ctx, "healing: failed to mark event completed", "event_id", e.ID, "err", err)
		return
	}

	if p.learner != nil {
		if err := p.learner.Learn(ctx, e); err != nil {
			p.log.WarnContext(ctx, "healing: learner failed (non-fatal)", "event_id", e.ID, "err", err)
		} else {
			_ = p.store.SetLearned(ctx, e.ID)
		}
	}
}

// Run starts a background polling loop using errgroup. It polls for stuck
// approved events every 10 seconds and retries their execution.
// Stops cleanly when ctx is cancelled.
func (p *Pipeline) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				p.pollPending(ctx)
			}
		}
	})
	return g.Wait()
}

// pollPending finds events stuck in approved state and retries them.
func (p *Pipeline) pollPending(ctx context.Context) {
	// Poll is org-agnostic in this stub; production would iterate orgs.
	events, err := p.store.ListPending(ctx, uuid.Nil)
	if err != nil {
		p.log.ErrorContext(ctx, "healing: polling pending events failed", "err", err)
		return
	}
	for i := range events {
		e := &events[i]
		if e.State == StateApproved {
			p.executeSync(ctx, e)
		}
	}
}

// riskFor returns the RiskLevel for a given ActionType.
// Unmapped actions default to high (fail-closed).
func riskFor(action ActionType) RiskLevel {
	switch action {
	case ActionCertRotation, ActionCacheClear, ActionConfigRevertMinor, ActionScaleReplica:
		return RiskLow
	case ActionRateLimitAdjust, ActionCanaryRollback, ActionBudgetRealloc:
		return RiskMedium
	case ActionBlockPolicyChange, ActionAPIDeprecation, ActionConsumerSuspend:
		return RiskHigh
	default:
		return RiskHigh
	}
}
