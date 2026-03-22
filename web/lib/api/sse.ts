"use client"

import { useEffect, useRef, useState, useCallback } from "react"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface TrafficMetrics {
  rps: number
  p50_ms: number
  p95_ms: number
  p99_ms: number
  error_rate: number
  active_connections: number
}

export interface TrafficPoint {
  timestamp: string
  rps: number
  errors: number
  latency_p99: number
}

interface SSEState<T> {
  data: T | null
  isConnected: boolean
  error: Error | null
}

interface SSEOptions {
  enabled?: boolean
}

// ---------------------------------------------------------------------------
// useSSE — generic Server-Sent Events hook with reconnection backoff
// ---------------------------------------------------------------------------

const MAX_BACKOFF_MS = 30_000

export function useSSE<T>(url: string, opts?: SSEOptions): SSEState<T> {
  const enabled = opts?.enabled ?? true
  const [state, setState] = useState<SSEState<T>>({
    data: null,
    isConnected: false,
    error: null,
  })
  const retryCount = useRef(0)
  const esRef = useRef<EventSource | null>(null)
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => {
    if (!enabled) {
      esRef.current?.close()
      esRef.current = null
      setState((s) => ({ ...s, isConnected: false }))
      return
    }

    function connect() {
      const es = new EventSource(url)
      esRef.current = es

      es.onopen = () => {
        retryCount.current = 0
        setState((s) => ({ ...s, isConnected: true, error: null }))
      }

      es.onmessage = (event) => {
        try {
          const parsed = JSON.parse(event.data) as T
          setState({ data: parsed, isConnected: true, error: null })
        } catch {
          // ignore parse errors
        }
      }

      es.onerror = () => {
        es.close()
        esRef.current = null
        setState((s) => ({ ...s, isConnected: false }))

        // Exponential backoff: 1s, 2s, 4s, 8s... max 30s
        const delay = Math.min(
          1000 * Math.pow(2, retryCount.current),
          MAX_BACKOFF_MS
        )
        retryCount.current += 1

        timerRef.current = setTimeout(connect, delay)
      }
    }

    connect()

    return () => {
      esRef.current?.close()
      esRef.current = null
      if (timerRef.current) clearTimeout(timerRef.current)
    }
  }, [url, enabled])

  return state
}

// ---------------------------------------------------------------------------
// Mock data generator for traffic metrics
// ---------------------------------------------------------------------------

function randomAround(base: number, variance: number): number {
  return Math.max(0, base + (Math.random() - 0.5) * 2 * variance)
}

function generateMockMetrics(): TrafficMetrics {
  return {
    rps: Math.round(randomAround(1250, 200)),
    p50_ms: Math.round(randomAround(12, 3)),
    p95_ms: Math.round(randomAround(45, 10)),
    p99_ms: Math.round(randomAround(120, 30)),
    error_rate: parseFloat(randomAround(1.2, 0.5).toFixed(2)),
    active_connections: Math.round(randomAround(340, 50)),
  }
}

function generateMockPoint(metrics: TrafficMetrics): TrafficPoint {
  return {
    timestamp: new Date().toISOString(),
    rps: metrics.rps,
    errors: Math.round(metrics.rps * (metrics.error_rate / 100)),
    latency_p99: metrics.p99_ms,
  }
}

// ---------------------------------------------------------------------------
// useTrafficStream — SSE with mock fallback
// ---------------------------------------------------------------------------

const API_BASE =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:18081/api/v1"
const MAX_HISTORY = 120

export function useTrafficStream(opts?: { enabled?: boolean }) {
  const enabled = opts?.enabled ?? true
  const sse = useSSE<TrafficMetrics>(`${API_BASE}/traffic/stream`, {
    enabled,
  })

  const [mockMetrics, setMockMetrics] = useState<TrafficMetrics | null>(null)
  const [history, setHistory] = useState<TrafficPoint[]>([])
  const [isMockFallback, setIsMockFallback] = useState(false)
  const mockTimerRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const sseFailedRef = useRef(false)

  // Track SSE failures to trigger mock fallback
  useEffect(() => {
    if (!enabled) return

    // If SSE has error or not connected after 3 seconds, use mock
    const timeout = setTimeout(() => {
      if (!sse.isConnected) {
        sseFailedRef.current = true
        setIsMockFallback(true)
      }
    }, 3000)

    if (sse.isConnected) {
      sseFailedRef.current = false
      setIsMockFallback(false)
    }

    return () => clearTimeout(timeout)
  }, [sse.isConnected, enabled])

  // Mock data generation fallback
  useEffect(() => {
    if (!enabled || !isMockFallback) {
      if (mockTimerRef.current) {
        clearInterval(mockTimerRef.current)
        mockTimerRef.current = null
      }
      return
    }

    function tick() {
      const m = generateMockMetrics()
      setMockMetrics(m)
      setHistory((prev) => {
        const point = generateMockPoint(m)
        const next = [...prev, point]
        return next.length > MAX_HISTORY ? next.slice(-MAX_HISTORY) : next
      })
    }

    tick() // immediate first tick
    mockTimerRef.current = setInterval(tick, 2000)

    return () => {
      if (mockTimerRef.current) clearInterval(mockTimerRef.current)
    }
  }, [enabled, isMockFallback])

  // When real SSE data arrives, append to history
  useEffect(() => {
    if (!sse.data || isMockFallback) return
    setHistory((prev) => {
      const point = generateMockPoint(sse.data!)
      const next = [...prev, point]
      return next.length > MAX_HISTORY ? next.slice(-MAX_HISTORY) : next
    })
  }, [sse.data, isMockFallback])

  const metrics = isMockFallback ? mockMetrics : sse.data
  const isLive = isMockFallback ? enabled : sse.isConnected

  return { metrics, history, isLive }
}
