package ontology

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/flexgateway/flexgateway/internal/ai"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

const (
	// defaultRAGContextNodes is the number of semantically similar nodes to retrieve.
	defaultRAGContextNodes = 5
	// ragLLMTimeout is the maximum time to wait for the LLM to generate a response.
	ragLLMTimeout = 30 * time.Second
)

// GraphRAGSynthesizer synthesizes answers for ambiguous/analytical queries using
// LLM grounded in retrieved ontology context (retrieved via pgvector semantic search).
//
// This is the 20% path — used when deterministic Cypher doesn't apply
// or when the question requires reasoning (NeedsRAG=true).
type GraphRAGSynthesizer struct {
	embeddings *EmbeddingStore
	executor   CypherExecutor
	llm        LLMClient
	catalog    *MetricCatalog
}

// NewGraphRAGSynthesizer creates a new GraphRAGSynthesizer.
func NewGraphRAGSynthesizer(
	embeddings *EmbeddingStore,
	executor CypherExecutor,
	llm LLMClient,
	catalog *MetricCatalog,
) *GraphRAGSynthesizer {
	return &GraphRAGSynthesizer{
		embeddings: embeddings,
		executor:   executor,
		llm:        llm,
		catalog:    catalog,
	}
}

// Synthesize runs the retrieve → ground → generate cycle for a natural language question.
// It retrieves semantically similar ontology nodes, grounds the LLM prompt with real data,
// and returns a structured IntelligenceResult.
func (s *GraphRAGSynthesizer) Synthesize(
	ctx context.Context,
	question string,
	intent domain.QueryIntent,
	orgID uuid.UUID,
) (*IntelligenceResult, error) {
	start := time.Now()

	// Step 1: Retrieve — semantic search for relevant ontology nodes.
	// Graceful degradation: if semantic search fails (e.g., embeddings not yet populated),
	// we continue with an empty context. The LLM will answer based on schema alone.
	retrieved, _ := s.embeddings.SemanticSearch(ctx, question, orgID, defaultRAGContextNodes)

	// Step 2: Build grounded prompt with retrieved context.
	prompt := s.buildRAGPrompt(question, retrieved, intent)

	// Step 3: Call LLM with per-call timeout to prevent hanging.
	llmCtx, cancel := context.WithTimeout(ctx, ragLLMTimeout)
	defer cancel()

	resp, err := s.llm.ChatCompletion(llmCtx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM synthesis: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("LLM synthesis: no choices in response")
	}
	answer, ok := resp.Choices[0].Message.Content.(string)
	if !ok {
		return nil, fmt.Errorf("LLM synthesis: unexpected content type in response")
	}

	// Step 4: Build evidence items from retrieved nodes.
	evidence := make([]domain.EvidenceItem, 0, len(retrieved))
	for i := range retrieved {
		r := retrieved[i]
		eid := r.EntityID
		evidence = append(evidence, domain.EvidenceItem{
			Type:   "graph_node",
			NodeID: &eid,
			Label:  string(r.EntityType),
			Value:  r.TextContent,
			Source: "age_graph",
		})
	}

	return &IntelligenceResult{
		Answer:     answer,
		Evidence:   evidence,
		QueryType:  domain.QueryTypeGraph,
		Confidence: 0.8,
		DurationMs: time.Since(start).Milliseconds(),
	}, nil
}

// buildRAGPrompt constructs the LLM prompt grounded in retrieved ontology context.
// This is the KEY difference from nlquery.go: the prompt contains actual retrieved
// node data (real context), not just schema descriptions.
func (s *GraphRAGSynthesizer) buildRAGPrompt(
	question string,
	retrieved []EmbeddingSearchResult,
	intent domain.QueryIntent,
) *ai.ChatRequest {
	var contextSB strings.Builder

	// Inject retrieved graph context if available.
	if len(retrieved) > 0 {
		contextSB.WriteString("Retrieved ontology context (real data from your graph):\n")
		for _, r := range retrieved {
			contextSB.WriteString(fmt.Sprintf("- %s: %s\n", r.EntityType, r.TextContent))
		}
		contextSB.WriteString("\n")
	}

	// For hybrid or metric questions, add relevant metric definitions.
	if intent.Type == domain.QueryTypeHybrid || len(intent.MetricNames) > 0 {
		metrics := s.catalog.Search(question)
		if len(metrics) > 0 {
			contextSB.WriteString("Available metrics for this query:\n")
			for _, m := range metrics {
				contextSB.WriteString(fmt.Sprintf("- %s (%s): %s\n", m.Name, m.Unit, m.Description))
			}
			contextSB.WriteString("\n")
		}
	}

	systemPrompt := fmt.Sprintf(
		`You are an API intelligence assistant for the Apiloom API operating platform.

%sGraph Schema:
- Node types: API, Service, Route, Consumer, Team, Org, Model, Agent, Policy, Plugin, Gateway, Environment, Version
- Edge types: owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to

Rules:
1. Answer based ONLY on the provided graph context above.
2. If the context is empty or insufficient, say so clearly.
3. Be specific — reference actual entity names and relationships from the context.
4. Keep your answer concise and actionable.`,
		contextSB.String(),
	)

	return &ai.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []ai.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: question},
		},
		Temperature: ptrFloat64(0.3),
	}
}
