package ontology_test

import (
	"testing"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// IntentClassifier tests
// ---------------------------------------------------------------------------

func TestIntentClassifier_GraphQuestions(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name      string
		question  string
		wantType  domain.QueryType
		wantRAG   bool
		wantEntity string // optional entity to check
	}{
		{
			name:       "consumers depend on service",
			question:   "which consumers depend on user-service",
			wantType:   domain.QueryTypeGraph,
			wantRAG:    false,
			wantEntity: "user-service",
		},
		{
			name:     "how many routes",
			question: "how many routes are there",
			wantType: domain.QueryTypeGraph,
			wantRAG:  false,
		},
		{
			name:       "dependency graph for api",
			question:   "show me the dependency graph for payment-api",
			wantType:   domain.QueryTypeGraph,
			wantRAG:    false,
			wantEntity: "payment-api",
		},
		{
			name:     "who owns",
			question: "who owns the checkout service",
			wantType: domain.QueryTypeGraph,
			wantRAG:  false,
		},
		{
			name:     "downstream services",
			question: "what is downstream of payment-api",
			wantType: domain.QueryTypeGraph,
			wantRAG:  false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			assert.Equal(t, tt.wantType, intent.Type, "question: %s", tt.question)
			assert.Equal(t, tt.wantRAG, intent.NeedsRAG, "NeedsRAG for: %s", tt.question)
			assert.Equal(t, tt.question, intent.RawQuestion)
			if tt.wantEntity != "" {
				assert.Contains(t, intent.Entities, tt.wantEntity, "entity for: %s", tt.question)
			}
		})
	}
}

func TestIntentClassifier_GraphRAGQuestions(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name     string
		question string
	}{
		{name: "why is service slow", question: "why is the payment service slow"},
		{name: "what should we do", question: "what should we do about the latency spike"},
		{name: "summarize health", question: "summarize the health of our platform"},
		{name: "explain", question: "explain the architecture of our API ecosystem"},
		{name: "recommend", question: "recommend actions for the checkout service"},
		{name: "analyze", question: "analyze the traffic patterns"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			assert.Equal(t, domain.QueryTypeGraph, intent.Type, "should still be graph type: %s", tt.question)
			assert.True(t, intent.NeedsRAG, "NeedsRAG should be true for: %s", tt.question)
		})
	}
}

func TestIntentClassifier_MetricQuestions(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name     string
		question string
	}{
		{name: "AI spend this month", question: "what is our AI spend this month"},
		{name: "cost per request", question: "what does the payment API cost per request"},
		{name: "error rate", question: "what is the error rate for checkout"},
		{name: "throughput", question: "what is the throughput of the user service"},
		{name: "p99 latency", question: "what is the p99 latency of payment-api"},
		{name: "requests per second", question: "how many requests per second does the gateway handle"},
		{name: "budget utilization", question: "how much budget has the acme-corp consumer used"},
		{name: "token cost", question: "what is the token cost for GPT-4"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			assert.Equal(t, domain.QueryTypeMetric, intent.Type, "should be metric: %s", tt.question)
		})
	}
}

func TestIntentClassifier_HybridQuestions(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name     string
		question string
	}{
		{name: "latency of dependency chain", question: "what is the p99 latency of the checkout dependency chain"},
		{name: "slowest hop", question: "which is the slowest hop in the payment chain"},
		{name: "most expensive service in chain", question: "most expensive service in the dependency chain"},
		{name: "impact on cost", question: "what is the impact on cost of the payment graph"},
		{name: "latency of path", question: "what is the latency of the payment path"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			assert.Equal(t, domain.QueryTypeHybrid, intent.Type, "should be hybrid: %s", tt.question)
		})
	}
}

func TestIntentClassifier_EntityExtraction(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name           string
		question       string
		wantEntities   []string
	}{
		{
			name:         "quoted entity",
			question:     `show me the dependency graph for "payment-api"`,
			wantEntities: []string{"payment-api"},
		},
		{
			name:         "entity after for keyword",
			question:     "show me the dependency graph for payment-api",
			wantEntities: []string{"payment-api"},
		},
		{
			name:         "empty question",
			question:     "how many routes are there",
			wantEntities: nil, // may be empty, just test no panic
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			for _, want := range tt.wantEntities {
				assert.Contains(t, intent.Entities, want, "question: %s", tt.question)
			}
		})
	}
}

