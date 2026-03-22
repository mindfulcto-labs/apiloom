import { useAuthStore } from "@/lib/stores/auth-store"

// ---------------------------------------------------------------------------
// Intelligence API types (mirror Go structs in internal/intelligence/)
// ---------------------------------------------------------------------------

export interface AffectedNode {
  node_id: string
  node_type: string
  node_label: string
  relationship: string
  hops: number
}

export interface ImpactAnalysisResult {
  affected_nodes: AffectedNode[]
  consumer_count: number
  revenue_at_risk_usd: number
  migration_effort: string // "none" | "low" | "medium" | "high"
  recommendations: string[]
}

export interface RootCauseChainEntry {
  node_id: string
  node_type: string
  node_label: string
  metric: string
  z_score: number
  detected_at: string
}

export interface ConfigCorrelationHint {
  config_version: string
  author: string
  changed_at: string
  confidence: number
}

export interface RootCauseResponse {
  anomaly_id: string
  anomaly_type: string
  severity: string
  node_label: string
  chain: RootCauseChainEntry[]
  explanation: string
  config_correlation: ConfigCorrelationHint | null
}

export interface CostPerRequestItem {
  group_value: string
  avg_cost_per_request_usd: number
  total_cost_usd: number
  request_count: number
}

export interface CostPerRequestResult {
  group_by: string
  items: CostPerRequestItem[]
}

export interface BaselineResponse {
  entity_type: string
  entity_id: string
  metric: string
  p50: number | null
  p95: number | null
  p99: number | null
  mean: number
  std_dev: number
  sample_count: number
  window_hours: number
  computed_at: string
}

export interface CorrelationResult {
  anomaly_id: string
  config_change_id: string
  config_version: string
  author: string
  changed_at: string
  confidence: number
  evidence: string
}

// ---------------------------------------------------------------------------
// Base helper — mirrors graph.ts pattern
// ---------------------------------------------------------------------------

const BASE_URL = "/api/proxy"

function getAuthHeader(): Record<string, string> {
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    return { Authorization: `Bearer ${session.accessToken}` }
  }
  return {}
}

async function intelligenceRequest<T>(path: string): Promise<T> {
  const url = new URL(`${BASE_URL}${path}`, window.location.origin)
  const res = await fetch(url.toString(), {
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeader(),
    },
  })

  const body = await res.json()

  if (!res.ok) {
    throw new Error(body?.detail ?? `Intelligence API error: ${res.status}`)
  }

  return body as T
}

// ---------------------------------------------------------------------------
// Intelligence API client functions
// ---------------------------------------------------------------------------

/** Fetch impact analysis for a given node ID. */
export async function fetchImpactAnalysis(
  nodeId: string
): Promise<ImpactAnalysisResult> {
  return intelligenceRequest<ImpactAnalysisResult>(
    `/intelligence/impact/${encodeURIComponent(nodeId)}`
  )
}

/** Fetch root cause analysis for a given anomaly ID. */
export async function fetchRootCause(
  anomalyId: string
): Promise<RootCauseResponse> {
  return intelligenceRequest<RootCauseResponse>(
    `/intelligence/root-cause/${encodeURIComponent(anomalyId)}`
  )
}

/** Fetch cost-per-request breakdown grouped by consumer, model, or service. */
export async function fetchCostPerRequest(
  groupBy: "consumer" | "model" | "service" = "model",
  from?: string,
  to?: string
): Promise<CostPerRequestResult> {
  const params = new URLSearchParams({ group_by: groupBy })
  if (from) params.set("from", from)
  if (to) params.set("to", to)
  return intelligenceRequest<CostPerRequestResult>(
    `/intelligence/cost?${params}`
  )
}

/** Fetch baselines for a given entity type (and optionally a specific entity). */
export async function fetchBaselines(
  entityType: "route" | "consumer",
  entityId?: string
): Promise<BaselineResponse[]> {
  const params = new URLSearchParams({ entity_type: entityType })
  if (entityId) params.set("entity_id", entityId)
  return intelligenceRequest<BaselineResponse[]>(
    `/intelligence/baselines?${params}`
  )
}

/** Fetch config-change correlations for a given anomaly. */
export async function fetchCorrelations(
  anomalyId: string
): Promise<CorrelationResult[]> {
  return intelligenceRequest<CorrelationResult[]>(
    `/intelligence/correlations/${encodeURIComponent(anomalyId)}`
  )
}
