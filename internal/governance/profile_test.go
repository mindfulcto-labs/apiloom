package governance

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// mockAuditLogReader is a test double for AuditLogReader.
type mockAuditLogReader struct {
	records   []AgentAuditRecord
	agentIDs  []uuid.UUID
}

func (m *mockAuditLogReader) GetAgentActivity(_ context.Context, agentID uuid.UUID, _ time.Time) ([]AgentAuditRecord, error) {
	var result []AgentAuditRecord
	for _, r := range m.records {
		if r.AgentID == agentID {
			result = append(result, r)
		}
	}
	return result, nil
}

func (m *mockAuditLogReader) ListActiveAgentIDs(_ context.Context, _ uuid.UUID) ([]uuid.UUID, error) {
	return m.agentIDs, nil
}

// mockGraphWriter is a test double for ontology.GraphWriter.
type mockGraphWriter struct {
	upserted []*domain.GraphNode
}

func (m *mockGraphWriter) UpsertNode(_ context.Context, node *domain.GraphNode) error {
	m.upserted = append(m.upserted, node)
	return nil
}

func (m *mockGraphWriter) UpsertEdge(_ context.Context, _ *domain.GraphEdge) error {
	return nil
}

func (m *mockGraphWriter) DeleteNode(_ context.Context, _ domain.NodeType, _ uuid.UUID) error {
	return nil
}

func TestBehaviorProfiler_EmptyActivity(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	reader := &mockAuditLogReader{records: nil}
	writer := &mockGraphWriter{}
	profiler := NewBehaviorProfiler(reader, writer, 1)

	profile, err := profiler.ComputeProfile(context.Background(), agentID)
	require.NoError(t, err)
	assert.NotNil(t, profile)
	assert.Empty(t, profile.TopTools)
	assert.Equal(t, 0.0, profile.ErrorRate)
}

func TestBehaviorProfiler_ToolCallAggregation(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	now := time.Now()

	records := []AgentAuditRecord{
		{AgentID: agentID, ToolName: "search", LatencyMS: 10, Status: "success", CreatedAt: now},
		{AgentID: agentID, ToolName: "search", LatencyMS: 20, Status: "success", CreatedAt: now},
		{AgentID: agentID, ToolName: "search", LatencyMS: 30, Status: "success", CreatedAt: now},
	}

	reader := &mockAuditLogReader{records: records}
	writer := &mockGraphWriter{}
	profiler := NewBehaviorProfiler(reader, writer, 1)

	profile, err := profiler.ComputeProfile(context.Background(), agentID)
	require.NoError(t, err)
	require.Len(t, profile.TopTools, 1)
	assert.Equal(t, "search", profile.TopTools[0].ToolName)
	assert.Equal(t, 3, profile.TopTools[0].CallCount)
	assert.InDelta(t, 20.0, profile.AvgLatencyMS, 0.1)
}

func TestBehaviorProfiler_ErrorRate(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	now := time.Now()

	records := make([]AgentAuditRecord, 0, 10)
	for i := 0; i < 9; i++ {
		records = append(records, AgentAuditRecord{
			AgentID: agentID, ToolName: "tool", Status: "success",
			LatencyMS: 10, CreatedAt: now,
		})
	}
	records = append(records, AgentAuditRecord{
		AgentID: agentID, ToolName: "tool", Status: "error",
		LatencyMS: 10, CreatedAt: now,
	})

	reader := &mockAuditLogReader{records: records}
	writer := &mockGraphWriter{}
	profiler := NewBehaviorProfiler(reader, writer, 1)

	profile, err := profiler.ComputeProfile(context.Background(), agentID)
	require.NoError(t, err)
	assert.InDelta(t, 0.1, profile.ErrorRate, 0.001)
}

func TestBehaviorProfiler_Flush_WritesGraphNode(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	orgID := uuid.New()

	reader := &mockAuditLogReader{}
	writer := &mockGraphWriter{}
	profiler := NewBehaviorProfiler(reader, writer, 1)

	profile := &AgentBehaviorProfile{
		ComputedAt:          time.Now(),
		WindowHours:         1,
		CallFrequencyPerHour: 5.0,
		ErrorRate:           0.02,
	}

	err := profiler.Flush(context.Background(), agentID, orgID, profile)
	require.NoError(t, err)
	require.Len(t, writer.upserted, 1)

	node := writer.upserted[0]
	assert.Equal(t, domain.NodeTypeAgent, node.Type)
	assert.Equal(t, agentID, node.ID)
	assert.Equal(t, orgID, node.OrgID)

	// Properties should be valid JSON containing the profile.
	var props map[string]any
	err = json.Unmarshal(node.Properties, &props)
	require.NoError(t, err)
	assert.Contains(t, props, "computed_at")
}
