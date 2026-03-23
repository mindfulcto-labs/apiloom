package compliance

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// Framework identifies a compliance standard.
type Framework string

const (
	SOC2    Framework = "soc2"
	GDPR    Framework = "gdpr"
	HIPAA   Framework = "hipaa"
	PCIDSS  Framework = "pcidss"
	EUAIAct Framework = "eu_ai_act"
)

// AllFrameworks returns all supported compliance frameworks.
func AllFrameworks() []Framework {
	return []Framework{SOC2, GDPR, HIPAA, PCIDSS, EUAIAct}
}

// EngineControlStatus is the string-typed status used by the engine layer (distinct from the
// legacy ControlStatus int type used by the v0.5.0 SystemProber approach).
type EngineControlStatus string

const (
	EngineStatusPassing       EngineControlStatus = "passing"
	EngineStatusFailing       EngineControlStatus = "failing"
	EngineStatusError         EngineControlStatus = "error"
	EngineStatusNotApplicable EngineControlStatus = "not_applicable"
)

// EngineEvidence is a key/value pair documenting what was checked and what was found.
type EngineEvidence struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EngineControlResult captures the outcome of evaluating a single framework control.
type EngineControlResult struct {
	ControlID   string
	Framework   Framework
	Status      EngineControlStatus
	Score       float64
	Evidence    []EngineEvidence
	EvaluatedAt time.Time
	Error       string
}

// ComplianceReport is the aggregate result of evaluating all controls for a framework.
type ComplianceReport struct {
	Framework      Framework
	ReadinessScore float64 // 0.0 – 1.0 (passing / total)
	Controls       []EngineControlResult
	GeneratedAt    time.Time
}

// OIDCConfig carries OIDC provider configuration data returned by the Querier.
type OIDCConfig struct {
	MFARequired bool
}

// Querier is the interface controls use to read live platform state.
// Defined in the consumer (compliance) package per Go interface-in-consumer rule.
type Querier interface {
	// CountFailedAuthLast24h returns the count of failed authentication attempts in the last 24 hours.
	CountFailedAuthLast24h(ctx context.Context) (int64, error)

	// CountRoutesWithoutBlock returns the number of routes missing the named block.
	CountRoutesWithoutBlock(ctx context.Context, blockName string) (int64, error)

	// CountUnprocessedErasureRequests returns the number of erasure requests older than olderThan.
	CountUnprocessedErasureRequests(ctx context.Context, olderThan time.Duration) (int64, error)

	// GetOIDCConfig returns the OIDC provider configuration.
	GetOIDCConfig(ctx context.Context) (OIDCConfig, error)

	// CountRoutesTotal returns the total number of configured routes.
	CountRoutesTotal(ctx context.Context) (int64, error)

	// GetTLSMinVersion returns the minimum TLS version configured globally.
	GetTLSMinVersion(ctx context.Context) (string, error)
}

// EvidencePersister persists control evaluation results and readiness scores.
type EvidencePersister interface {
	// PersistEvidence stores one control evaluation result as evidence.
	PersistEvidence(ctx context.Context, result EngineControlResult) error

	// UpsertScore updates the readiness score for a framework.
	UpsertScore(ctx context.Context, fw Framework, score float64) error

	// GetScores returns the latest cached readiness scores for all frameworks.
	GetScores(ctx context.Context) (map[Framework]float64, error)
}

// EngineControl is a single compliance control with evaluation logic.
type EngineControl struct {
	ID          string
	Framework   Framework
	Title       string
	Description string
	Evaluate    func(ctx context.Context, q Querier) (EngineControlResult, error)
}

// scoreFromStatus converts a status to a numeric score.
func scoreFromStatus(s EngineControlStatus) float64 {
	switch s {
	case EngineStatusPassing:
		return 1.0
	case EngineStatusNotApplicable:
		return 1.0 // not applicable = not a failure
	default:
		return 0.0
	}
}

// --- Registry ---

var (
	registryMu   sync.RWMutex
	controlRegistry []EngineControl
)

// RegisterControls registers controls into the global registry.
// Called by init() in each controls_*.go file.
func RegisterControls(controls ...EngineControl) {
	registryMu.Lock()
	defer registryMu.Unlock()
	controlRegistry = append(controlRegistry, controls...)
}

