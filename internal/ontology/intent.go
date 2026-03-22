package ontology

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// maxQuestionLen is the maximum input length processed by the classifier.
// Inputs longer than this are truncated to prevent runaway regex backtracking.
const maxQuestionLen = 512

// ---------------------------------------------------------------------------
// Compiled patterns — package-level for efficiency
// ---------------------------------------------------------------------------

type classifierPatterns struct {
	// METRIC patterns — most specific, check first
	metricCost      *regexp.Regexp
	metricLatency   *regexp.Regexp
	metricErrorRate *regexp.Regexp
	metricThroughput *regexp.Regexp
	metricRequests  *regexp.Regexp
	metricBudget    *regexp.Regexp
	metricSpend     *regexp.Regexp

	// HYBRID patterns — graph + metric, check second
	hybridLatencyChain *regexp.Regexp
	hybridCostChain    *regexp.Regexp
	hybridSlowest      *regexp.Regexp
	hybridImpactMetric *regexp.Regexp
	hybridLatencyPath  *regexp.Regexp

	// RAG override patterns — still return graph type but set NeedsRAG=true
	ragWhy      *regexp.Regexp
	ragExplain  *regexp.Regexp
	ragAnalyze  *regexp.Regexp
	ragSummarize *regexp.Regexp
	ragRecommend *regexp.Regexp

	// Entity extraction patterns
	quotedEntity  *regexp.Regexp
	entityKeyword *regexp.Regexp

	// Time range patterns
	timeLastN   *regexp.Regexp
	timeToday   *regexp.Regexp
	timeMonth   *regexp.Regexp
	timeYesterday *regexp.Regexp
	timeLastWeek  *regexp.Regexp
}

var patterns = func() classifierPatterns {
	return classifierPatterns{
		// METRIC
		metricCost:       regexp.MustCompile(`(?i)\b(how much does|what does .+ cost|cost of|spend|token cost)\b`),
		metricLatency:    regexp.MustCompile(`(?i)\b(latency|p99|p95|p50|percentile)\b`),
		metricErrorRate:  regexp.MustCompile(`(?i)\b(error rate|success rate|availability)\b`),
		metricThroughput: regexp.MustCompile(`(?i)\b(requests per|throughput|rps|tps)\b`),
		metricRequests:   regexp.MustCompile(`(?i)\b(how many requests|traffic volume|request count)\b`),
		metricBudget:     regexp.MustCompile(`(?i)\b(budget utilization|how much budget|budget used|budget remaining)\b`),
		metricSpend:      regexp.MustCompile(`(?i)\b(ai spend|token spend|cost this|spend this)\b`),

		// HYBRID — require both graph structure and metric keywords
		hybridLatencyChain: regexp.MustCompile(`(?i)\b(latency of the|latency of .*(chain|path|graph|dependency))\b`),
		hybridCostChain:    regexp.MustCompile(`(?i)\b(cost of running|cost per request.*chain|what does .* cost.*chain)\b`),
		hybridSlowest:      regexp.MustCompile(`(?i)\b(slowest hop|most expensive service in the chain|most expensive.*(chain|path|graph))\b`),
		hybridImpactMetric: regexp.MustCompile(`(?i)\bimpact on (cost|latency|budget)\b`),
		hybridLatencyPath:  regexp.MustCompile(`(?i)\b(latency of the .*(path|dependency chain|chain|graph))\b`),

		// RAG override
		ragWhy:       regexp.MustCompile(`(?i)\bwhy\b`),
		ragExplain:   regexp.MustCompile(`(?i)\bexplain\b`),
		ragAnalyze:   regexp.MustCompile(`(?i)\banalyze\b`),
		ragSummarize: regexp.MustCompile(`(?i)\b(summarize|summary)\b`),
		ragRecommend: regexp.MustCompile(`(?i)\b(recommend|what should|suggest)\b`),

		// Entity extraction
		quotedEntity:  regexp.MustCompile(`"([^"]+)"`),
		entityKeyword: regexp.MustCompile(`(?i)\b(?:of|for|on|route|service|consumer|api|team)\s+([a-zA-Z0-9][a-zA-Z0-9._-]*)`),

		// Time range
		timeLastN:     regexp.MustCompile(`(?i)\blast\s+(\d+)\s+(hour|hours|day|days|week|weeks|month|months)\b`),
		timeToday:     regexp.MustCompile(`(?i)\btoday\b`),
		timeMonth:     regexp.MustCompile(`(?i)\bthis\s+month\b`),
		timeYesterday: regexp.MustCompile(`(?i)\byesterday\b`),
		timeLastWeek:  regexp.MustCompile(`(?i)\blast\s+week\b`),
	}
}()