func TestIntentClassifier_TimeRangeExtraction(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	tests := []struct {
		name        string
		question    string
		wantLabel   string
		wantNilTime bool
	}{
		{
			name:      "this month",
			question:  "what is our AI spend this month",
			wantLabel: "this month",
		},
		{
			name:      "today",
			question:  "how many errors today",
			wantLabel: "today",
		},
		{
			name:      "last 24 hours",
			question:  "show me traffic for the last 24 hours",
			wantLabel: "last 24 hours",
		},
		{
			name:        "no time range",
			question:    "which consumers depend on user-service",
			wantNilTime: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			intent := c.Classify(tt.question)
			if tt.wantNilTime {
				assert.Nil(t, intent.TimeRange, "expected no time range for: %s", tt.question)
			} else {
				require.NotNil(t, intent.TimeRange, "expected time range for: %s", tt.question)
				assert.Equal(t, tt.wantLabel, intent.TimeRange.Label, "label for: %s", tt.question)
				assert.False(t, intent.TimeRange.Start.IsZero(), "start should not be zero for: %s", tt.question)
				assert.False(t, intent.TimeRange.End.IsZero(), "end should not be zero for: %s", tt.question)
			}
		})
	}
}

func TestIntentClassifier_Confidence(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()

	// Direct pattern match should have higher confidence than default
	strong := c.Classify("what is the p99 latency")
	assert.GreaterOrEqual(t, strong.Confidence, 0.7, "pattern match should be confident")

	// Default fallback should still have some confidence
	generic := c.Classify("tell me about the system")
	assert.Greater(t, generic.Confidence, 0.0, "should have some confidence")
}

func TestIntentClassifier_RawQuestion(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()
	q := "which consumers depend on user-service"
	intent := c.Classify(q)
	assert.Equal(t, q, intent.RawQuestion)
}

func TestIntentClassifier_LongInputTruncation(t *testing.T) {
	t.Parallel()
	c := ontology.NewIntentClassifier()
	// Very long input should not panic
	long := make([]byte, 1024)
	for i := range long {
		long[i] = 'a'
	}
	intent := c.Classify(string(long))
	assert.NotEmpty(t, intent.Type)
}

// ---------------------------------------------------------------------------
// MetricCatalog tests
// ---------------------------------------------------------------------------

func TestMetricCatalog_LookupExact(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	def, ok := cat.Lookup("ai_token_cost")
	require.True(t, ok, "ai_token_cost should be found")
	require.NotNil(t, def)
	assert.Equal(t, "usd", def.Unit)
	assert.Equal(t, "ai_token_cost", def.Name)
}

func TestMetricCatalog_LookupCaseInsensitive(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	def, ok := cat.Lookup("AI_TOKEN_COST")
	require.True(t, ok)
	require.NotNil(t, def)
	assert.Equal(t, "ai_token_cost", def.Name)
}

func TestMetricCatalog_LookupMissing(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	_, ok := cat.Lookup("nonexistent_metric")
	assert.False(t, ok)
}

func TestMetricCatalog_SearchLatency(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	results := cat.Search("latency")
	require.NotEmpty(t, results, "search for 'latency' should return results")

	// Should include p50, p95, p99 latency metrics
	names := make([]string, len(results))
	for i, d := range results {
		names[i] = d.Name
	}
	assert.Contains(t, names, "api_request_latency_p50")
	assert.Contains(t, names, "api_request_latency_p95")
	assert.Contains(t, names, "api_request_latency_p99")
}

func TestMetricCatalog_SearchReturnsAtMostFive(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	// "api" matches many metrics
	results := cat.Search("api")
	assert.LessOrEqual(t, len(results), 5, "search should return at most 5 results")
}

func TestMetricCatalog_AllReturnsExactly12(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	all := cat.All()
	assert.Len(t, all, 12, "catalog should have exactly 12 metrics")
}

func TestMetricCatalog_AllStableOrder(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	first := cat.All()
	second := cat.All()
	require.Equal(t, len(first), len(second))
	for i := range first {
		assert.Equal(t, first[i].Name, second[i].Name, "order should be stable at index %d", i)
	}
}

func TestMetricCatalog_AllMetricNames(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	all := cat.All()
	wantNames := []string{
		"api_request_latency_p50",
		"api_request_latency_p95",
		"api_request_latency_p99",
		"api_request_count",
		"api_error_rate",
		"api_throughput_rps",
		"ai_token_cost",
		"ai_token_count",
		"consumer_budget_utilization",
		"consumer_error_rate",
		"route_cost_per_request",
		"team_ai_spend",
	}

	gotNames := make([]string, len(all))
	for i, d := range all {
		gotNames[i] = d.Name
	}
	for _, want := range wantNames {
		assert.Contains(t, gotNames, want, "missing metric: %s", want)
	}
}

func TestMetricCatalog_DefinitionFields(t *testing.T) {
	t.Parallel()
	cat := ontology.NewMetricCatalog()

	all := cat.All()
	for _, def := range all {
		t.Run(def.Name, func(t *testing.T) {
			assert.NotEmpty(t, def.Name, "Name should not be empty")
			assert.NotEmpty(t, def.Description, "Description should not be empty")
			assert.NotEmpty(t, def.Unit, "Unit should not be empty")
			assert.NotEmpty(t, def.Dimensions, "Dimensions should not be empty")
			assert.NotEmpty(t, def.Aggregations, "Aggregations should not be empty")
		})
	}
}
