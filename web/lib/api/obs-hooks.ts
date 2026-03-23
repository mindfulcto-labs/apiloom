"use client"

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { useEffect, useRef, useState } from "react"
import { useSSE } from "./sse"
import type {
  MetricSeries,
  SummaryMetrics,
  ObsStreamPayload,
  TraceListItem,
  Trace,
  RequestContext,
  AlertRule,
  HeatmapData,
  AIObsData,
  ServiceMapData,
  Dashboard,
} from "./obs-types"

const API = "/api/proxy"

// ---------------------------------------------------------------------------
// Generic fetch helper for obs endpoints
// ---------------------------------------------------------------------------

async function obsGet<T>(path: string, params?: Record<string, string | undefined>): Promise<T> {
  const url = new URL(path, window.location.origin)
  if (params) {
    for (const [key, value] of Object.entries(params)) {
      if (value !== undefined && value !== "") {
        url.searchParams.set(key, value)
      }
    }
  }
  const res = await fetch(url.toString())
  if (!res.ok) {
    const err = await res.json().catch(() => ({ detail: "Request failed" }))
    throw new Error(err.detail ?? "Request failed")
  }
  return res.json() as Promise<T>
}

async function obsPost<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ detail: "Request failed" }))
    throw new Error(err.detail ?? "Request failed")
  }
  return res.json() as Promise<T>
}

async function obsPatch<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(path, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ detail: "Request failed" }))
    throw new Error(err.detail ?? "Request failed")
  }
  return res.json() as Promise<T>
}

async function obsDelete(path: string): Promise<void> {
  const res = await fetch(path, { method: "DELETE" })
  if (!res.ok && res.status !== 204) {
    const err = await res.json().catch(() => ({ detail: "Request failed" }))
    throw new Error(err.detail ?? "Request failed")
  }
}

// ---------------------------------------------------------------------------
// Mock data for SSE fallback
// ---------------------------------------------------------------------------

function generateMockObsPayload(): ObsStreamPayload {
  const randomAround = (base: number, v: number) =>
    Math.max(0, base + (Math.random() - 0.5) * 2 * v)
  return {
    rps: Math.round(randomAround(1250, 200)),
    p50_ms: Math.round(randomAround(12, 3)),
    p95_ms: Math.round(randomAround(45, 10)),
    p99_ms: Math.round(randomAround(120, 30)),
    error_rate: parseFloat(randomAround(1.2, 0.5).toFixed(2)),
    active_connections: Math.round(randomAround(340, 50)),
  }
}

// ---------------------------------------------------------------------------
// Real-time stream
// ---------------------------------------------------------------------------

/**
 * useObsStream subscribes to the SSE metrics stream with mock fallback (3s timeout).
 * Same pattern as useTrafficStream in sse.ts.
 */
export function useObsStream(opts?: { enabled?: boolean }) {
  const enabled = opts?.enabled ?? true
  const sse = useSSE<ObsStreamPayload>(`${API}/obs/metrics/stream`, { enabled })

  const [mockPayload, setMockPayload] = useState<ObsStreamPayload | null>(null)
  const [isMockFallback, setIsMockFallback] = useState(false)
  const mockTimerRef = useRef<ReturnType<typeof setInterval> | null>(null)

  // Start mock fallback if SSE not connected after 3 seconds
  useEffect(() => {
    if (!enabled) return
    const timeout = setTimeout(() => {
      if (!sse.isConnected) {
        setIsMockFallback(true)
      }
    }, 3000)
    if (sse.isConnected) {
      setIsMockFallback(false)
    }
    return () => clearTimeout(timeout)
  }, [sse.isConnected, enabled])

  // Mock data tick
  useEffect(() => {
    if (!enabled || !isMockFallback) {
      if (mockTimerRef.current) {
        clearInterval(mockTimerRef.current)
        mockTimerRef.current = null
      }
      return
    }
    const tick = () => setMockPayload(generateMockObsPayload())
    tick()
    mockTimerRef.current = setInterval(tick, 2000)
    return () => {
      if (mockTimerRef.current) clearInterval(mockTimerRef.current)
    }
  }, [enabled, isMockFallback])

  const payload = isMockFallback ? mockPayload : sse.data
  const isLive = isMockFallback ? enabled : sse.isConnected

  return { payload, isLive }
}

// ---------------------------------------------------------------------------
// Historical metrics
// ---------------------------------------------------------------------------