// ---------------------------------------------------------------------------
// IntentClassifier
// ---------------------------------------------------------------------------

// IntentClassifier classifies NL questions into three-way intent.
// Classification is deterministic — regexp-based, no LLM.
type IntentClassifier struct{}

// NewIntentClassifier creates a new IntentClassifier.
func NewIntentClassifier() *IntentClassifier {
	return &IntentClassifier{}
}

// Classify returns a QueryIntent for the given question.
// Classification priority:
//  1. RAG override check — if question is analytical/advisory, it routes to Graph+RAG
//  2. HYBRID — requires both graph traversal AND metric aggregation
//  3. METRIC — pure metric/performance measurement questions
//  4. GRAPH — default (structural/topological questions)
func (c *IntentClassifier) Classify(question string) domain.QueryIntent {
	// Truncate oversized inputs to prevent runaway backtracking.
	if len(question) > maxQuestionLen {
		question = question[:maxQuestionLen]
	}

	q := strings.ToLower(question)
	intent := domain.QueryIntent{
		RawQuestion: question,
	}

	// Extract entities and time range regardless of type.
	intent.Entities = extractEntities(question)
	intent.TimeRange = extractTimeRange(q)

	// 1. RAG override check — analytical/advisory questions route to Graph+RAG
	// These take priority because "why is latency spiking" is NOT a metric query
	// even though it mentions latency — it needs reasoning, not a raw data pull.
	ragMatches := countRAGMatches(q)
	if ragMatches > 0 {
		intent.Type = domain.QueryTypeGraph
		intent.NeedsRAG = true
		if ragMatches >= 2 {
			intent.Confidence = 0.9
		} else {
			intent.Confidence = 0.7
		}
		return intent
	}

	// 2. Check HYBRID (requires both graph structure and metric keywords)
	if isHybrid(q) {
		intent.Type = domain.QueryTypeHybrid
		intent.Confidence = 0.9
		return intent
	}

	// 3. Check METRIC (pure performance/cost measurement)
	metricMatches := countMetricMatches(q)
	if metricMatches > 0 {
		intent.Type = domain.QueryTypeMetric
		if metricMatches >= 2 {
			intent.Confidence = 0.9
		} else {
			intent.Confidence = 0.7
		}
		return intent
	}

	// 4. Default: GRAPH (structural questions about topology and relationships)
	intent.Type = domain.QueryTypeGraph
	if hasGraphKeyword(q) {
		intent.Confidence = 0.9
	} else {
		intent.Confidence = 0.5 // default fallback
	}

	return intent
}

// isHybrid returns true if the question requires both graph traversal AND metric aggregation.
func isHybrid(q string) bool {
	return patterns.hybridLatencyChain.MatchString(q) ||
		patterns.hybridCostChain.MatchString(q) ||
		patterns.hybridSlowest.MatchString(q) ||
		patterns.hybridImpactMetric.MatchString(q) ||
		patterns.hybridLatencyPath.MatchString(q)
}

// countMetricMatches returns how many metric patterns match the question.
func countMetricMatches(q string) int {
	n := 0
	if patterns.metricCost.MatchString(q) {
		n++
	}
	if patterns.metricLatency.MatchString(q) {
		n++
	}
	if patterns.metricErrorRate.MatchString(q) {
		n++
	}
	if patterns.metricThroughput.MatchString(q) {
		n++
	}
	if patterns.metricRequests.MatchString(q) {
		n++
	}
	if patterns.metricBudget.MatchString(q) {
		n++
	}
	if patterns.metricSpend.MatchString(q) {
		n++
	}
	return n
}

// countRAGMatches returns how many RAG override patterns match.
func countRAGMatches(q string) int {
	n := 0
	if patterns.ragWhy.MatchString(q) {
		n++
	}
	if patterns.ragExplain.MatchString(q) {
		n++
	}
	if patterns.ragAnalyze.MatchString(q) {
		n++
	}
	if patterns.ragSummarize.MatchString(q) {
		n++
	}
	if patterns.ragRecommend.MatchString(q) {
		n++
	}
	return n
}

