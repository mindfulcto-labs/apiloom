package compliance

import (
	"context"
	"fmt"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// EntityRef identifies a single entity affected by an erasure operation.
type EntityRef struct {
	Table  string    `json:"table"`
	ID     uuid.UUID `json:"id"`
	Action string    `json:"action"` // "DELETE" or "ANONYMIZE"
}

// ErasureError records a single entity-level failure during erasure.
type ErasureError struct {
	Entity EntityRef `json:"entity"`
	Err    string    `json:"error"`
}

// ErasureReport summarizes the outcome of an erasure operation.
type ErasureReport struct {
	ConsumerID uuid.UUID      `json:"consumer_id"`
	DryRun     bool           `json:"dry_run"`
	Deleted    []EntityRef    `json:"deleted,omitempty"`
	Anonymized []EntityRef    `json:"anonymized,omitempty"`
	Errors     []ErasureError `json:"errors,omitempty"`
	ExecutedAt time.Time      `json:"executed_at"`
}

// ErasureGraphReader is the subset of graph operations needed for cascade discovery.
type ErasureGraphReader interface {
	GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error)
}

// ErasureExecutor performs the actual data deletion/anonymization.
// In production this wraps pgxpool transactions; tests use mocks.
type ErasureExecutor interface {
	DeleteEntity(ctx context.Context, table string, id uuid.UUID) error
	AnonymizeEntity(ctx context.Context, table string, id uuid.UUID, replacement string) error
}

// ErasureAuditLogger logs erasure events to an immutable audit log.
type ErasureAuditLogger interface {
	LogErasure(ctx context.Context, report *ErasureReport) error
}

// ErasureService orchestrates right-to-erasure operations using the ontology
// graph to discover all entities related to a consumer, then deleting or
// anonymizing each one.
type ErasureService struct {
	graph    ErasureGraphReader
	executor ErasureExecutor
	audit    ErasureAuditLogger
}

// NewErasureService creates an ErasureService with the given dependencies.
func NewErasureService(graph ErasureGraphReader, executor ErasureExecutor, audit ErasureAuditLogger) *ErasureService {
	return &ErasureService{
		graph:    graph,
		executor: executor,
		audit:    audit,
	}
}

// erasureAction determines whether an entity should be deleted or anonymized
// based on its type/name. Audit entries are anonymized; everything else is deleted.
func erasureAction(node domain.GraphNode) string {
	if node.Name == "audit_entries" || node.Name == "audit_logs" {
		return "ANONYMIZE"
	}
	return "DELETE"
}

// ExecuteErasure discovers all entities related to the consumer via the ontology
// graph and either deletes or anonymizes them.
//
// If dryRun is true, returns a report of what would be deleted without executing.
// Each deletion is logged to the immutable audit log.
func (es *ErasureService) ExecuteErasure(ctx context.Context, orgID, consumerID uuid.UUID, dryRun bool) (*ErasureReport, error) {
	report := &ErasureReport{
		ConsumerID: consumerID,
		DryRun:     dryRun,
		ExecutedAt: time.Now(),
	}

	// Discover all entities related to this consumer via the ontology graph.
	neighbors, err := es.graph.GetNeighbors(ctx, consumerID, domain.EdgeTypeOwns)
	if err != nil {
		return nil, fmt.Errorf("discovering related entities for consumer %s: %w", consumerID, err)
	}

	// Classify each entity as DELETE or ANONYMIZE.
	for _, node := range neighbors {
		action := erasureAction(node)
		ref := EntityRef{
			Table:  node.Name,
			ID:     node.ID,
			Action: action,
		}

		switch action {
		case "ANONYMIZE":
			report.Anonymized = append(report.Anonymized, ref)
		default:
			report.Deleted = append(report.Deleted, ref)
		}
	}

	// Dry run: return discovered plan without executing.
	if dryRun {
		return report, nil
	}

	// Execute deletions and anonymizations.
	for i, ref := range report.Deleted {
		if execErr := es.executor.DeleteEntity(ctx, ref.Table, ref.ID); execErr != nil {
			report.Errors = append(report.Errors, ErasureError{
				Entity: ref,
				Err:    execErr.Error(),
			})
			// Mark as failed by clearing from the success list later
			report.Deleted[i].Action = "FAILED"
		}
	}

	// Remove failed entries from Deleted list.
	report.Deleted = filterSuccessful(report.Deleted)

	for i, ref := range report.Anonymized {
		replacement := fmt.Sprintf("ERASED-%s", hashID(consumerID))
		if execErr := es.executor.AnonymizeEntity(ctx, ref.Table, ref.ID, replacement); execErr != nil {
			report.Errors = append(report.Errors, ErasureError{
				Entity: ref,
				Err:    execErr.Error(),
			})
			report.Anonymized[i].Action = "FAILED"
		}
	}

	report.Anonymized = filterSuccessful(report.Anonymized)

	// Log to immutable audit.
	if auditErr := es.audit.LogErasure(ctx, report); auditErr != nil {
		return report, fmt.Errorf("logging erasure audit for consumer %s: %w", consumerID, auditErr)
	}

	return report, nil
}

// filterSuccessful removes entries marked as FAILED.
func filterSuccessful(refs []EntityRef) []EntityRef {
	result := make([]EntityRef, 0, len(refs))
	for _, ref := range refs {
		if ref.Action != "FAILED" {
			result = append(result, ref)
		}
	}
	return result
}

