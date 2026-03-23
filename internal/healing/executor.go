package healing

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// DefaultExecutor executes low-risk healing actions as no-ops (stubs).
// Real implementations (cert rotation, scaling) will replace these when
// the respective infrastructure systems are available.
type DefaultExecutor struct {
	log *slog.Logger
}

// NewDefaultExecutor creates a DefaultExecutor with the default logger.
func NewDefaultExecutor() *DefaultExecutor {
	return &DefaultExecutor{log: slog.Default()}
}

// CanExecute returns true only for the four low-risk action types that
// this executor handles. All other actions are rejected.
func (e *DefaultExecutor) CanExecute(action ActionType) bool {
	switch action {
	case ActionCertRotation, ActionCacheClear, ActionConfigRevertMinor, ActionScaleReplica:
		return true
	}
	return false
}

// Execute performs the remediation action for low-risk events.
// Returns ErrForbidden for action types this executor does not handle.
func (e *DefaultExecutor) Execute(ctx context.Context, ev *Event) error {
	switch ev.ActionType {
	case ActionCertRotation:
		e.log.InfoContext(ctx, "healing: rotating certificate", "event_id", ev.ID)
		return nil
	case ActionCacheClear:
		e.log.InfoContext(ctx, "healing: clearing cache", "event_id", ev.ID)
		return nil
	case ActionConfigRevertMinor:
		e.log.InfoContext(ctx, "healing: reverting minor config change", "event_id", ev.ID)
		return nil
	case ActionScaleReplica:
		e.log.InfoContext(ctx, "healing: scaling replica", "event_id", ev.ID)
		return nil
	default:
		return fmt.Errorf("executing action %q: %w", ev.ActionType, domain.ErrForbidden)
	}
}
