package ontology

import (
	"context"
	"fmt"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IntelligenceResult is the unified response for any intelligence query.
// Defined in ontology package (not domain/) to avoid circular import with domain/graph types.
type IntelligenceResult struct {
	// Answer is the human-readable synthesis from the LLM or metric SQL.
	Answer string

	// Evidence lists the data items used to ground the answer.
	Evidence []domain.EvidenceItem

	// CypherQuery is the Cypher query used (if applicable).
	CypherQuery string

	// MetricQueries are the SQL queries used for metric lookups (if applicable).
	MetricQueries []string

	// Nodes contains raw graph nodes from Cypher execution (if applicable).
	Nodes []domain.GraphNode

	// MetricRows contains raw metric query results (if applicable).
	MetricRows []map[string]any

	// Confidence is the classification confidence [0.0, 1.0].
	Confidence float64

	// QueryType is the classified intent type.
	QueryType domain.QueryType

	// DurationMs is the total execution time in milliseconds.
	DurationMs int64

	// SuggestedActions contains optional follow-up suggestions.
	SuggestedActions []string
}

// IntelligencePipeline is the unified entry point for all intelligence queries.
// It classifies intent and routes to the correct handler:
//   - Graph (structural): DeterministicCypherGenerator → GraphRAGSynthesizer fallback
//   - Metric: MetricCatalog SQL builder
//   - Hybrid: both graph + metric, results merged
//
// Admin-time only — never on the data plane hot path.
type IntelligencePipeline struct {
	classifier  *IntentClassifier
	generator   *DeterministicCypherGenerator
	synthesizer *GraphRAGSynthesizer
	executor    CypherExecutor
	catalog     *MetricCatalog
	pool        *pgxpool.Pool // for metric SQL execution (may be nil in tests)
}

// NewIntelligencePipeline creates a new IntelligencePipeline.
func NewIntelligencePipeline(
	executor CypherExecutor,
	synthesizer *GraphRAGSynthesizer,
	pool *pgxpool.Pool,
) *IntelligencePipeline {
	return &IntelligencePipeline{
		classifier:  NewIntentClassifier(),
		generator:   NewDeterministicCypherGenerator(),
		synthesizer: synthesizer,
		executor:    executor,
		catalog:     NewMetricCatalog(),
		pool:        pool,
	}
}

// Execute classifies the question and routes it to the appropriate handler.
// Target: < 2 seconds for any query.
func (p *IntelligencePipeline) Execute(
	ctx context.Context,
	question string,
	orgID uuid.UUID,
) (*IntelligenceResult, error) {
	intent := p.classifier.Classify(question)
	return p.ExecuteWithIntent(ctx, intent, orgID)
}

// ExecuteWithIntent executes the pipeline with a pre-classified intent.
// Used in tests to bypass the classifier.
func (p *IntelligencePipeline) ExecuteWithIntent(
	ctx context.Context,
	intent domain.QueryIntent,
	orgID uuid.UUID,
) (*IntelligenceResult, error) {
	start := time.Now()

	var result *IntelligenceResult
	var err error

	switch intent.Type {
	case domain.QueryTypeMetric:
		result, err = p.handleMetric(ctx, intent, orgID, start)
	case domain.QueryTypeHybrid:
		result, err = p.handleHybrid(ctx, intent, orgID, start)
	default: // graph
		result, err = p.handleGraph(ctx, intent, orgID, start)
	}

	if err != nil {
		return nil, err
	}

	// Ensure DurationMs is always set.
	if result != nil && result.DurationMs == 0 {
		result.DurationMs = time.Since(start).Milliseconds()
	}

	return result, nil
}

// handleGraph handles QueryTypeGraph.
// Priority:
//  1. If NeedsRAG=false: try DeterministicCypherGenerator → if matched, execute + return
//  2. If no match OR NeedsRAG=true: delegate to GraphRAGSynthesizer
func (p *IntelligencePipeline) handleGraph(
	ctx context.Context,
	intent domain.QueryIntent,
	orgID uuid.UUID,
	start time.Time,
) (*IntelligenceResult, error) {
	// Try deterministic Cypher first (unless caller explicitly flagged NeedsRAG).
	if !intent.NeedsRAG {
		cypher, matched, err := p.generator.Generate(ctx, intent, orgID)
		if err != nil {
			return nil, fmt.Errorf("generating cypher: %w", err)
		}
		if matched {
			rows, err := p.executor.ExecuteCypher(ctx, cypher)
			if err != nil {
				return nil, fmt.Errorf("executing cypher: %w", err)
			}
			return &IntelligenceResult{
				CypherQuery: cypher,
				MetricRows:  rows,
				QueryType:   domain.QueryTypeGraph,
				Confidence:  intent.Confidence,
				DurationMs:  time.Since(start).Milliseconds(),
			}, nil
		}
	}

	// Fall through to Graph RAG (no pattern matched, or NeedsRAG was true).
	result, err := p.synthesizer.Synthesize(ctx, intent.RawQuestion, intent, orgID)
	if err != nil {
		return nil, err
	}
	result.QueryType = domain.QueryTypeGraph
	return result, nil
}

// handleMetric handles QueryTypeMetric.
// Builds SQL from MetricCatalog definitions and returns metric rows.
func (p *IntelligencePipeline) handleMetric(
	ctx context.Context,
	intent domain.QueryIntent,
	orgID uuid.UUID,
	start time.Time,
) (*IntelligenceResult, error) {
	// Find relevant metric definitions.
	var defs []domain.MetricDefinition
	for _, name := range intent.MetricNames {
		if def, ok := p.catalog.Lookup(name); ok {
			defs = append(defs, *def)
		}
	}
	// If no metric names in intent, search by question keywords.
	if len(defs) == 0 {
		defs = p.catalog.Search(intent.RawQuestion)
	}

	// Build SQL queries from metric definitions.
	var queries []string
	var allRows []map[string]any

	for _, def := range defs {
		if def.QueryHint == "" {
			continue
		}
		queries = append(queries, def.QueryHint)
		// Execute metric SQL if pool is available.
		if p.pool != nil {
			rows, err := p.executeMetricSQL(ctx, def.QueryHint, orgID)
			if err != nil {
				// Non-fatal: log and continue with other metrics.
				continue
			}
			allRows = append(allRows, rows...)
		}
	}

	return &IntelligenceResult{
		MetricQueries: queries,
		MetricRows:    allRows,
		QueryType:     domain.QueryTypeMetric,
		Confidence:    0.9,
		DurationMs:    time.Since(start).Milliseconds(),
	}, nil
}

// handleHybrid handles QueryTypeHybrid — graph traversal + metric aggregation.
func (p *IntelligencePipeline) handleHybrid(
	ctx context.Context,
	intent domain.QueryIntent,
	orgID uuid.UUID,
	start time.Time,
) (*IntelligenceResult, error) {
	// Run graph part.
	graphResult, err := p.handleGraph(ctx, intent, orgID, start)
	if err != nil {
		return nil, fmt.Errorf("hybrid graph part: %w", err)
	}

	// Run metric part.
	metricResult, err := p.handleMetric(ctx, intent, orgID, start)
	if err != nil {
		return nil, fmt.Errorf("hybrid metric part: %w", err)
	}

	// Merge results.
	return &IntelligenceResult{
		Answer:        graphResult.Answer,
		Evidence:      graphResult.Evidence,
		CypherQuery:   graphResult.CypherQuery,
		MetricQueries: metricResult.MetricQueries,
		Nodes:         graphResult.Nodes,
		MetricRows:    metricResult.MetricRows,
		Confidence:    (graphResult.Confidence + metricResult.Confidence) / 2,
		QueryType:     domain.QueryTypeHybrid,
		DurationMs:    time.Since(start).Milliseconds(),
	}, nil
}

// executeMetricSQL executes a parameterized metric SQL query against the pool.
// The QueryHint SQL expects $1 = org_id.
func (p *IntelligencePipeline) executeMetricSQL(
	ctx context.Context,
	sql string,
	orgID uuid.UUID,
) ([]map[string]any, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := p.pool.Query(dbCtx, sql, orgID)
	if err != nil {
		return nil, fmt.Errorf("executing metric SQL: %w", err)
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("reading metric row: %w", err)
		}
		row := make(map[string]any, len(vals))
		descs := rows.FieldDescriptions()
		for i, v := range vals {
			key := fmt.Sprintf("col%d", i)
			if i < len(descs) {
				key = string(descs[i].Name)
			}
			row[key] = v
		}
		results = append(results, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating metric rows: %w", err)
	}
	return results, nil
}