// hashID produces a short hash prefix for anonymization replacement strings.
func hashID(id uuid.UUID) string {
	s := id.String()
	if len(s) >= 8 {
		return s[:8]
	}
	return s
}

// ---------------------------------------------------------------------------
// CascadeErasureService — SQL-based 7-subsystem GDPR right-to-erasure cascade
// ---------------------------------------------------------------------------

// CascadeStep documents the outcome of a single erasure subsystem step.
type CascadeStep struct {
	Name         string        `json:"name"`
	RowsAffected int64         `json:"rows_affected"`
	Duration     time.Duration `json:"duration_ns"`
	Error        string        `json:"error,omitempty"`
}

// CascadeErasureReport summarises the full 7-step erasure outcome.
type CascadeErasureReport struct {
	ConsumerID  string        `json:"consumer_id"`
	Steps       []CascadeStep `json:"steps"`
	TotalRows   int64         `json:"total_rows"`
	Duration    time.Duration `json:"duration_ns"`
	CompletedAt time.Time     `json:"completed_at"`
}

// CascadeQuerier defines the SQL operations required for 7-step cascade erasure.
// Defined in the compliance (consumer) package per interfaces-in-consumer-package rule.
type CascadeQuerier interface {
	DeleteAPIKeys(ctx context.Context, consumerID string) (int64, error)
	DeleteConsumer(ctx context.Context, consumerID string) (int64, error)
	AnonymizeAuditLog(ctx context.Context, consumerID string) (int64, error)
	DeleteRequestTraces(ctx context.Context, consumerID string) (int64, error)
	PruneOntologyNode(ctx context.Context, consumerID string) (int64, error)
	AnonymizeMetricLabels(ctx context.Context, consumerID string) (int64, error)
	RecordErasureEvidence(ctx context.Context, consumerID string) error
}

// cascadeErasureService implements GDPR right-to-erasure cascade across all 7 subsystems.
type cascadeErasureService struct {
	q CascadeQuerier
}

// NewCascadeErasureService creates a CascadeErasureService backed by the provided CascadeQuerier.
func NewCascadeErasureService(q CascadeQuerier) *cascadeErasureService {
	return &cascadeErasureService{q: q}
}

// runStep executes fn, records timing and any error, and returns an CascadeStep.
// runStep never propagates errors — best-effort model for GDPR cascade.
func runStep(ctx context.Context, name string, fn func() (int64, error)) CascadeStep {
	start := time.Now()
	rows, err := fn()
	step := CascadeStep{
		Name:         name,
		RowsAffected: rows,
		Duration:     time.Since(start),
	}
	if err != nil {
		step.Error = err.Error()
	}
	return step
}

// Erase executes all 7 erasure steps for the given consumerID.
// Steps run sequentially. If a step fails, execution continues (best-effort).
// The returned error is always nil — failures are recorded in CascadeStep.Error.
// A second Erase call for the same consumerID returns a report with 0 rows (idempotent).
func (s *cascadeErasureService) Erase(ctx context.Context, consumerID string) (CascadeErasureReport, error) {
	start := time.Now()

	// Impose a 60-second ceiling for the full cascade.
	eraseCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	steps := make([]CascadeStep, 0, 7)

	// Step 1: Revoke all API keys for consumer.
	steps = append(steps, runStep(eraseCtx, "revoke_api_keys", func() (int64, error) {
		return s.q.DeleteAPIKeys(eraseCtx, consumerID)
	}))

	// Step 2: Delete consumer record.
	steps = append(steps, runStep(eraseCtx, "delete_consumer", func() (int64, error) {
		return s.q.DeleteConsumer(eraseCtx, consumerID)
	}))

	// Step 3: Anonymize audit log entries for consumer.
	// Note: immutable_audit_log has append-only enforcement via DB trigger.
	// This step records 0 rows on that table; best-effort model accepts non-fatal outcome.
	steps = append(steps, runStep(eraseCtx, "anonymize_audit_log", func() (int64, error) {
		return s.q.AnonymizeAuditLog(eraseCtx, consumerID)
	}))

	// Step 4: Delete request traces.
	steps = append(steps, runStep(eraseCtx, "delete_request_traces", func() (int64, error) {
		return s.q.DeleteRequestTraces(eraseCtx, consumerID)
	}))

	// Step 5: Prune ontology consumer node (Apache AGE Cypher DELETE).
	steps = append(steps, runStep(eraseCtx, "prune_ontology_node", func() (int64, error) {
		return s.q.PruneOntologyNode(eraseCtx, consumerID)
	}))

	// Step 6: Anonymize metrics labels for consumer.
	steps = append(steps, runStep(eraseCtx, "anonymize_metric_labels", func() (int64, error) {
		return s.q.AnonymizeMetricLabels(eraseCtx, consumerID)
	}))

	// Step 7: Log erasure as compliance evidence (proof of execution).
	evidenceStep := CascadeStep{Name: "record_erasure_evidence"}
	evStart := time.Now()
	if err := s.q.RecordErasureEvidence(eraseCtx, consumerID); err != nil {
		evidenceStep.Error = err.Error()
	} else {
		evidenceStep.RowsAffected = 1
	}
	evidenceStep.Duration = time.Since(evStart)
	steps = append(steps, evidenceStep)

	// Aggregate total rows.
	var totalRows int64
	for _, step := range steps {
		totalRows += step.RowsAffected
	}

	return CascadeErasureReport{
		ConsumerID:  consumerID,
		Steps:       steps,
		TotalRows:   totalRows,
		Duration:    time.Since(start),
		CompletedAt: time.Now(),
	}, nil
}