export function useObsMetrics(groupBy: string, window: string, routeId?: string) {
  return useQuery({
    queryKey: ["obs", "metrics", groupBy, window, routeId],
    queryFn: () =>
      obsGet<{ data: MetricSeries[] }>(`${API}/obs/metrics`, {
        group_by: groupBy,
        window,
        ...(routeId ? { route_id: routeId } : {}),
      }),
    refetchInterval: 30_000,
  })
}

export function useObsSummary(window: string) {
  return useQuery({
    queryKey: ["obs", "summary", window],
    queryFn: () => obsGet<SummaryMetrics>(`${API}/obs/metrics/summary`, { window }),
    refetchInterval: 10_000,
  })
}

// ---------------------------------------------------------------------------
// Traces
// ---------------------------------------------------------------------------

export function useObsTraces(filters?: {
  status?: string
  routeId?: string
  window?: string
}) {
  return useQuery({
    queryKey: ["obs", "traces", filters],
    queryFn: () =>
      obsGet<{ data: TraceListItem[]; has_more: boolean }>(`${API}/obs/traces`, {
        ...(filters?.status ? { status: filters.status } : {}),
        ...(filters?.routeId ? { route_id: filters.routeId } : {}),
      }),
    refetchInterval: 15_000,
  })
}

export function useObsTrace(traceId: string | null) {
  return useQuery({
    queryKey: ["obs", "trace", traceId],
    queryFn: () => obsGet<Trace>(`${API}/obs/traces/${traceId}`),
    enabled: !!traceId,
  })
}

export function useRequestContext(requestId: string | null) {
  return useQuery({
    queryKey: ["obs", "request-context", requestId],
    queryFn: () => obsGet<RequestContext>(`${API}/obs/requests/${requestId}/context`),
    enabled: !!requestId,
  })
}

// ---------------------------------------------------------------------------
// Alerts
// ---------------------------------------------------------------------------

export function useAlertRules() {
  return useQuery({
    queryKey: ["obs", "alerts"],
    queryFn: () => obsGet<{ data: AlertRule[] }>(`${API}/obs/alerts`),
    refetchInterval: 30_000,
  })
}

export function useCreateAlertRule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (rule: Omit<AlertRule, "id" | "state">) =>
      obsPost<AlertRule>(`${API}/obs/alerts`, rule),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["obs", "alerts"] }),
  })
}

export function useDeleteAlertRule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => obsDelete(`${API}/obs/alerts/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["obs", "alerts"] }),
  })
}

// ---------------------------------------------------------------------------
// AI Metrics
// ---------------------------------------------------------------------------

export function useAIMetrics(window: string) {
  return useQuery({
    queryKey: ["obs", "ai-metrics", window],
    queryFn: () => obsGet<AIObsData>(`${API}/obs/ai/metrics`, { window }),
    refetchInterval: 30_000,
  })
}

// ---------------------------------------------------------------------------
// Heatmap
// ---------------------------------------------------------------------------

export function useLatencyHeatmap(window: string) {
  return useQuery({
    queryKey: ["obs", "heatmap", window],
    queryFn: () => obsGet<HeatmapData>(`${API}/obs/metrics/heatmap`, { window }),
    refetchInterval: 60_000,
  })
}

// ---------------------------------------------------------------------------
// Service Map
// ---------------------------------------------------------------------------

export function useServiceMap() {
  return useQuery({
    queryKey: ["obs", "service-map"],
    queryFn: () => obsGet<ServiceMapData>(`${API}/obs/service-map`),
    refetchInterval: 60_000,
  })
}

// ---------------------------------------------------------------------------
// Custom Dashboards
// ---------------------------------------------------------------------------

export function useDashboards() {
  return useQuery({
    queryKey: ["obs", "dashboards"],
    queryFn: () => obsGet<{ data: Dashboard[] }>(`${API}/obs/dashboards`),
  })
}

export function useSaveDashboard() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (d: Partial<Dashboard> & { id?: string }) =>
      d.id
        ? obsPatch<Dashboard>(`${API}/obs/dashboards/${d.id}`, d)
        : obsPost<Dashboard>(`${API}/obs/dashboards`, d),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["obs", "dashboards"] }),
  })
}

export function useDeleteDashboard() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => obsDelete(`${API}/obs/dashboards/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["obs", "dashboards"] }),
  })
}
