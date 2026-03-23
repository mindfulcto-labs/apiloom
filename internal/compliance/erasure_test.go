package compliance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// mockGraphReader implements a minimal graph reader for erasure tests.
type mockGraphReader struct {
	neighbors map[uuid.UUID][]domain.GraphNode
}

func (m *mockGraphReader) GetNode(_ context.Context, _ domain.NodeType, id uuid.UUID) (*domain.GraphNode, error) {
	return &domain.GraphNode{ID: id, Type: domain.NodeTypeConsumer}, nil
}

func (m *mockGraphReader) GetNeighbors(_ context.Context, nodeID uuid.UUID, _ domain.EdgeType) ([]domain.GraphNode, error) {
	if nodes, ok := m.neighbors[nodeID]; ok {
		return nodes, nil
	}
	return nil, nil
}

// mockErasureExecutor records deletion and anonymization calls.
type mockErasureExecutor struct {
	deleted     []EntityRef
	anonymized  []EntityRef
	failOnTable string
}

func (m *mockErasureExecutor) DeleteEntity(_ context.Context, table string, id uuid.UUID) error {
	if table == m.failOnTable {
		return domain.ErrProviderError
	}
	m.deleted = append(m.deleted, EntityRef{Table: table, ID: id, Action: "DELETE"})
	return nil
}

func (m *mockErasureExecutor) AnonymizeEntity(_ context.Context, table string, id uuid.UUID, replacement string) error {
	if table == m.failOnTable {
		return domain.ErrProviderError
	}
	m.anonymized = append(m.anonymized, EntityRef{Table: table, ID: id, Action: "ANONYMIZE"})
	return nil
}

// mockAuditLogger records audit log entries.
type mockAuditLogger struct {
	entries []string
}

func (m *mockAuditLogger) LogErasure(_ context.Context, report *ErasureReport) error {
	m.entries = append(m.entries, "erasure:"+report.ConsumerID.String())
	return nil
}

