"use client"

import { useEffect, useState, useCallback } from "react"
import { AlertTriangle, Zap, TrendingDown, DollarSign, Clock } from "lucide-react"
import { cn } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface RootCause {
  origin_node_id: string
  origin_node_label: string
  explanation: string
}

interface AnomalyItem {
  id: string
  type: "latency_spike" | "error_rate_jump" | "throughput_drop" | "cost_spike"
  severity: "low" | "medium" | "high" | "critical"
  node_id: string
  node_type: string
  node_label: string
  current_val: number
  baseline_val: number
  sigma: number
  detected_at: string
  resolved_at: string | null
  root_cause: RootCause | null
}

interface AnomalyFeedProps {
  className?: string
  refreshInterval?: number // ms, default 30000
}

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const typeIcons: Record<AnomalyItem["type"], typeof Zap> = {
  latency_spike: Clock,
  error_rate_jump: AlertTriangle,
  throughput_drop: TrendingDown,
  cost_spike: DollarSign,
}

const typeLabels: Record<AnomalyItem["type"], string> = {
  latency_spike: "Latency Spike",
  error_rate_jump: "Error Rate Jump",
  throughput_drop: "Throughput Drop",
  cost_spike: "Cost Spike",
}

const severityStyles: Record<AnomalyItem["severity"], string> = {
  critical: "bg-destructive text-destructive-foreground",
  high: "bg-orange-500 text-white",
  medium: "bg-yellow-500 text-white",
  low: "bg-blue-500 text-white",
}

// ---------------------------------------------------------------------------
// Time helpers
// ---------------------------------------------------------------------------

function timeAgo(dateStr: string): string {
  const seconds = Math.floor(
    (Date.now() - new Date(dateStr).getTime()) / 1000
  )
  if (seconds < 60) return `${seconds}s ago`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

const BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:18081/api/v1"

function AnomalyFeed({
  className,
  refreshInterval = 30_000,
}: AnomalyFeedProps) {
  const [anomalies, setAnomalies] = useState<AnomalyItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchAnomalies = useCallback(async () => {
    try {
      const res = await fetch(`${BASE_URL}/anomalies?status=active`)
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const body = await res.json()
      setAnomalies(body.data ?? [])
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch anomalies")
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchAnomalies()
    const interval = setInterval(fetchAnomalies, refreshInterval)
    return () => clearInterval(interval)
  }, [fetchAnomalies, refreshInterval])

  if (loading) {
    return (
      <div className={cn("space-y-3", className)}>
        {Array.from({ length: 3 }).map((_, i) => (
          <div
            key={i}
            className="h-16 animate-pulse rounded-lg bg-muted"
          />
        ))}
      </div>
    )
  }

  if (error) {
    return (
      <div className={cn("rounded-lg border border-destructive/50 p-4 text-sm text-destructive", className)}>
        Failed to load anomalies: {error}
      </div>
    )
  }

  if (anomalies.length === 0) {
    return (
      <div className={cn("flex flex-col items-center justify-center rounded-lg border border-dashed p-8 text-center", className)}>
        <AlertTriangle className="mb-2 h-8 w-8 text-muted-foreground" />
        <p className="text-sm font-medium text-muted-foreground">
          No active anomalies
        </p>
        <p className="text-xs text-muted-foreground">
          All systems operating normally
        </p>
      </div>
    )
  }

  return (
    <div className={cn("space-y-2", className)}>
      {anomalies.map((anomaly) => {
        const Icon = typeIcons[anomaly.type] ?? AlertTriangle
        return (
          <a
            key={anomaly.id}
            href={`/anomalies/${anomaly.id}`}
            className="flex items-start gap-3 rounded-lg border p-3 transition-colors hover:bg-accent"
          >
            <div className="mt-0.5 shrink-0">
              <Icon className="h-4 w-4 text-muted-foreground" />
            </div>

            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-2">
                <Badge
                  variant="secondary"
                  className={cn("text-[10px]", severityStyles[anomaly.severity])}
                >
                  {anomaly.severity.toUpperCase()}
                </Badge>
                <span className="text-sm font-medium">
                  {typeLabels[anomaly.type]}
                </span>
              </div>

              <p className="mt-0.5 truncate text-xs text-muted-foreground">
                {anomaly.node_label}
                {anomaly.root_cause
                  ? ` — ${anomaly.root_cause.explanation}`
                  : ""}
              </p>
            </div>

            <span className="shrink-0 text-xs text-muted-foreground">
              {timeAgo(anomaly.detected_at)}
            </span>
          </a>
        )
      })}
    </div>
  )
}

export { AnomalyFeed }
export type { AnomalyItem, AnomalyFeedProps }