// hasGraphKeyword returns true if the question contains a structural graph keyword.
func hasGraphKeyword(q string) bool {
	graphKeywords := []string{
		"which consumer", "what service", "who owns", "who depend",
		"dependency", "depends on", "downstream", "upstream",
		"what route", "show me the graph", "connected to",
		"impact of deprecating", "blast radius",
		"who subscribe", "what block", "which service",
		"how many", "list all", "show all",
	}
	for _, kw := range graphKeywords {
		if strings.Contains(q, kw) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Entity extraction
// ---------------------------------------------------------------------------

// extractEntities extracts entity names from a question.
// Handles: quoted strings, words following keywords like "of", "for", "on", etc.
func extractEntities(question string) []string {
	seen := make(map[string]bool)
	var entities []string

	add := func(s string) {
		s = normalizeEntity(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		entities = append(entities, s)
	}

	// 1. Extract quoted entities first.
	for _, m := range patterns.quotedEntity.FindAllStringSubmatch(question, -1) {
		add(m[1])
	}

	// 2. Extract entities after keywords.
	for _, m := range patterns.entityKeyword.FindAllStringSubmatch(question, -1) {
		candidate := m[1]
		// Skip single common words that aren't likely entity names.
		if isStopWord(strings.ToLower(candidate)) {
			continue
		}
		add(candidate)
	}

	return entities
}

// normalizeEntity lowercases and trims punctuation from an entity name.
func normalizeEntity(s string) string {
	s = strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '.'
	})
	return strings.ToLower(s)
}

// isStopWord returns true for common words that are unlikely to be entity names.
func isStopWord(s string) bool {
	stops := map[string]bool{
		"the": true, "a": true, "an": true, "this": true, "that": true,
		"our": true, "my": true, "your": true, "their": true, "its": true,
		"it": true, "is": true, "are": true, "was": true, "were": true,
		"be": true, "been": true, "being": true, "have": true, "has": true,
		"had": true, "do": true, "does": true, "did": true, "will": true,
		"would": true, "could": true, "should": true, "may": true, "might": true,
		"can": true, "all": true, "any": true, "each": true, "every": true,
		"which": true, "what": true, "who": true, "how": true, "where": true,
		"when": true, "why": true, "with": true, "from": true, "into": true,
		"through": true, "during": true, "before": true, "after": true,
		"above": true, "below": true, "between": true, "out": true, "off": true,
		"over": true, "under": true, "again": true, "further": true,
		"then": true, "once": true, "and": true, "but": true, "or": true,
		"nor": true, "so": true, "yet": true, "both": true, "either": true,
		"neither": true, "not": true, "only": true, "own": true, "same": true,
		"than": true, "too": true, "very": true, "just": true, "now": true,
		"route": true, "service": true, "consumer": true, "api": true, "team": true,
		"month": true, "week": true, "day": true, "hour": true, "year": true,
	}
	return stops[s]
}

// ---------------------------------------------------------------------------
// Time range extraction
// ---------------------------------------------------------------------------

// extractTimeRange extracts a TimeRange from a lowercased question, or nil.
func extractTimeRange(q string) *domain.TimeRange {
	now := time.Now()

	// "last N hours/days/weeks/months"
	if m := patterns.timeLastN.FindStringSubmatch(q); m != nil {
		var n int
		_, _ = fmt.Sscanf(m[1], "%d", &n)
		unit := strings.ToLower(m[2])
		label := "last " + m[1] + " " + m[2]
		switch {
		case strings.HasPrefix(unit, "hour"):
			return &domain.TimeRange{Start: now.Add(-time.Duration(n) * time.Hour), End: now, Label: label}
		case strings.HasPrefix(unit, "day"):
			return &domain.TimeRange{Start: now.AddDate(0, 0, -n), End: now, Label: label}
		case strings.HasPrefix(unit, "week"):
			return &domain.TimeRange{Start: now.AddDate(0, 0, -n*7), End: now, Label: label}
		case strings.HasPrefix(unit, "month"):
			return &domain.TimeRange{Start: now.AddDate(0, -n, 0), End: now, Label: label}
		}
	}

	// "today"
	if patterns.timeToday.MatchString(q) {
		y, mo, d := now.Date()
		midnight := time.Date(y, mo, d, 0, 0, 0, 0, now.Location())
		return &domain.TimeRange{Start: midnight, End: now, Label: "today"}
	}

	// "this month"
	if patterns.timeMonth.MatchString(q) {
		y, mo, _ := now.Date()
		first := time.Date(y, mo, 1, 0, 0, 0, 0, now.Location())
		return &domain.TimeRange{Start: first, End: now, Label: "this month"}
	}

	// "yesterday"
	if patterns.timeYesterday.MatchString(q) {
		y, mo, d := now.Date()
		startYesterday := time.Date(y, mo, d-1, 0, 0, 0, 0, now.Location())
		endYesterday := time.Date(y, mo, d, 0, 0, 0, 0, now.Location())
		return &domain.TimeRange{Start: startYesterday, End: endYesterday, Label: "yesterday"}
	}

	// "last week"
	if patterns.timeLastWeek.MatchString(q) {
		return &domain.TimeRange{Start: now.AddDate(0, 0, -7), End: now, Label: "last week"}
	}

	return nil
}

// ---------------------------------------------------------------------------
// MetricCatalog
// ---------------------------------------------------------------------------

// MetricCatalog provides structured lookup of the semantic metric catalog.
// INT-11: typed metric definitions with name, unit, dimensions, aggregations.
type MetricCatalog struct {
	metrics []domain.MetricDefinition
	byName  map[string]*domain.MetricDefinition
}

// NewMetricCatalog creates a MetricCatalog populated with the 12 core metrics.
func NewMetricCatalog() *MetricCatalog {
	c := &MetricCatalog{
		byName: make(map[string]*domain.MetricDefinition),
	}
	c.registerAll()
	return c
}

func (c *MetricCatalog) register(def domain.MetricDefinition) {
	c.metrics = append(c.metrics, def)
	c.byName[strings.ToLower(def.Name)] = &c.metrics[len(c.metrics)-1]
}

func (c *MetricCatalog) registerAll() {
	c.register(domain.MetricDefinition{
		Name:         "api_request_latency_p50",
		Description:  "p50 (median) request latency per route and consumer",
		Unit:         "milliseconds",
		Dimensions:   []string{"route", "consumer", "method"},
		Aggregations: []string{"avg", "min", "max", "p50"},
		QueryHint:    "SELECT route_id, consumer_id, PERCENTILE_CONT(0.50) WITHIN GROUP (ORDER BY latency_ms) FROM request_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "api_request_latency_p95",
		Description:  "p95 request latency per route and consumer",
		Unit:         "milliseconds",
		Dimensions:   []string{"route", "consumer", "method"},
		Aggregations: []string{"avg", "min", "max", "p95"},
		QueryHint:    "SELECT route_id, consumer_id, PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY latency_ms) FROM request_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "api_request_latency_p99",
		Description:  "p99 request latency per route and consumer",
		Unit:         "milliseconds",
		Dimensions:   []string{"route", "consumer", "method"},
		Aggregations: []string{"avg", "min", "max", "p99"},
		QueryHint:    "SELECT route_id, consumer_id, PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY latency_ms) FROM request_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "api_request_count",
		Description:  "Total number of API requests",
		Unit:         "count",
		Dimensions:   []string{"route", "consumer", "method", "status_code"},
		Aggregations: []string{"sum", "avg", "trend"},
		QueryHint:    "SELECT route_id, consumer_id, COUNT(*) as count FROM request_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "api_error_rate",
		Description:  "Percentage of requests that resulted in errors (4xx/5xx)",
		Unit:         "percentage",
		Dimensions:   []string{"route", "consumer", "error_type"},
		Aggregations: []string{"avg", "max", "trend"},
		QueryHint:    "SELECT route_id, consumer_id, COUNT(*) FILTER (WHERE status_code >= 400)::float / NULLIF(COUNT(*), 0) * 100 FROM request_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "api_throughput_rps",
		Description:  "Requests per second handled by route and consumer",
		Unit:         "requests_per_second",
		Dimensions:   []string{"route", "consumer"},
		Aggregations: []string{"avg", "max", "p95"},
		QueryHint:    "SELECT route_id, COUNT(*) / NULLIF(EXTRACT(EPOCH FROM (MAX(created_at) - MIN(created_at))), 0) FROM request_metrics WHERE org_id=$1 AND created_at > NOW() - INTERVAL '5 minutes' GROUP BY route_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "ai_token_cost",
		Description:  "AI token cost in USD attributed to consumers, models, and services",
		Unit:         "usd",
		Dimensions:   []string{"model", "provider", "consumer", "team", "route"},
		Aggregations: []string{"sum", "avg", "trend"},
		QueryHint:    "SELECT model_id, consumer_id, SUM(cost_usd) FROM ai_usage_metrics WHERE org_id=$1 GROUP BY model_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "ai_token_count",
		Description:  "Number of AI tokens consumed by model, provider, and consumer",
		Unit:         "tokens",
		Dimensions:   []string{"model", "provider", "consumer", "team"},
		Aggregations: []string{"sum", "avg", "trend"},
		QueryHint:    "SELECT model_id, consumer_id, SUM(tokens_used) FROM ai_usage_metrics WHERE org_id=$1 GROUP BY model_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "consumer_budget_utilization",
		Description:  "Percentage of token/cost budget consumed per consumer",
		Unit:         "percentage",
		Dimensions:   []string{"consumer", "team"},
		Aggregations: []string{"avg", "max"},
		QueryHint:    "SELECT consumer_id, SUM(cost_usd) / NULLIF(MAX(budget_usd), 0) * 100 FROM consumer_budgets WHERE org_id=$1 GROUP BY consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "consumer_error_rate",
		Description:  "Error percentage per consumer across routes",
		Unit:         "percentage",
		Dimensions:   []string{"consumer", "route", "error_type"},
		Aggregations: []string{"avg", "max", "trend"},
		QueryHint:    "SELECT consumer_id, route_id, COUNT(*) FILTER (WHERE status_code >= 400)::float / NULLIF(COUNT(*), 0) * 100 FROM request_metrics WHERE org_id=$1 GROUP BY consumer_id, route_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "route_cost_per_request",
		Description:  "Average AI cost per request for a route and consumer",
		Unit:         "usd",
		Dimensions:   []string{"route", "consumer"},
		Aggregations: []string{"avg", "min", "max", "p95"},
		QueryHint:    "SELECT route_id, consumer_id, AVG(cost_usd) FROM request_cost_metrics WHERE org_id=$1 GROUP BY route_id, consumer_id",
	})
	c.register(domain.MetricDefinition{
		Name:         "team_ai_spend",
		Description:  "Team-level AI spend in USD across all models and providers",
		Unit:         "usd",
		Dimensions:   []string{"team", "model", "provider"},
		Aggregations: []string{"sum", "avg", "trend"},
		QueryHint:    "SELECT team_id, model_id, SUM(cost_usd) FROM ai_usage_metrics WHERE org_id=$1 GROUP BY team_id, model_id",
	})
}

// Lookup returns the MetricDefinition for the given name (case-insensitive).
// Returns nil, false if not found.
func (c *MetricCatalog) Lookup(name string) (*domain.MetricDefinition, bool) {
	def, ok := c.byName[strings.ToLower(name)]
	if !ok {
		return nil, false
	}
	return def, true
}

// Search returns up to 5 MetricDefinitions whose name, description, or dimensions
// contain the query string (case-insensitive).
func (c *MetricCatalog) Search(query string) []domain.MetricDefinition {
	q := strings.ToLower(query)
	var results []domain.MetricDefinition
	for _, def := range c.metrics {
		if len(results) >= 5 {
			break
		}
		if strings.Contains(strings.ToLower(def.Name), q) ||
			strings.Contains(strings.ToLower(def.Description), q) ||
			containsDimension(def.Dimensions, q) {
			results = append(results, def)
		}
	}
	return results
}

// All returns all 12 metric definitions in stable registration order.
func (c *MetricCatalog) All() []domain.MetricDefinition {
	result := make([]domain.MetricDefinition, len(c.metrics))
	copy(result, c.metrics)
	return result
}

// containsDimension returns true if any dimension contains the query string.
func containsDimension(dims []string, q string) bool {
	for _, d := range dims {
		if strings.Contains(strings.ToLower(d), q) {
			return true
		}
	}
	return false
}
