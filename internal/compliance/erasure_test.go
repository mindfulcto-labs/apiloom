package compliance

import (
	"context"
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
