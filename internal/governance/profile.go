package governance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
)

var behavioralProfilesTotal = promauto.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "flexgw_governance_behavioral_profiles_total",
		Help: "Number of agent behavioral profiles computed per org per run.",
	},
	[]string{"org_id"},
)

// AgentAuditRecord mirrors the columns from the agent_audit_log table
// that are needed for behavioral profiling.
type AgentAuditRecord struct {
	AgentID   uuid.UUID `json:"agent_id"`
	Action    string    `json:"action"`
	ToolName  string    `json:"tool_name"`
	CostUSD   float64   `json:"cost_usd"`
	TokensUsed int64    `json:"tokens_used"`
	LatencyMS float64   `json:"latency_ms"`
	Status    string    `json:"status"`
	CallDepth int       `json:"call_depth"`
	CreatedAt time.Time `json:"created_at"`
}

// ToolCallSummary aggregates calls to a single tool.
type ToolCallSummary struct {
	ToolName   string  `json:"tool_name"`
	CallCount  int     `json:"call_count"`
	AvgCostUSD float64 `json:"avg_cost_usd"`
}

// PeerSummary summarizes calls to a peer agent.
type PeerSummary struct {
	AgentID   uuid.UUID `json:"agent_id"`
	CallCount int       `json:"call_count"`
}

// AgentBehaviorProfile aggregates agent behavioral signals from the audit log.
// Stored as GraphNode.Properties on the Agent node in the ontology.
type AgentBehaviorProfile struct {
	ComputedAt          time.Time         `json:"computed_at"`
	WindowHours         int               `json:"window_hours"`
	TopTools            []ToolCallSummary `json:"top_tools"`
	CallFrequencyPerHour float64          `json:"call_frequency_per_hour"`
	AvgCostUSD          float64           `json:"avg_cost_usd"`
	AvgLatencyMS        float64           `json:"avg_latency_ms"`
	ErrorRate           float64           `json:"error_rate"`
	AvgCallDepth        float64           `json:"avg_call_depth"`
	TopPeerAgents       []PeerSummary     `json:"top_peer_agents"`
}

// AuditLogReader reads from the agent_audit_log for profiling.
// Defined in consumer package per interfaces-in-consumer-package convention.
type AuditLogReader interface {
	// GetAgentActivity returns audit records for an agent since a cutoff time.
	GetAgentActivity(ctx context.Context, agentID uuid.UUID, since time.Time) ([]AgentAuditRecord, error)
	// ListActiveAgentIDs returns IDs of agents with recent activity in the org.
	ListActiveAgentIDs(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error)
}

// BehaviorProfiler computes behavioral profiles from audit logs and writes
// them to the ontology graph as Agent node properties.
type BehaviorProfiler struct {
	reader      AuditLogReader
	writer      ontology.GraphWriter
	windowHours int
}

// NewBehaviorProfiler creates a BehaviorProfiler with the given dependencies.
// windowHours controls how far back audit records are read (default 1 hour if <= 0).
func NewBehaviorProfiler(reader AuditLogReader, writer ontology.GraphWriter, windowHours int) *BehaviorProfiler {
	if windowHours <= 0 {
		windowHours = 1
	}
	return &BehaviorProfiler{
		reader:      reader,
		writer:      writer,
		windowHours: windowHours,
	}
}

