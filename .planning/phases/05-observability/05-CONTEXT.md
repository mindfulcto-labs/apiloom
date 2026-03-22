# Phase 5: Observability - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 5 adds comprehensive observability: OpenTelemetry distributed tracing on every request, Prometheus metrics endpoint, structured JSON logging with slog, AI-specific metrics, and pre-built Grafana dashboard templates. This makes FlexGateway production-ready by giving SREs full visibility into gateway and AI workload performance.

**What ships:** OTel tracing with W3C context propagation, /metrics endpoint, structured JSON logging, AI metrics (tokens/sec, cost, budget utilization), 3 Grafana dashboards (Gateway Overview, AI Gateway, Upstream Health).

**What does NOT ship:** Request/response body logging (FR-5.5, P2 — defer), custom alerting rules, log aggregation setup (user's responsibility).
</domain>

<decisions>
## Implementation Decisions

### OpenTelemetry Tracing (REQ-5.1) [P0]
- Span on every proxied request with attributes: route, upstream, status_code, latency, consumer_id
- W3C Trace Context propagation (traceparent, tracestate headers)
- OTLP exporter (gRPC default, HTTP option)
- Child spans for: auth, rate limit, upstream call, AI proxy, response transform
- Sampling: always-on for < 10K RPS, head-based probability for higher
- Use go.opentelemetry.io/otel (already indirect dep from testcontainers)

### Prometheus Metrics (REQ-5.2) [P0]
- /metrics endpoint in Prometheus exposition format
- Metrics (from DevOps review): flexgw_requests_total, flexgw_request_duration_seconds, flexgw_active_connections, flexgw_config_reload_total, flexgw_upstream_requests_total, flexgw_upstream_request_duration_seconds
- Labels: route, method, status_code, consumer (CARDINALITY CONTROL: normalize routes to patterns, never raw paths)
- Go runtime metrics (goroutines, memory, GC)
- Use prometheus/client_golang

### Structured Logging (REQ-5.3) [P0]
- Already using slog with JSON handler (cmd/gateway/main.go)
- Add request logging middleware: timestamp, trace_id, method, path, status, latency_ms, consumer_id, upstream
- Sensitive headers auto-redacted (Authorization, Cookie, X-API-Key)
- Log levels: debug (per-request detail), info (startup/shutdown/reload), warn (rate limit near threshold, circuit breaker), error (failures)
- Per-request logging at debug level only (info at 10K RPS = death)

### AI-Specific Metrics (REQ-5.6) [P0]
- flexgw_llm_tokens_total (counter, labels: provider, model, direction[input/output], consumer)
- flexgw_llm_request_cost_dollars (counter, labels: provider, model, consumer)
- flexgw_llm_request_duration_seconds (histogram, labels: provider, model)
- flexgw_llm_budget_utilization_ratio (gauge, labels: consumer, period)
- flexgw_llm_fallback_total (counter, labels: primary_model, fallback_model)
- flexgw_llm_provider_errors_total (counter, labels: provider, error_type)

### Grafana Dashboards (REQ-5.4) [P1]
- Dashboard 1: Gateway Overview (RPS, p50/p95/p99 latency, error rate, top routes, top consumers)
- Dashboard 2: AI Gateway (tokens/sec, cost/request, model latency, budget utilization)
- Dashboard 3: Upstream Health (per-service latency, error rate, circuit breaker state)
- JSON files importable via Grafana dashboard import
- Bundled in Helm chart as ConfigMaps

### Claude's Discretion
- OTel SDK initialization pattern
- Prometheus registry setup (default vs custom)
- How to inject tracing into existing block chain
- Grafana dashboard JSON structure
- Metrics naming beyond the spec above
</decisions>

<specifics>
## Specific Ideas

### Middleware Integration Pattern
Tracing and metrics middleware wraps the entire handler chain:
```
Request -> TracingMiddleware -> MetricsMiddleware -> BlockChain -> Proxy
                                                                    |
                                         <- Response with spans + metrics
```

### docker-compose observability profile
```yaml
profiles:
  observability:
    otel-collector:
      image: otel/opentelemetry-collector-contrib
    prometheus:
      image: prom/prometheus
    grafana:
      image: grafana/grafana
      volumes: [./deploy/grafana/dashboards:/var/lib/grafana/dashboards]
```
</specifics>

<deferred>
## Deferred
- Request/response body logging (FR-5.5, P2)
- Custom alerting rules
- SLO burn rate alerts
- Log aggregation (Loki) integration
</deferred>

---

*Phase: 05-observability*
*Context gathered: 2026-03-21 via PRD Express Path*
