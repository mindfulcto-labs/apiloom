"use client"

import { useState, useMemo } from "react"
import { useLatencyHeatmap } from "@/lib/api/obs-hooks"
import type { TimeWindow } from "@/lib/api/obs-types"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

// ---------------------------------------------------------------------------
// Color scale: green (low) → yellow → red (high)
// ---------------------------------------------------------------------------

function latencyColor(ms: number, maxMs: number): string {
  const ratio = Math.min(ms / Math.max(maxMs, 1), 1)
  const hue = Math.round(120 * (1 - ratio))
  return `hsl(${hue}, 70%, 45%)`
}

// 95th percentile to avoid outlier distortion
function p95Value(values: number[]): number {
  if (values.length === 0) return 1
  const sorted = [...values].sort((a, b) => a - b)
  const idx = Math.floor(sorted.length * 0.95)
  return sorted[Math.min(idx, sorted.length - 1)] || 1
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function HeatmapSkeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 6 }).map((_, row) => (
        <div key={row} className="flex gap-1">
          <div className="h-8 w-40 shrink-0 animate-pulse rounded bg-muted" />
          {Array.from({ length: 12 }).map((_, col) => (
            <div key={col} className="h-8 flex-1 animate-pulse rounded bg-muted/50" />
          ))}
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Percentile selector options
// ---------------------------------------------------------------------------

type Percentile = "p50_ms" | "p95_ms" | "p99_ms"

const PERCENTILE_OPTIONS: { value: Percentile; label: string }[] = [
  { value: "p50_ms", label: "P50" },
  { value: "p95_ms", label: "P95" },
  { value: "p99_ms", label: "P99" },
]

const WINDOW_OPTIONS: { value: TimeWindow; label: string }[] = [
  { value: "1h", label: "Last 1h" },
  { value: "24h", label: "Last 24h" },
  { value: "7d", label: "Last 7d" },
]

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function HeatmapPage() {
  const [window, setWindow] = useState<TimeWindow>("1h")
  const [percentile, setPercentile] = useState<Percentile>("p95_ms")
  const [tooltip, setTooltip] = useState<{
    route: string
    time: string
    p50: number
    p95: number
    p99: number
    count: number
  } | null>(null)

  const { data, isLoading } = useLatencyHeatmap(window)

  // Compute max value for color scale
  const maxMs = useMemo(() => {
    if (!data?.cells || data.cells.length === 0) return 1000
    const vals = data.cells.map((c) => c[percentile])
    return p95Value(vals)
  }, [data, percentile])

  // Format time bucket as HH:mm
  function formatBucket(iso: string): string {
    try {
      return new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
    } catch {
      return iso
    }
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Latency Heatmap</h1>
        <p className="text-sm text-muted-foreground mt-1">
          Endpoint latency distribution over time — green is fast, red is slow
        </p>
      </div>

      {/* Toolbar */}
      <div className="flex flex-wrap items-center gap-3">
        <Select value={window} onValueChange={(v) => setWindow((v ?? "1h") as TimeWindow)}>
          <SelectTrigger className="w-[130px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {WINDOW_OPTIONS.map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Select value={percentile} onValueChange={(v) => setPercentile((v ?? "p95_ms") as Percentile)}>
          <SelectTrigger className="w-[100px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {PERCENTILE_OPTIONS.map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Color scale legend */}
        <div className="ml-auto flex items-center gap-2 text-xs text-muted-foreground">
          <span>0ms</span>
          <div
            className="h-4 w-32 rounded"
            style={{
              background: "linear-gradient(to right, hsl(120,70%,45%), hsl(60,70%,45%), hsl(0,70%,45%))",
            }}
          />
          <span>{Math.round(maxMs)}ms</span>
        </div>
      </div>

      {/* Tooltip */}
      {tooltip && (
        <div className="rounded-lg border bg-popover px-3 py-2 text-xs shadow-md w-fit">
          <div className="font-medium font-mono">{tooltip.route}</div>
          <div className="text-muted-foreground">{tooltip.time}</div>
          <div className="mt-1 space-y-0.5">
            <div>P50: <span className="font-mono">{tooltip.p50}ms</span></div>
            <div>P95: <span className="font-mono">{tooltip.p95}ms</span></div>
            <div>P99: <span className="font-mono">{tooltip.p99}ms</span></div>
            <div>Requests: <span className="font-mono">{tooltip.count.toLocaleString()}</span></div>
          </div>
        </div>
      )}

      {/* Grid */}
      {isLoading ? (
        <HeatmapSkeleton />
      ) : !data || data.cells.length === 0 ? (
        <div className="rounded-xl border bg-card p-12 text-center">
          <p className="text-sm text-muted-foreground">
            No latency data available. Heatmap appears after traffic flows through the gateway.
          </p>
        </div>
      ) : (
        <div className="overflow-x-auto rounded-xl border bg-card p-4">
          <div className="min-w-max">
            {/* Time header row */}
            <div className="flex gap-0.5 mb-1">
              <div className="w-44 shrink-0" />
              {data.time_buckets.map((t) => (
                <div
                  key={t}
                  className="w-16 shrink-0 text-center text-[10px] text-muted-foreground"
                >
                  {formatBucket(t)}
                </div>
              ))}
            </div>

            {/* Route rows */}
            {data.routes.map((route) => (
              <div key={route} className="flex gap-0.5 mb-0.5">
                {/* Route name */}
                <div
                  className="w-44 shrink-0 pr-2 text-right text-xs text-muted-foreground font-mono truncate"
                  title={route}
                >
                  {route}
                </div>

                {/* Cells */}
                {data.time_buckets.map((t) => {
                  const cell = data.cells.find((c) => c.route === route && c.time === t)
                  const value = cell ? cell[percentile] : null

                  return (
                    <div
                      key={t}
                      className="w-16 h-8 shrink-0 rounded-sm cursor-pointer transition-opacity hover:opacity-80"
                      style={{
                        background: value != null
                          ? latencyColor(value, maxMs)
                          : "hsl(var(--muted))",
                        opacity: value != null ? 1 : 0.3,
                      }}
                      onMouseEnter={() => {
                        if (cell) {
                          setTooltip({
                            route: cell.route,
                            time: formatBucket(cell.time),
                            p50: Math.round(cell.p50_ms),
                            p95: Math.round(cell.p95_ms),
                            p99: Math.round(cell.p99_ms),
                            count: cell.request_count,
                          })
                        } else {
                          setTooltip(null)
                        }
                      }}
                      onMouseLeave={() => setTooltip(null)}
                    />
                  )
                })}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
