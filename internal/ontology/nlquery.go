package ontology

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/flexgateway/flexgateway/internal/ai"
	"github.com/google/uuid"
)

// LLMClient abstracts the chat completion call for NL query translation.
// Defined in consumer package per interfaces-in-consumer rule.
type LLMClient interface {
	ChatCompletion(ctx context.Context, req *ai.ChatRequest) (*ai.ChatResponse, error)
}

// QueryType classifies a natural language question for routing.
type QueryType string

const (
	// QueryTypeCypher routes to deterministic Cypher pattern matching (80%).
	QueryTypeCypher QueryType = "cypher"
	// QueryTypeRAG routes to LLM-grounded Graph RAG (20%).
	QueryTypeRAG QueryType = "rag"
)

// NLQueryResult holds the response from a natural language query.
type NLQueryResult struct {
	Answer      string           `json:"answer"`
	CypherQuery string           `json:"cypher"`
	Nodes       []map[string]any `json:"nodes"`
	Confidence  float64          `json:"confidence"`
	QueryType   QueryType        `json:"query_type"`
}

// NLQueryEngine translates natural language questions into Cypher queries
// using an LLM, executes them against the ontology graph, and formats results.
type NLQueryEngine struct {
	llm      LLMClient
	executor CypherExecutor
	pipeline *IntelligencePipeline // optional: delegates to pipeline when set
}

// NewNLQueryEngine creates a new NLQueryEngine (legacy LLM-first mode).
func NewNLQueryEngine(llm LLMClient, executor CypherExecutor) *NLQueryEngine {
	return &NLQueryEngine{
		llm:      llm,
		executor: executor,
	}
}

// NewNLQueryEngineWithPipeline creates an NLQueryEngine that delegates to
// IntelligencePipeline for three-way routing. When pipeline is non-nil,
// ExecuteNLQuery maps IntelligenceResult to NLQueryResult for backward compatibility.
func NewNLQueryEngineWithPipeline(llm LLMClient, executor CypherExecutor, pipeline *IntelligencePipeline) *NLQueryEngine {
	return &NLQueryEngine{
		llm:      llm,
		executor: executor,
		pipeline: pipeline,
	}
}

// ExecuteNLQuery translates a natural language question to Cypher,
// executes it, and returns structured results.
// If a pipeline was set via NewNLQueryEngineWithPipeline, it delegates to that.
func (e *NLQueryEngine) ExecuteNLQuery(ctx context.Context, question string, orgID uuid.UUID) (*NLQueryResult, error) {
	trimmed := strings.TrimSpace(question)
	if trimmed == "" {
		return nil, fmt.Errorf("empty question")
	}

	// Delegate to IntelligencePipeline if available.
	if e.pipeline != nil {
		result, err := e.pipeline.Execute(ctx, trimmed, orgID)
		if err != nil {
			return nil, fmt.Errorf("intelligence pipeline: %w", err)
		}
		return &NLQueryResult{
			Answer:      result.Answer,
			CypherQuery: result.CypherQuery,
			Nodes:       result.MetricRows,
			Confidence:  result.Confidence,
			QueryType:   QueryType(result.QueryType),
		}, nil
	}

	queryType := ClassifyQuery(trimmed)

	// Build LLM prompt with graph schema context.
	prompt := buildNLQueryPrompt(trimmed, orgID)

	resp, err := e.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from LLM")
	}

	content, ok := resp.Choices[0].Message.Content.(string)
	if !ok {
		return nil, fmt.Errorf("parsing LLM response: unexpected content type")
	}

	// Parse structured JSON from LLM.
	var llmResult llmCypherResponse
	if err := json.Unmarshal([]byte(content), &llmResult); err != nil {
		return nil, fmt.Errorf("parsing LLM response: %w", err)
	}

	// Sanitize: reject write operations.
	if err := validateReadOnly(llmResult.Cypher); err != nil {
		return nil, err
	}

	// Execute the Cypher query.
	rows, err := e.executor.ExecuteCypher(ctx, llmResult.Cypher)
	if err != nil {
		return nil, fmt.Errorf("executing cypher: %w", err)
	}

	return &NLQueryResult{
		Answer:      llmResult.Answer,
		CypherQuery: llmResult.Cypher,
		Nodes:       rows,
		Confidence:  llmResult.Confidence,
		QueryType:   queryType,
	}, nil
}

// llmCypherResponse is the expected JSON structure from the LLM.
type llmCypherResponse struct {
	Cypher     string  `json:"cypher"`
	Answer     string  `json:"answer"`
	Confidence float64 `json:"confidence"`
}

// writeOpPattern matches Cypher write keywords.
var writeOpPattern = regexp.MustCompile(`(?i)\b(CREATE|DELETE|SET|MERGE|REMOVE|DROP|DETACH)\b`)

// validateReadOnly ensures generated Cypher contains no write operations.
func validateReadOnly(cypher string) error {
	if writeOpPattern.MatchString(cypher) {
		return fmt.Errorf("write operation detected in generated Cypher: query rejected for safety")
	}
	return nil
}

