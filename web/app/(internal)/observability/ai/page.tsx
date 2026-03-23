"use client"

import { useState } from "react"
import dynamic from "next/dynamic"
import { Cpu, Coins, Zap, Timer } from "lucide-react"
import { useAIMetrics } from "@/lib/api/obs-hooks"
import { MetricCard } from "@/components/ui/metric-card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { TimeWindow } from "@/lib/api/obs-types"

// Lazy-load Recharts charts
const AIObsCharts = dynamic(() => import("./ai-obs-charts"), {
  loading: () => <ChartsSkeleton />,
  ssr: false,
})

// ---------------------------------------------------------------------------
// Skeletons
// ---------------------------------------------------------------------------

function MetricCardSkeleton() {
  return (
    <div className="rounded-xl border border-border p-4 space-y-3">
      <div className="flex items-center justify-between">
        <div className="h-3 w-20 animate-pulse rounded bg-muted" />
        <div className="h-4 w-4 animate-pulse rounded bg-muted" />
      </div>
      <div className="h-8 w-16 animate-pulse rounded bg-muted" />
      <div className="h-3 w-24 animate-pulse rounded bg-muted" />
    </div>
  )
}

function ChartsSkeleton() {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <div className="rounded-xl border bg-card p-4 space-y-3">
        <div className="h-4 w-40 animate-pulse rounded bg-muted" />
        <div className="h-[200px] animate-pulse rounded-lg bg-muted/50" />
      </div>
      <div className="rounded-xl border bg-card p-4 space-y-3">
        <div className="h-4 w-32 animate-pulse rounded bg-muted" />
        <div className="h-[200px] animate-pulse rounded-lg bg-muted/50" />
      </div>
      <div className="lg:col-span-2 rounded-xl border bg-card p-4 space-y-3">
        <div className="h-4 w-36 animate-pulse rounded bg-muted" />
        <div className="h-[160px] animate-pulse rounded-lg bg-muted/50" />
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Window options
// ---------------------------------------------------------------------------

const WINDOW_OPTIONS: { value: TimeWindow; label: string }[] = [
  { value: "1h", label: "Last 1h" },
  { value: "24h", label: "Last 24h" },
  { value: "7d", label: "Last 7d" },
]

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function AIObservabilityPage() {
  const [window, setWindow] = useState<TimeWindow>("24h")
  const { data, isLoading } = useAIMetrics(window)

  // Compute aggregate avg latency across all providers
  const avgLatencyMs = data?.providers && data.providers.length > 0
    ? Math.round(
        data.providers.reduce((sum, p) => sum + p.avg_latency_ms * p.request_count, 0) /
          data.providers.reduce((sum, p) => sum + p.request_count, 1)
      )
    : null

  const totalRequests = data?.providers.reduce((sum, p) => sum + p.request_count, 0) ?? null

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">AI Observability</h1>
          <p className="text-sm text-muted-foreground mt-1">
            Token usage, cost, and budget tracking per model and provider
          </p>
        </div>

        <Select value={window} onValueChange={(v) => setWindow((v ?? "24h") as TimeWindow)}>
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
      </div>

      {/* Metric cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {isLoading ? (
          <>
            <MetricCardSkeleton />
            <MetricCardSkeleton />
            <MetricCardSkeleton />
            <MetricCardSkeleton />
          </>
        ) : (
          <>
            <MetricCard
              title="Total Requests"
              value={totalRequests != null ? totalRequests.toLocaleString() : "--"}
              icon={Cpu}
              description="AI requests this window"
            />
            <MetricCard
              title="Total Tokens"
              value={
                data?.total_tokens != null
                  ? data.total_tokens >= 1_000_000
                    ? `${(data.total_tokens / 1_000_000).toFixed(1)}M`
                    : data.total_tokens >= 1_000
                    ? `${(data.total_tokens / 1_000).toFixed(1)}K`
                    : String(data.total_tokens)
                  : "--"
              }
              icon={Zap}
              description="Input + output tokens"
            />
            <MetricCard
              title="Total Cost"
              value={data?.total_cost_usd != null ? `$${data.total_cost_usd.toFixed(2)}` : "--"}
              icon={Coins}
              description="Across all providers"
            />
            <MetricCard
              title="Avg Latency"
              value={avgLatencyMs != null ? `${avgLatencyMs}ms` : "--"}
              icon={Timer}
              description="Weighted by request count"
            />
          </>
        )}
      </div>

      {/* Charts */}
      {isLoading ? (
        <ChartsSkeleton />
      ) : data ? (
        <AIObsCharts data={data} />
      ) : (
        <div className="rounded-xl border bg-card p-12 text-center">
          <p className="text-sm text-muted-foreground">
            No AI metrics available. Data appears when AI Gateway routes receive traffic.
          </p>
        </div>
      )}
    </div>
  )
}
