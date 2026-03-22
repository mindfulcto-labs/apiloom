import { useAuthStore } from "@/lib/stores/auth-store"

// ---------------------------------------------------------------------------
// Graph API types
// ---------------------------------------------------------------------------

export interface GraphNode {
  id: string
  type: string
  label: string
  metadata: Record<string, unknown>
}

export interface GraphEdge {
  source: string
  target: string
  relationship: string
  confidence: number
}

export interface GraphData {
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export interface ImpactResult {
  id: string
  type: string
  label: string
  impactScore: number
  hops: number
}

export interface DriftItem {
  nodeId: string
  expected: string
  observed: string
  driftType: string
}

export interface ShadowAPI {
  path: string
  method: string
  observedConsumers: number
  firstSeen: string
  requestCount: number
}

// ---------------------------------------------------------------------------
// Base helpers (mirrors client.ts pattern)
// ---------------------------------------------------------------------------

const BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:18081/api/v1"

function getAuthHeader(): Record<string, string> {
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    return { Authorization: `Bearer ${session.accessToken}` }
  }
  return {}
}

async function graphRequest<T>(path: string): Promise<T> {
  const url = new URL(`${BASE_URL}${path}`, window.location.origin)
  const res = await fetch(url.toString(), {
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeader(),
    },
  })

  const body = await res.json()

  if (!res.ok) {
    throw new Error(body?.detail ?? `Graph API error: ${res.status}`)
  }

  return body as T
}

// ---------------------------------------------------------------------------
// Graph API client functions
// ---------------------------------------------------------------------------

export async function fetchDependencyGraph(
  nodeId: string,
  depth?: number
): Promise<GraphData> {
  const depthParam = depth ? `?depth=${depth}` : ""
  return graphRequest<GraphData>(
    `/graph/dependencies/${encodeURIComponent(nodeId)}${depthParam}`
  )
}

export async function fetchImpactAnalysis(
  nodeId: string
): Promise<ImpactResult[]> {
  const result = await graphRequest<{ impacted: ImpactResult[] }>(
    `/graph/impact/${encodeURIComponent(nodeId)}`
  )
  return result.impacted
}

export async function fetchDrift(): Promise<DriftItem[]> {
  return graphRequest<DriftItem[]>("/graph/drift")
}

export async function fetchShadowAPIs(): Promise<ShadowAPI[]> {
  return graphRequest<ShadowAPI[]>("/graph/shadow-apis")
}
