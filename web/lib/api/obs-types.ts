// obs-types.ts — single source of truth for all OBS API types

// --- Metrics ---
export interface MetricPoint {
  timestamp: string
  requests: number
  errors: number
  p50_ms: number
  p95_ms: number
  p99_ms: number
  rps: number
}

export interface MetricSeries {
  label: string
  points: MetricPoint[]
}

export interface SummaryMetrics {
  rps: number
  error_rate: number // 0.0-1.0
  p50_ms: number
  p95_ms: number
  p99_ms: number
  total_reqs: number
}

// Wire format from SSE stream (matches existing TrafficMetrics shape for backward compat)
export interface ObsStreamPayload {
  rps: number
  p50_ms: number
  p95_ms: number
  p99_ms: number
  error_rate: number
  active_connections: number
}

// --- Traces ---
export interface SpanEvent {
  name: string
  timestamp: string
  attributes: Record<string, unknown>
}

export interface Span {
  span_id: string
  trace_id: string
  parent_id: string // empty string = root
  name: string
  kind: string
  status: "ok" | "error" | "unset"
  start_time: string
  duration_ms: number
  attributes: Record<string, unknown>
  events: SpanEvent[]
  children?: Span[]
}

export interface Trace {
  trace_id: string
  root_span_id: string
  root_name: string
  status: "ok" | "error" | "unset"
  duration_ms: number
  start_time: string
  spans: Span[]
  attributes: Record<string, unknown>
}

export interface TraceListItem {
  trace_id: string
  root_name: string
  status: "ok" | "error" | "unset"
  duration_ms: number
  start_time: string
  service: string
}

export interface RequestLogSummary {
  id: string
  timestamp: string
  method: string
  path: string
  status: number
  latency_ms: number
  route_name: string
  consumer_name: string
  error?: string
}

export interface RequestContext {
  request_id: string
  trace: Trace | null
  log_entry: RequestLogSummary | null
  metrics: SummaryMetrics | null
}

// --- Alerts ---
export type AlertCondition = "gt" | "lt" | "gte" | "lte"
export type AlertSeverity = "info" | "warning" | "critical"
export type AlertMetric =
  | "rps"
  | "error_rate"
  | "p50_latency_ms"
  | "p95_latency_ms"
  | "p99_latency_ms"
  | "llm_cost_usd"

export interface AlertState {
  rule_id: string
  firing: boolean
  last_value: number
  fired_at: string | null
  resolved_at: string | null
}

export interface AlertRule {
  id: string
  name: string
  metric: AlertMetric
  condition: AlertCondition
  threshold: number
  window_seconds: number
  severity: AlertSeverity
  enabled: boolean
  notification_channel: string
  state?: AlertState
}

// --- Heatmap ---
export interface HeatmapCell {
  time: string
  route: string
  p50_ms: number
  p95_ms: number
  p99_ms: number
  request_count: number
}

export interface HeatmapData {
  cells: HeatmapCell[]
  routes: string[]
  time_buckets: string[]
}

// --- AI Metrics ---
export interface AIProviderMetrics {
  provider: string
  model: string
  tokens_in: number
  tokens_out: number
  cost_usd: number
  request_count: number
  avg_latency_ms: number
  p99_latency_ms: number
}

export interface AIObsData {
  providers: AIProviderMetrics[]
  total_cost_usd: number
  total_tokens: number
  budget_utilization: Record<string, number> // consumer_id → 0.0-1.0
}

// --- Service Map ---
export interface ServiceMapNode {
  id: string
  label: string
  type: "route" | "backend" | "consumer" | "external"
  health_score: number // 0-100
  rps: number
  error_rate: number
}

export interface ServiceMapEdge {
  source: string
  target: string
  throughput_rps: number
  avg_latency_ms: number
  error_rate: number
}

export interface ServiceMapData {
  nodes: ServiceMapNode[]
  edges: ServiceMapEdge[]
}

// --- Custom Dashboard ---
export type WidgetType =
  | "metric_card"
  | "line_chart"
  | "bar_chart"
  | "heatmap"
  | "alert_list"
  | "ai_cost"
export type GroupBy = "route" | "consumer" | "method" | "status_code"
export type TimeWindow = "5m" | "1h" | "24h" | "7d"

export interface WidgetConfig {
  id: string
  type: WidgetType
  title: string
  metric?: AlertMetric
  group_by?: GroupBy
  window?: TimeWindow
  col: number
  row: number
  w: number
  h: number
}

export interface Dashboard {
  id: string
  name: string
  is_default: boolean
  widgets: WidgetConfig[]
}
