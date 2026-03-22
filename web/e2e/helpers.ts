// ---------------------------------------------------------------------------
// Integration test helpers — setup/teardown via control plane API
// ---------------------------------------------------------------------------

const API_BASE = process.env.API_BASE_URL || "http://localhost:18081/api/v1"

/**
 * Generic API request against the control plane.
 * Throws on non-2xx responses with the status and body for debugging.
 */
export async function apiRequest<T>(
  path: string,
  options?: RequestInit,
): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { "Content-Type": "application/json", ...options?.headers },
    ...options,
  })
  if (!res.ok) {
    throw new Error(`API ${res.status}: ${await res.text()}`)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

// ---------------------------------------------------------------------------
// Route helpers
// ---------------------------------------------------------------------------

interface RouteResponse {
  id: string
  name: string
  config: Record<string, unknown>
  [key: string]: unknown
}

export async function createTestRoute(name: string): Promise<RouteResponse> {
  return apiRequest<RouteResponse>("/routes", {
    method: "POST",
    body: JSON.stringify({
      name,
      config: { path: `/${name}`, methods: ["GET"] },
    }),
  })
}

export async function deleteRoute(id: string): Promise<void> {
  return apiRequest<void>(`/routes/${id}`, { method: "DELETE" })
}

// ---------------------------------------------------------------------------
// Consumer helpers
// ---------------------------------------------------------------------------

interface ConsumerResponse {
  id: string
  name: string
  is_active: boolean
  [key: string]: unknown
}

export async function createTestConsumer(
  name: string,
): Promise<ConsumerResponse> {
  return apiRequest<ConsumerResponse>("/consumers", {
    method: "POST",
    body: JSON.stringify({ name }),
  })
}

export async function deleteConsumer(id: string): Promise<void> {
  return apiRequest<void>(`/consumers/${id}`, { method: "DELETE" })
}

// ---------------------------------------------------------------------------
// API key helpers
// ---------------------------------------------------------------------------

interface KeyCreateResponse {
  key: string
  api_key: {
    id: string
    consumer_id: string
    key_prefix: string
    is_active: boolean
    [key: string]: unknown
  }
}

export async function createTestKey(
  consumerId: string,
): Promise<KeyCreateResponse> {
  return apiRequest<KeyCreateResponse>(`/consumers/${consumerId}/keys`, {
    method: "POST",
  })
}

// ---------------------------------------------------------------------------
// Status / health helpers
// ---------------------------------------------------------------------------

interface StatusResponse {
  version: string
  uptime_seconds: number
  database: { status: string; latency_ms: number }
  resources: { routes: number; backends: number; consumers: number }
}

export async function getStatus(): Promise<StatusResponse> {
  return apiRequest<StatusResponse>("/status")
}

/**
 * Wait for the control plane API to become reachable.
 * Used at the start of integration tests when the docker compose stack
 * may still be booting.
 */
export async function waitForApi(
  maxRetries = 30,
  delayMs = 1000,
): Promise<boolean> {
  for (let i = 0; i < maxRetries; i++) {
    try {
      await getStatus()
      return true
    } catch {
      await new Promise((r) => setTimeout(r, delayMs))
    }
  }
  return false
}