func TestExecuteErasure_DryRun(t *testing.T) {
	t.Parallel()

	consumerID := uuid.New()
	orgID := uuid.New()
	apiKeyID := uuid.New()
	usageID := uuid.New()

	graph := &mockGraphReader{
		neighbors: map[uuid.UUID][]domain.GraphNode{
			consumerID: {
				{ID: apiKeyID, Type: domain.NodeTypePolicy, Name: "api_keys"},
				{ID: usageID, Type: domain.NodeTypeService, Name: "usage_records"},
			},
		},
	}
	executor := &mockErasureExecutor{}
	logger := &mockAuditLogger{}

	svc := NewErasureService(graph, executor, logger)
	report, err := svc.ExecuteErasure(context.Background(), orgID, consumerID, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !report.DryRun {
		t.Error("expected DryRun=true")
	}
	if report.ConsumerID != consumerID {
		t.Errorf("got ConsumerID %v, want %v", report.ConsumerID, consumerID)
	}

	// Dry run should discover entities but not execute
	totalPlanned := len(report.Deleted) + len(report.Anonymized)
	if totalPlanned == 0 {
		t.Error("expected discovered entities in dry run report")
	}

	// Executor should NOT have been called
	if len(executor.deleted) > 0 || len(executor.anonymized) > 0 {
		t.Error("executor should not be called in dry run")
	}
	// Audit logger should NOT have been called in dry run
	if len(logger.entries) > 0 {
		t.Error("audit logger should not be called in dry run")
	}
}

func TestExecuteErasure_FullErasure(t *testing.T) {
	t.Parallel()

	consumerID := uuid.New()
	orgID := uuid.New()
	apiKeyID := uuid.New()
	auditID := uuid.New()

	graph := &mockGraphReader{
		neighbors: map[uuid.UUID][]domain.GraphNode{
			consumerID: {
				{ID: apiKeyID, Type: domain.NodeTypePolicy, Name: "api_keys"},
				{ID: auditID, Type: domain.NodeTypeService, Name: "audit_entries"},
			},
		},
	}
	executor := &mockErasureExecutor{}
	logger := &mockAuditLogger{}

	svc := NewErasureService(graph, executor, logger)
	report, err := svc.ExecuteErasure(context.Background(), orgID, consumerID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.DryRun {
		t.Error("expected DryRun=false")
	}
	if report.ExecutedAt.IsZero() {
		t.Error("expected non-zero ExecutedAt")
	}

	// Should have deleted and/or anonymized entities
	totalActioned := len(executor.deleted) + len(executor.anonymized)
	if totalActioned == 0 {
		t.Error("expected executor to have performed actions")
	}

	// Audit log should have been written
	if len(logger.entries) == 0 {
		t.Error("expected audit log entry for erasure")
	}
}

func TestExecuteErasure_NoRelatedEntities(t *testing.T) {
	t.Parallel()

	consumerID := uuid.New()
	orgID := uuid.New()

	graph := &mockGraphReader{
		neighbors: map[uuid.UUID][]domain.GraphNode{},
	}
	executor := &mockErasureExecutor{}
	logger := &mockAuditLogger{}

	svc := NewErasureService(graph, executor, logger)
	report, err := svc.ExecuteErasure(context.Background(), orgID, consumerID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(report.Deleted) != 0 && len(report.Anonymized) != 0 {
		t.Error("expected no actions for consumer with no related entities")
	}
}

func TestExecuteErasure_PartialFailure(t *testing.T) {
	t.Parallel()

	consumerID := uuid.New()
	orgID := uuid.New()
	apiKeyID := uuid.New()
	usageID := uuid.New()

	graph := &mockGraphReader{
		neighbors: map[uuid.UUID][]domain.GraphNode{
			consumerID: {
				{ID: apiKeyID, Type: domain.NodeTypePolicy, Name: "api_keys"},
				{ID: usageID, Type: domain.NodeTypeService, Name: "usage_records"},
			},
		},
	}
	executor := &mockErasureExecutor{failOnTable: "api_keys"}
	logger := &mockAuditLogger{}

	svc := NewErasureService(graph, executor, logger)
	report, err := svc.ExecuteErasure(context.Background(), orgID, consumerID, false)
	// Partial failure should still return a report with errors
	if err != nil {
		t.Fatalf("unexpected top-level error: %v", err)
	}

	if len(report.Errors) == 0 {
		t.Error("expected erasure errors in report for partial failure")
	}
}

func TestErasureReport_Fields(t *testing.T) {
	t.Parallel()

	report := &ErasureReport{
		ConsumerID: uuid.New(),
		DryRun:     false,
		Deleted: []EntityRef{
			{Table: "api_keys", ID: uuid.New(), Action: "DELETE"},
		},
		Anonymized: []EntityRef{
			{Table: "audit_entries", ID: uuid.New(), Action: "ANONYMIZE"},
		},
		Errors:     nil,
		ExecutedAt: time.Now(),
	}

	if len(report.Deleted) != 1 {
		t.Errorf("expected 1 deleted, got %d", len(report.Deleted))
	}
	if len(report.Anonymized) != 1 {
		t.Errorf("expected 1 anonymized, got %d", len(report.Anonymized))
	}
	if report.Deleted[0].Action != "DELETE" {
		t.Errorf("expected DELETE action, got %q", report.Deleted[0].Action)
	}
	if report.Anonymized[0].Action != "ANONYMIZE" {
		t.Errorf("expected ANONYMIZE action, got %q", report.Anonymized[0].Action)
	}
}

// ---------------------------------------------------------------------------
// CascadeErasureService tests (pgErasureService — SQL 7-step cascade)
// ---------------------------------------------------------------------------

// mockCascadeQuerier stubs all SQL operations for cascade erasure tests.
type mockCascadeQuerier struct {
	rowsByStep map[string]int64 // step name -> rows affected
	errByStep  map[string]error // step name -> error to return
}

func newMockCascadeQuerier() *mockCascadeQuerier {
	return &mockCascadeQuerier{
		rowsByStep: make(map[string]int64),
		errByStep:  make(map[string]error),
	}
}

func (m *mockCascadeQuerier) DeleteAPIKeys(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["revoke_api_keys"]; ok {
		return 0, err
	}
	return m.rowsByStep["revoke_api_keys"], nil
}

func (m *mockCascadeQuerier) DeleteConsumer(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["delete_consumer"]; ok {
		return 0, err
	}
	return m.rowsByStep["delete_consumer"], nil
}

func (m *mockCascadeQuerier) AnonymizeAuditLog(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["anonymize_audit_log"]; ok {
		return 0, err
	}
	return m.rowsByStep["anonymize_audit_log"], nil
}

func (m *mockCascadeQuerier) DeleteRequestTraces(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["delete_request_traces"]; ok {
		return 0, err
	}
	return m.rowsByStep["delete_request_traces"], nil
}

func (m *mockCascadeQuerier) PruneOntologyNode(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["prune_ontology_node"]; ok {
		return 0, err
	}
	return m.rowsByStep["prune_ontology_node"], nil
}

func (m *mockCascadeQuerier) AnonymizeMetricLabels(ctx context.Context, consumerID string) (int64, error) {
	if err, ok := m.errByStep["anonymize_metric_labels"]; ok {
		return 0, err
	}
	return m.rowsByStep["anonymize_metric_labels"], nil
}

func (m *mockCascadeQuerier) RecordErasureEvidence(ctx context.Context, consumerID string) error {
	if err, ok := m.errByStep["record_erasure_evidence"]; ok {
		return err
	}
	return nil
}

func TestCascadeErasureService_Erase_SevenSteps(t *testing.T) {
	t.Parallel()

	q := newMockCascadeQuerier()
	q.rowsByStep["revoke_api_keys"] = 3
	q.rowsByStep["delete_consumer"] = 1
	q.rowsByStep["delete_request_traces"] = 42

	svc := NewCascadeErasureService(q)
	report, err := svc.Erase(context.Background(), "consumer-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.ConsumerID != "consumer-123" {
		t.Errorf("got ConsumerID %q, want %q", report.ConsumerID, "consumer-123")
	}

	// Exactly 7 steps must be recorded.
	if len(report.Steps) != 7 {
		t.Errorf("expected 7 steps, got %d", len(report.Steps))
	}

	// TotalRows must equal sum of all step rows.
	// revoke_api_keys=3, delete_consumer=1, delete_request_traces=42, record_erasure_evidence=1 → 47.
	wantTotal := int64(3 + 1 + 42 + 1)
	if report.TotalRows != wantTotal {
		t.Errorf("got TotalRows %d, want %d", report.TotalRows, wantTotal)
	}

	// CompletedAt must be set.
	if report.CompletedAt.IsZero() {
		t.Error("expected CompletedAt to be set")
	}

	// Duration must be non-negative.
	if report.Duration < 0 {
		t.Errorf("expected non-negative Duration, got %v", report.Duration)
	}
}

func TestCascadeErasureService_Erase_BestEffort_PartialFailure(t *testing.T) {
	t.Parallel()

	q := newMockCascadeQuerier()
	q.errByStep["delete_request_traces"] = errors.New("db timeout")
	q.rowsByStep["revoke_api_keys"] = 2
	q.rowsByStep["delete_consumer"] = 1

	svc := NewCascadeErasureService(q)
	// Erase must not return an error even when a step fails.
	report, err := svc.Erase(context.Background(), "consumer-456")
	if err != nil {
		t.Fatalf("Erase should return nil error on partial failure, got: %v", err)
	}

	// Still 7 steps reported.
	if len(report.Steps) != 7 {
		t.Errorf("expected 7 steps, got %d", len(report.Steps))
	}

	// The failing step must record the error.
	var foundErr bool
	for _, step := range report.Steps {
		if step.Name == "delete_request_traces" && step.Error != "" {
			foundErr = true
			break
		}
	}
	if !foundErr {
		t.Error("expected delete_request_traces step to record its error")
	}
}

func TestCascadeErasureService_Erase_Idempotent(t *testing.T) {
	t.Parallel()

	q := newMockCascadeQuerier()
	// Second call: all steps return 0 rows (consumer already erased).

	svc := NewCascadeErasureService(q)
	report, err := svc.Erase(context.Background(), "already-erased-consumer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Evidence row is always recorded even for already-erased consumers.
	// All data steps return 0 rows; only evidence step adds 1.
	if report.TotalRows != 1 {
		t.Errorf("expected 1 row (evidence) for already-erased consumer, got %d", report.TotalRows)
	}

	// Must still produce a valid report.
	if len(report.Steps) != 7 {
		t.Errorf("expected 7 steps, got %d", len(report.Steps))
	}
}
