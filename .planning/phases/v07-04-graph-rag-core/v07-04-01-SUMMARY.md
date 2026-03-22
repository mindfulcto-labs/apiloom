---
phase: v07-04-graph-rag-core
plan: "01"
subsystem: ontology/intelligence
tags: [intent-classifier, metric-catalog, domain-types, regexp]
dependency_graph:
  requires: []
  provides: [QueryType, QueryIntent, MetricDefinition, EvidenceItem, IntentClassifier, MetricCatalog]
  affects: [v07-04-02, v07-04-03]
tech_stack:
  added: []
  patterns: [regexp-based classification, three-way routing, metric catalog]
key_files:
  created:
    - internal/domain/intelligence.go
    - internal/ontology/intent.go
    - internal/ontology/intent_test.go
decisions:
  - RAG override check runs before metric classification — analytical questions with metric keywords (e.g., "why is latency spiking") route to Graph+RAG, not metric SQL
  - Confidence scoring: 0.9 for 2+ pattern matches, 0.7 for 1 match, 0.5 for default fallback
  - maxQuestionLen=512 enforced to prevent regex backtracking on oversized inputs
metrics:
  duration: 15m
  completed: "2026-03-22"
  tasks_completed: 1
  files_created: 3
---

# Phase v07-04 Plan 01: Three-way Intent Classifier + Structured Metric Catalog Summary

**One-liner:** Regexp-based three-way intent classifier (graph|metric|hybrid) with typed 12-metric catalog, RAG override priority, entity and time range extraction.

## Types Created in domain/intelligence.go

| Type | Purpose |
|------|---------|
| `QueryType` | String enum: "graph" \| "metric" \| "hybrid" |
| `QueryIntent` | Classification result: Type, Entities, TimeRange, MetricNames, RawQuestion, Confidence, NeedsRAG |
| `TimeRange` | Extracted time window with Start, End time.Time and Label string |
| `MetricDefinition` | Typed metric descriptor: Name, Description, Unit, Dimensions, Aggregations, QueryHint |
| `EvidenceItem` | RAG grounding evidence: Type, NodeID, Label, Value, Source |

## Classifier Patterns

**Classification priority order:**
1. RAG override (why/explain/summarize/recommend/analyze) → QueryTypeGraph + NeedsRAG=true
2. HYBRID (latency of chain/path, slowest hop, impact on cost/latency) → QueryTypeHybrid
3. METRIC (cost/spend/latency/error rate/throughput/budget) → QueryTypeMetric
4. Default → QueryTypeGraph

**METRIC keywords:** `how much does`, `cost of`, `spend`, `token cost`, `latency`, `p99`, `p95`, `p50`, `percentile`, `error rate`, `success rate`, `availability`, `requests per`, `throughput`, `rps`, `tps`, `how many requests`, `traffic volume`, `budget utilization`, `ai spend`

**HYBRID keywords:** `latency of the [chain|path|graph|dependency]`, `cost of running`, `slowest hop`, `most expensive service in the chain`, `impact on [cost|latency|budget]`

**RAG override keywords:** `why`, `explain`, `analyze`, `summarize`, `summary`, `recommend`, `what should`, `suggest`

## MetricCatalog — 12 Metrics

| Name | Unit | Dimensions |
|------|------|-----------|
| api_request_latency_p50 | milliseconds | route, consumer, method |
| api_request_latency_p95 | milliseconds | route, consumer, method |
| api_request_latency_p99 | milliseconds | route, consumer, method |
| api_request_count | count | route, consumer, method, status_code |
| api_error_rate | percentage | route, consumer, error_type |
| api_throughput_rps | requests_per_second | route, consumer |
| ai_token_cost | usd | model, provider, consumer, team, route |
| ai_token_count | tokens | model, provider, consumer, team |
| consumer_budget_utilization | percentage | consumer, team |
| consumer_error_rate | percentage | consumer, route, error_type |
| route_cost_per_request | usd | route, consumer |
| team_ai_spend | usd | team, model, provider |

## Key Decision

**RAG override priority over METRIC:** The question "what should we do about the latency spike" mentions "latency" which is a metric keyword. However, "what should" is a RAG pattern that indicates the user wants analytical reasoning, not raw metric data. RAG check runs first to prevent these questions from routing to the metric SQL builder. This is the correct behavior per the plan spec.

## Deviations from Plan

None — plan executed exactly as written. The only implementation detail added was the RAG-over-metric priority ordering, which is a natural consequence of the pattern definitions in the plan but not explicitly called out in the priority ordering section.

## Self-Check

- `internal/domain/intelligence.go` exists: YES
- `internal/ontology/intent.go` exists: YES
- `internal/ontology/intent_test.go` exists: YES
- All tests pass: YES (`go test ./internal/ontology/... -run TestIntentClassifier|TestMetricCatalog` — ok)
- `go build ./...` passes: YES
- MetricCatalog.All() returns exactly 12: YES

## Self-Check: PASSED