// buildNLQueryPrompt constructs the LLM prompt with graph schema context
// and few-shot examples (Graph RAG pattern).
func buildNLQueryPrompt(question string, orgID uuid.UUID) *ai.ChatRequest {
	systemPrompt := fmt.Sprintf(`You are a Cypher query generator for an API ontology graph (Apache AGE).

Graph Schema:
- Node types: API, Service, Route, Consumer, Team, Org, Model, Agent, Policy, Plugin, Gateway, Environment, Version
- Edge types: owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to
- All edges have a confidence score (0-1)
- All nodes have: entity_id (UUID), name (string), org_id (UUID), properties (JSON)

%s

Organization scope: All queries must be scoped to org_id = '%s'.

Rules:
1. Generate READ-ONLY Cypher. Never use CREATE, DELETE, SET, MERGE, REMOVE, or DROP.
2. Always filter by org_id for security.
3. Use MATCH and RETURN patterns only.
4. For counts, use COUNT().
5. For path queries, use variable-length paths with depth limits.

Respond with JSON only:
{"cypher": "<cypher query>", "answer": "<human-readable answer template>", "confidence": <0.0-1.0>}

Examples:
Q: "which consumers depend on user-service"
A: {"cypher": "MATCH (c:Consumer)-[:subscribes_to|depends_on*]->(s:Service {name: 'user-service'}) WHERE c.org_id = '%s' RETURN c", "answer": "Consumers depending on user-service", "confidence": 0.9}

Q: "what services does acme-corp consume"
A: {"cypher": "MATCH (c:Consumer {name: 'acme-corp'})-[:subscribes_to]->(r:Route)-[:routes_to]->(s:Service) WHERE c.org_id = '%s' RETURN DISTINCT s", "answer": "Services consumed by acme-corp", "confidence": 0.85}

Q: "how many routes are there"
A: {"cypher": "MATCH (r:Route) WHERE r.org_id = '%s' RETURN COUNT(r) as count", "answer": "Total number of routes", "confidence": 0.95}

Q: "show me the cost of the payment chain"
A: {"cypher": "MATCH (s:Service {name: 'payment'})-[:depends_on*]->(d) WHERE s.org_id = '%s' RETURN s, d", "answer": "Payment service dependency chain", "confidence": 0.8}`,
		SemanticMetricCatalog(),
		orgID.String(),
		orgID.String(), orgID.String(), orgID.String(), orgID.String(),
	)

	return &ai.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []ai.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: question},
		},
		Temperature: ptrFloat64(0.1),
	}
}

// ptrFloat64 returns a pointer to the given float64 value.
func ptrFloat64(f float64) *float64 {
	return &f
}

// ---------------------------------------------------------------------------
// Semantic Metric Catalog — LLM-ready metric descriptions
// ---------------------------------------------------------------------------

// SemanticMetricCatalog returns a human-readable description of available
// metrics for LLM context injection.
//
// Deprecated: use MetricCatalog and NewMetricCatalog instead.
// Retained for backward compatibility with existing callers and tests.
func SemanticMetricCatalog() string {
	return `Semantic Metric Catalog (available data for queries):

Metrics by category:
- cost: Total cost in dollars attributed to consumers, models, and services.
  Query pattern: Look at Consumer/Model/Service nodes with cost properties.
  Example: "what is the cost of running payment-api" -> check cost attribution data.

- latency: Request latency (p50, p95, p99) per route hop in the service chain.
  Query pattern: Follow Route -> Service dependency paths.
  Example: "which hop adds the most latency" -> latency attribution per hop.

- throughput: Request volume per consumer, route, or service over time.
  Query pattern: Check Consumer -> Route -> Service paths with request counts.
  Example: "which consumer sends the most traffic" -> traffic volume analysis.

- budget: Token/cost budgets per consumer or model with utilization percentages.
  Query pattern: Consumer/Model nodes with budget and usage properties.
  Example: "which consumers are near their budget limit" -> budget utilization check.

- errors: Error rates per route or service, categorized by status code.
  Query pattern: Route/Service nodes with error rate properties.
  Example: "which services have high error rates" -> error rate analysis.`
}

// ---------------------------------------------------------------------------
// Query Classifier — routes structured vs ambiguous questions
// ---------------------------------------------------------------------------

// cypherPatterns match questions that map cleanly to graph traversals.
var cypherPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(which|what|list|show|find|get)\b.*(depend|consum|subscrib|route|connect|own)`),
	regexp.MustCompile(`(?i)\b(how many|count|number of)\b`),
	regexp.MustCompile(`(?i)\b(dependency|dependencies|graph|chain|path)\b`),
	regexp.MustCompile(`(?i)\b(cost|latency|budget|throughput)\b.*\b(of|for)\b`),
	regexp.MustCompile(`(?i)\b(who|what)\b.*(uses|consumes|owns|routes)`),
}

// ragPatterns match ambiguous, analytical, or advisory questions.
var ragPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(why|explain|summarize|analyze|recommend|should|suggest)\b`),
	regexp.MustCompile(`(?i)\b(health|status|overview|architecture)\b`),
	regexp.MustCompile(`(?i)\bwhat should\b`),
	regexp.MustCompile(`(?i)\b(spike|anomal|unusual|unexpected)\b`),
}

// ClassifyQuery routes a natural language question to either deterministic
// Cypher (80% of queries) or Graph RAG (20% — ambiguous/analytical).
//
// Deprecated: use IntentClassifier and NewIntentClassifier instead.
// Retained for backward compatibility with existing callers and tests.
func ClassifyQuery(question string) QueryType {
	// Check RAG patterns first (they're more specific about intent).
	for _, p := range ragPatterns {
		if p.MatchString(question) {
			return QueryTypeRAG
		}
	}

	// Check Cypher patterns.
	for _, p := range cypherPatterns {
		if p.MatchString(question) {
			return QueryTypeCypher
		}
	}

	// Default: structured questions go to Cypher.
	return QueryTypeCypher
}
