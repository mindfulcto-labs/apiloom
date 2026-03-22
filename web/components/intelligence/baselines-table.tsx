"use client"

import { useEffect, useState } from "react"
import { Activity, RefreshCw } from "lucide-react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  fetchBaselines,
  type BaselineResponse,
} from "@/lib/api/intelligence"

// ---------------------------------------------------------------------------
// Entity type selector
// ---------------------------------------------------------------------------

type EntityType = "route" | "consumer"

const ENTITY_OPTIONS: { value: EntityType; label: string }[] = [
  { value: "route", label: "Routes" },
  { value: "consumer", label: "Consumers" },
]

// ---------------------------------------------------------------------------
// Metric formatter
// ---------------------------------------------------------------------------

function fmt(val: number | null, unit: string): string {
  if (val === null || val === undefined) return "-"
  return `${val.toFixed(1)}${unit}`
}

// ---------------------------------------------------------------------------
// Freshness indicator
// ---------------------------------------------------------------------------

function Freshness({ computedAt }: { computedAt: string }) {
  const ageMs = Date.now() - new Date(computedAt).getTime()
  const ageH = ageMs / 3_600_000
  const stale = ageH > 48
  return (
    <span
      className={`text-[10px] ${stale ? "text-yellow-600" : "text-muted-foreground"}`}
      title={new Date(computedAt).toLocaleString()}
    >
      {ageH < 1
        ? "< 1h ago"
        : ageH < 24
        ? `${Math.floor(ageH)}h ago`
        : `${Math.floor(ageH / 24)}d ago`}
      {stale && " (stale)"}
    </span>
  )
}

// ---------------------------------------------------------------------------
// Metric label helper
// ---------------------------------------------------------------------------

const METRIC_LABELS: Record<string, string> = {
  p50_ms: "p50 ms",
  p95_ms: "p95 ms",
  p99_ms: "p99 ms",
  error_rate: "Error rate",
  rps: "RPS",
}

function metricLabel(m: string): string {
  return METRIC_LABELS[m] ?? m
}

function metricUnit(m: string): string {
  if (m.endsWith("_ms")) return " ms"
  if (m === "error_rate") return "%"
  if (m === "rps") return ""
  return ""
}

function metricValue(val: number | null, metric: string): string {
  if (val === null || val === undefined) return "-"
  if (metric === "error_rate") return `${(val * 100).toFixed(2)}%`
  return fmt(val, metricUnit(metric))
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function Skeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 5 }).map((_, i) => (
        <div key={i} className="h-14 animate-pulse rounded-md border border-border bg-muted" />
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// BaselinesTable
// ---------------------------------------------------------------------------

export function BaselinesTable() {
  const [entityType, setEntityType] = useState<EntityType>("route")
  const [baselines, setBaselines] = useState<BaselineResponse[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function load(eType: EntityType) {
    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchBaselines(eType)
      .then((data) => {
        if (!cancelled) {
          setBaselines(data ?? [])
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load baselines")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }

  useEffect(() => {
    return load(entityType)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [entityType])

  // Group by entity_id to show one row per entity with all metrics as columns
  const byEntity = new Map<string, BaselineResponse[]>()
  for (const b of baselines) {
    const existing = byEntity.get(b.entity_id) ?? []
    existing.push(b)
    byEntity.set(b.entity_id, existing)
  }

  const metrics = ["p50_ms", "p95_ms", "p99_ms", "error_rate", "rps"]

  return (
    <div className="flex h-full flex-col gap-4">
      {/* Controls */}
      <div className="flex items-center justify-between">
        <div className="inline-flex rounded-lg border border-border bg-muted p-0.5">
          {ENTITY_OPTIONS.map((opt) => (
            <button
              key={opt.value}
              onClick={() => setEntityType(opt.value)}
              className={`rounded-md px-3 py-1 text-xs font-medium transition-all ${
                entityType === opt.value
                  ? "bg-background text-foreground shadow-sm"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>

        <button
          onClick={() => load(entityType)}
          disabled={isLoading}
          className="flex items-center gap-1.5 rounded-md border border-border px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
        >
          <RefreshCw className={`h-3 w-3 ${isLoading ? "animate-spin" : ""}`} />
          Refresh
        </button>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        {isLoading ? (
          <Skeleton />
        ) : error ? (
          <div className="rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
            {error}
          </div>
        ) : byEntity.size === 0 ? (
          <Card>
            <CardContent className="flex flex-col items-center justify-center py-12 gap-3">
              <Activity className="h-8 w-8 text-muted-foreground/40" />
              <p className="text-sm text-muted-foreground">No baseline data available</p>
              <p className="text-xs text-muted-foreground/70">
                Baselines are computed hourly from the last 24 hours of traffic.
              </p>
            </CardContent>
          </Card>
        ) : (
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-sm">
                Baselines — {entityType}s ({byEntity.size} entities)
              </CardTitle>
            </CardHeader>
            <CardContent>
              {/* Table */}
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b border-border text-left">
                      <th className="pb-2 pr-4 text-xs font-medium text-muted-foreground">
                        Entity
                      </th>
                      {metrics.map((m) => (
                        <th key={m} className="pb-2 pr-4 text-xs font-medium text-muted-foreground">
                          {metricLabel(m)}
                        </th>
                      ))}
                      <th className="pb-2 text-xs font-medium text-muted-foreground">
                        Samples
                      </th>
                      <th className="pb-2 text-xs font-medium text-muted-foreground">
                        Updated
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {Array.from(byEntity.entries()).map(([entityId, rows]) => {
                      // Map metric → baseline row for quick lookup
                      const byMetric = new Map(rows.map((r) => [r.metric, r]))
                      // Use the first row for entity-level data
                      const first = rows[0]
                      const totalSamples = rows.reduce((s, r) => s + r.sample_count, 0)
                      const latestComputedAt = rows.reduce(
                        (latest, r) => (r.computed_at > latest ? r.computed_at : latest),
                        rows[0].computed_at
                      )

                      return (
                        <tr key={entityId} className="border-b border-border/50">
                          <td className="py-2 pr-4">
                            <div className="font-mono text-xs text-muted-foreground truncate max-w-[120px]" title={entityId}>
                              {entityId.length > 12 ? `${entityId.slice(0, 8)}...` : entityId}
                            </div>
                            <div className="text-[10px] text-muted-foreground/60">
                              {first.window_hours}h window
                            </div>
                          </td>
                          {metrics.map((m) => {
                            const row = byMetric.get(m)
                            return (
                              <td key={m} className="py-2 pr-4">
                                {row ? (
                                  <div>
                                    <div className="font-medium">
                                      {metricValue(row.mean, m)}
                                    </div>
                                    {row.p50 !== null && row.p50 !== undefined && (
                                      <div className="text-[10px] text-muted-foreground">
                                        p50: {metricValue(row.p50, m)}
                                      </div>
                                    )}
                                  </div>
                                ) : (
                                  <span className="text-muted-foreground/50">-</span>
                                )}
                              </td>
                            )
                          })}
                          <td className="py-2 pr-4 text-xs text-muted-foreground">
                            {totalSamples.toLocaleString()}
                          </td>
                          <td className="py-2">
                            <Freshness computedAt={latestComputedAt} />
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