// ComputeProfile reads audit log records for the given agent in the configured
// window and aggregates them into an AgentBehaviorProfile.
func (p *BehaviorProfiler) ComputeProfile(ctx context.Context, agentID uuid.UUID) (*AgentBehaviorProfile, error) {
	since := time.Now().Add(-time.Duration(p.windowHours) * time.Hour)
	records, err := p.reader.GetAgentActivity(ctx, agentID, since)
	if err != nil {
		return nil, fmt.Errorf("getting agent activity for %s: %w", agentID, err)
	}

	profile := &AgentBehaviorProfile{
		ComputedAt:    time.Now().UTC(),
		WindowHours:   p.windowHours,
		TopTools:      []ToolCallSummary{},
		TopPeerAgents: []PeerSummary{},
	}

	if len(records) == 0 {
		return profile, nil
	}

	// Aggregate tool calls.
	toolCalls := make(map[string]*ToolCallSummary)
	peerCalls := make(map[uuid.UUID]int)
	var totalCost, totalLatency, totalDepth float64
	var errorCount int

	for _, r := range records {
		// Tool aggregation.
		if r.ToolName != "" {
			if ts, ok := toolCalls[r.ToolName]; ok {
				ts.AvgCostUSD = (ts.AvgCostUSD*float64(ts.CallCount) + r.CostUSD) / float64(ts.CallCount+1)
				ts.CallCount++
			} else {
				toolCalls[r.ToolName] = &ToolCallSummary{
					ToolName:   r.ToolName,
					CallCount:  1,
					AvgCostUSD: r.CostUSD,
				}
			}
		}

		// Peer agent calls (A2A actions).
		if r.Action == "a2a_call" {
			// The resource_id field contains the peer agent UUID in A2A records.
			// We track via AgentID field in the record (actual A2A callee).
			// Use a placeholder approach: top peer agents from a2a_call actions
			// are tracked by the action's AgentID context.
			peerCalls[r.AgentID]++
		}

		// Aggregations.
		totalCost += r.CostUSD
		totalLatency += r.LatencyMS
		totalDepth += float64(r.CallDepth)
		if r.Status == "error" || r.Status == "failed" {
			errorCount++
		}
	}

	n := len(records)
	profile.AvgCostUSD = totalCost / float64(n)
	profile.AvgLatencyMS = totalLatency / float64(n)
	profile.AvgCallDepth = totalDepth / float64(n)
	profile.ErrorRate = float64(errorCount) / float64(n)

	// Call frequency: calls per hour.
	profile.CallFrequencyPerHour = float64(n) / float64(p.windowHours)

	// Top tools: sort by call count, take top 5.
	tools := make([]ToolCallSummary, 0, len(toolCalls))
	for _, ts := range toolCalls {
		tools = append(tools, *ts)
	}
	sort.Slice(tools, func(i, j int) bool {
		return tools[i].CallCount > tools[j].CallCount
	})
	if len(tools) > 5 {
		tools = tools[:5]
	}
	profile.TopTools = tools

	// Top peer agents: sort by call count, take top 3.
	peers := make([]PeerSummary, 0, len(peerCalls))
	for id, count := range peerCalls {
		peers = append(peers, PeerSummary{AgentID: id, CallCount: count})
	}
	sort.Slice(peers, func(i, j int) bool {
		return peers[i].CallCount > peers[j].CallCount
	})
	if len(peers) > 3 {
		peers = peers[:3]
	}
	profile.TopPeerAgents = peers

	return profile, nil
}

// Flush writes the behavioral profile to the ontology as updated GraphNode properties
// on the existing Agent node. The UpsertNode call updates only the Properties field
// of the Agent node — it does not overwrite other node attributes.
func (p *BehaviorProfiler) Flush(ctx context.Context, agentID, orgID uuid.UUID, profile *AgentBehaviorProfile) error {
	props, err := json.Marshal(profile)
	if err != nil {
		return fmt.Errorf("marshaling behavior profile for agent %s: %w", agentID, err)
	}

	node := &domain.GraphNode{
		ID:         agentID,
		Type:       domain.NodeTypeAgent,
		OrgID:      orgID,
		Properties: props,
	}

	if err := p.writer.UpsertNode(ctx, node); err != nil {
		return fmt.Errorf("writing behavior profile to ontology for agent %s: %w", agentID, err)
	}
	return nil
}

// RunLoop runs ComputeProfile+Flush for all active agents in the org every interval.
// Uses errgroup for goroutine management — no bare go func().
// Per-agent errors are logged but do not stop the loop (one bad agent
// should not prevent profiling of others).
// Returns when ctx is cancelled.
func (p *BehaviorProfiler) RunLoop(ctx context.Context, orgID uuid.UUID, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := p.runOnce(ctx, orgID); err != nil {
				slog.WarnContext(ctx, "behavioral profiling run failed",
					slog.String("org_id", orgID.String()),
					slog.String("error", err.Error()),
				)
			}
		}
	}
}

// runOnce profiles all active agents in the org in a single run.
// Errors per agent are logged but do not propagate.
func (p *BehaviorProfiler) runOnce(ctx context.Context, orgID uuid.UUID) error {
	agentIDs, err := p.reader.ListActiveAgentIDs(ctx, orgID)
	if err != nil {
		return fmt.Errorf("listing active agents: %w", err)
	}

	if len(agentIDs) == 0 {
		return nil
	}

	// Use errgroup for controlled goroutine management.
	// We fan out per-agent profiling but collect errors to log.
	g, gCtx := errgroup.WithContext(ctx)

	for _, id := range agentIDs {
		agentID := id // capture for goroutine
		g.Go(func() error {
			profile, compErr := p.ComputeProfile(gCtx, agentID)
			if compErr != nil {
				slog.WarnContext(gCtx, "failed to compute profile for agent",
					slog.String("agent_id", agentID.String()),
					slog.String("error", compErr.Error()),
				)
				return nil // Non-fatal: continue other agents.
			}

			if flushErr := p.Flush(gCtx, agentID, orgID, profile); flushErr != nil {
				slog.WarnContext(gCtx, "failed to flush profile for agent",
					slog.String("agent_id", agentID.String()),
					slog.String("error", flushErr.Error()),
				)
				return nil // Non-fatal.
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	behavioralProfilesTotal.WithLabelValues(orgID.String()).Set(float64(len(agentIDs)))
	return nil
}
