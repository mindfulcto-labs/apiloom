"use client"

import { useEffect, useState, useCallback } from "react"
import { Activity, Shield, AlertTriangle } from "lucide-react"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { AnomalyFeed } from "@/components/anomaly/anomaly-feed"
import { cn } from "@/lib/utils"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface SLODefinition {
  id: string
  name: string
  target_metric: string
  target_value: number
  window: string
  node_id: string
  node_type: string
}

interface SLOStatus {
  slo: SLODefinition
  current_value: number
  burn_rate: number
  error_budget_total: number
  error_budget_remaining: number
  error_budget_percent: number
  breached: boolean
  last_evaluated: string
}

interface SLOWithStatus extends SLODefinition {
  status?: SLOStatus
}

// ---------------------------------------------------------------------------
// SLO Status Card
// ---------------------------------------------------------------------------

function burnRateColor(rate: number): string {
  if (rate >= 2.0) return "text-destructive"
  if (rate >= 1.0) return "text-orange-500"
  if (rate >= 0.5) return "text-yellow-500"
  return "text-success"
}

function budgetBarColor(percent: number): string {
  if (percent <= 0) return "bg-destructive"
  if (percent <= 25) return "bg-orange-500"
  if (percent <= 50) return "bg-yellow-500"
  return "bg-emerald-500"
}

function formatMetric(metric: string): string {
  switch (metric) {
    case "p99_latency_ms":
      return "P99 Latency"
    case "error_rate_percent":
      return "Error Rate"
    case "availability_percent":
      return "Availability"
    default:
      return metric
  }
}

function formatValue(metric: string, value: number): string {
  switch (metric) {
    case "p99_latency_ms":
      return `${value.toFixed(0)}ms`
    case "error_rate_percent":
      return `${value.toFixed(2)}%`
    case "availability_percent":
      return `${value.toFixed(2)}%`
    default:
      return value.toFixed(2)
  }
}

function SLOCard({ slo }: { slo: SLOWithStatus }) {
  const status = slo.status
  const currentValue = status?.current_value ?? 0
  const burnRate = status?.burn_rate ?? 0
  const budgetPercent = status?.error_budget_percent ?? 100
  const breached = status?.breached ?? false

  return (
    <Card className={cn(breached && "border-destructive/50")}>
      <CardHeader className="pb-2">
        <div className="flex items-center justify-between">
          <CardTitle className="text-sm font-medium">{slo.name}</CardTitle>
          {breached && (
            <AlertTriangle className="h-4 w-4 text-destructive" />
          )}
        </div>
        <CardDescription className="text-xs">
          {formatMetric(slo.target_metric)} &middot; {slo.window} window
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        {/* Current vs target */}
        <div className="flex items-baseline justify-between">
          <span className="text-2xl font-bold tracking-tight">
            {formatValue(slo.target_metric, currentValue)}
          </span>
          <span className="text-xs text-muted-foreground">
            target: {formatValue(slo.target_metric, slo.target_value)}
          </span>
        </div>

        {/* Burn rate */}
        <div className="flex items-center justify-between text-xs">
          <span className="text-muted-foreground">Burn Rate</span>
          <span className={cn("font-medium", burnRateColor(burnRate))}>
            {burnRate.toFixed(2)}x
          </span>
        </div>

        {/* Error budget bar */}
        <div>
          <div className="mb-1 flex items-center justify-between text-xs">
            <span className="text-muted-foreground">Error Budget</span>
            <span className="font-medium">
              {budgetPercent.toFixed(0)}% remaining
            </span>
          </div>
          <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
            <div
              className={cn("h-full rounded-full transition-all", budgetBarColor(budgetPercent))}
              style={{ width: `${Math.max(0, Math.min(100, budgetPercent))}%` }}
            />
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

const BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:18081/api/v1"

export default function AnomaliesPage() {
  const [slos, setSlos] = useState<SLOWithStatus[]>([])
  const [sloLoading, setSloLoading] = useState(true)

  const fetchSLOs = useCallback(async () => {
    try {
      const res = await fetch(`${BASE_URL}/slos`)
      if (!res.ok) return
      const body = await res.json()
      setSlos(body.data ?? [])
    } catch {
      // SLO fetch failure is non-fatal.
    } finally {
      setSloLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchSLOs()
    const interval = setInterval(fetchSLOs, 30_000)
    return () => clearInterval(interval)
  }, [fetchSLOs])

  return (
    <div className="space-y-8 p-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Anomalies</h1>
        <p className="text-sm text-muted-foreground">
          Active anomaly detection and SLO tracking
        </p>
      </div>

      {/* SLO Status Cards */}
      <section>
        <div className="mb-4 flex items-center gap-2">
          <Shield className="h-5 w-5 text-muted-foreground" />
          <h2 className="text-lg font-semibold">Service Level Objectives</h2>
        </div>

        {sloLoading ? (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <div
                key={i}
                className="h-40 animate-pulse rounded-lg bg-muted"
              />
            ))}
          </div>
        ) : slos.length === 0 ? (
          <Card>
            <CardContent className="flex flex-col items-center justify-center py-8 text-center">
              <Shield className="mb-2 h-8 w-8 text-muted-foreground" />
              <p className="text-sm font-medium text-muted-foreground">
                No SLOs defined
              </p>
              <p className="text-xs text-muted-foreground">
                Create SLOs via POST /api/v1/slos to track service health
              </p>
            </CardContent>
          </Card>
        ) : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {slos.map((slo) => (
              <SLOCard key={slo.id} slo={slo} />
            ))}
          </div>
        )}
      </section>

      {/* Anomaly Feed */}
      <section>
        <div className="mb-4 flex items-center gap-2">
          <Activity className="h-5 w-5 text-muted-foreground" />
          <h2 className="text-lg font-semibold">Active Anomalies</h2>
        </div>
        <AnomalyFeed />
      </section>
    </div>
  )
}