// RegisteredControls returns a copy of all registered controls.
func RegisteredControls() []EngineControl {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]EngineControl, len(controlRegistry))
	copy(out, controlRegistry)
	return out
}

// --- ComplianceEngine ---

// ComplianceEngine evaluates framework controls and stores evidence.
type ComplianceEngine interface {
	Evaluate(ctx context.Context, fw Framework) (ComplianceReport, error)
	GetReadiness(ctx context.Context) (map[Framework]float64, error)
	StartScheduler(ctx context.Context) error
}

// pgComplianceEngine is the production implementation backed by Postgres.
type pgComplianceEngine struct {
	q         Querier
	persister EvidencePersister
	log       *slog.Logger
}

// NewComplianceEngine creates a ComplianceEngine that uses the provided Querier and EvidencePersister.
// All registered controls from all 5 framework files are available (loaded via init()).
func NewComplianceEngine(q Querier, p EvidencePersister) ComplianceEngine {
	return &pgComplianceEngine{
		q:         q,
		persister: p,
		log:       slog.Default(),
	}
}

// Evaluate runs all controls for the given framework and returns a ComplianceReport.
// Each ControlResult is persisted as evidence. The readiness score is upserted after all controls run.
func (e *pgComplianceEngine) Evaluate(ctx context.Context, fw Framework) (ComplianceReport, error) {
	evalCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	controls := controlsForFramework(fw)

	report := ComplianceReport{
		Framework:   fw,
		GeneratedAt: time.Now(),
		Controls:    make([]EngineControlResult, 0, len(controls)),
	}

	var passing, total int

	for _, ctrl := range controls {
		result, err := ctrl.Evaluate(evalCtx, e.q)
		if err != nil {
			result = EngineControlResult{
				ControlID:   ctrl.ID,
				Framework:   fw,
				Status:      EngineStatusError,
				Score:       0.0,
				Error:       err.Error(),
				EvaluatedAt: time.Now(),
			}
		}

		// Persist evidence (non-fatal on error).
		if persistErr := e.persister.PersistEvidence(evalCtx, result); persistErr != nil {
			e.log.WarnContext(evalCtx, "compliance: failed to persist evidence",
				"control", ctrl.ID, "err", persistErr)
		}

		if result.Status != EngineStatusNotApplicable {
			total++
			if result.Status == EngineStatusPassing {
				passing++
			}
		}

		report.Controls = append(report.Controls, result)
	}

	if total > 0 {
		report.ReadinessScore = float64(passing) / float64(total)
	}

	// Upsert cached score (non-fatal).
	if upsertErr := e.persister.UpsertScore(evalCtx, fw, report.ReadinessScore); upsertErr != nil {
		e.log.WarnContext(evalCtx, "compliance: failed to upsert score",
			"framework", fw, "err", upsertErr)
	}

	return report, nil
}

// GetReadiness returns cached readiness scores (refreshed by the scheduler).
func (e *pgComplianceEngine) GetReadiness(ctx context.Context) (map[Framework]float64, error) {
	return e.persister.GetScores(ctx)
}

// StartScheduler starts a background goroutine that evaluates all frameworks every 6 hours.
// An initial evaluation is performed after a 10-second delay.
// Uses errgroup to manage the goroutine lifecycle. Blocks until ctx is cancelled.
func (e *pgComplianceEngine) StartScheduler(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		// Initial delay before first evaluation.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}

		if err := e.evaluateAll(ctx); err != nil {
			e.log.WarnContext(ctx, "compliance: initial scheduler evaluation failed", "err", err)
		}

		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				if err := e.evaluateAll(ctx); err != nil {
					e.log.WarnContext(ctx, "compliance: scheduled evaluation failed", "err", err)
				}
			}
		}
	})

	return g.Wait()
}

// evaluateAll runs Evaluate for every registered framework.
func (e *pgComplianceEngine) evaluateAll(ctx context.Context) error {
	for _, fw := range AllFrameworks() {
		if _, err := e.Evaluate(ctx, fw); err != nil {
			return fmt.Errorf("evaluating framework %s: %w", fw, err)
		}
	}
	return nil
}

// controlsForFramework returns all registered controls for the given framework.
func controlsForFramework(fw Framework) []EngineControl {
	all := RegisteredControls()
	out := make([]EngineControl, 0, 8)
	for _, c := range all {
		if c.Framework == fw {
			out = append(out, c)
		}
	}
	return out
}
