"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import {
  Zap,
  Timer,
  AlertTriangle,
  Users,
  Pause,
  Play,
} from "lucide-react"

import { useObsStream, useObsMetrics } from "@/lib/api/obs-hooks"
import { MetricCard } from "@/components/ui/metric-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { useTopRoutes } from "@/lib/api/hooks"
import type { GroupBy, TimeWindow } from "@/lib/api/obs-types"

// Lazy-load chart and drill-down panel to keep Recharts out of initial bundle
const TrafficCharts = dynamic(() => import("./traffic-charts"), {
  loading: () => <ChartSkeleton />,
})
const DrillDownPanel = dynamic(() => import("./drill-down-panel"), {
  ssr: false,
})

// ---------------------------------------------------------------------------
// Skeleton components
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

function ChartSkeleton() {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <div className="rounded-xl border border-border p-4 space-y-3">
        <div className="h-4 w-32 animate-pulse rounded bg-muted" />
        <div className="h-[300px] animate-pulse rounded-lg bg-muted/50" />
      </div>
      <div className="rounded-xl border border-border p-4 space-y-3">
        <div className="h-4 w-28 animate-pulse rounded bg-muted" />
        <div className="h-[300px] animate-pulse rounded-lg bg-muted/50" />
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// GroupBy options
// ---------------------------------------------------------------------------

const GROUP_BY_OPTIONS: { value: GroupBy; label: string }[] = [
  { value: "route", label: "Route" },
  { value: "consumer", label: "Consumer" },
  { value: "method", label: "Method" },
  { value: "status_code", label: "Status Code" },
]

const WINDOW_OPTIONS: { value: TimeWindow; label: string }[] = [
  { value: "5m", label: "Last 5m" },
  { value: "1h", label: "Last 1h" },
  { value: "24h", label: "Last 24h" },
  { value: "7d", label: "Last 7d" },
]

// ---------------------------------------------------------------------------
// Traffic Page
// ---------------------------------------------------------------------------

export default function TrafficPage() {
  const [paused, setPaused] = React.useState(false)
  const [groupBy, setGroupBy] = React.useState<GroupBy>("route")
  const [window, setWindow] = React.useState<TimeWindow>("5m")
  const [drillDownTarget, setDrillDownTarget] = React.useState<string | null>(null)

  const { payload: metrics, isLive } = useObsStream({ enabled: !paused })
  const { data: metricsData } = useObsMetrics(groupBy, window)
  const { data: topRoutes } = useTopRoutes()

  // Convert SSE history for legacy latency chart
  const [history, setHistory] = React.useState<
    Array<{ time: string; latency_p99: number; latency_p95: number; latency_p50: number; rps: number; errors: number }>
  >([])

  React.useEffect(() => {
    if (!metrics) return
    const point = {
      time: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" }),
      latency_p99: metrics.p99_ms,
      latency_p95: metrics.p95_ms,
      latency_p50: metrics.p50_ms,
      rps: metrics.rps,
      errors: Math.round(metrics.rps * (metrics.error_rate / 100)),
    }
    setHistory((prev) => {
      const next = [...prev, point]
      return next.length > 120 ? next.slice(-120) : next
    })
  }, [metrics])

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold tracking-tight">Traffic</h1>
          <Badge variant={isLive ? "success" : "secondary"}>
            <span
              className={
                isLive
                  ? "mr-1.5 inline-block h-2 w-2 rounded-full bg-[#22C55E] animate-pulse"
                  : "mr-1.5 inline-block h-2 w-2 rounded-full bg-muted-foreground"
              }
            />
            {isLive ? "Live" : "Reconnecting"}
          </Badge>
        </div>
        <div className="flex items-center gap-3">
          {/* GroupBy selector */}
          <Select value={groupBy} onValueChange={(v) => setGroupBy(v as GroupBy)}>
            <SelectTrigger className="w-[140px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {GROUP_BY_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          {/* Window selector */}
          <Select value={window} onValueChange={(v) => setWindow(v as TimeWindow)}>
            <SelectTrigger className="w-[120px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {WINDOW_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          <Button
            variant="outline"
            size="sm"
            onClick={() => setPaused((p) => !p)}
          >
            {paused ? (
              <>
                <Play className="mr-2 h-4 w-4" />
                Resume
              </>
            ) : (
              <>
                <Pause className="mr-2 h-4 w-4" />
                Pause
              </>
            )}
          </Button>
        </div>
      </div>

      {/* Top row -- metric cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <MetricCard
          title="Requests / sec"
          value={metrics?.rps ?? "--"}
          icon={Zap}
          description="Current RPS"
        />
        <MetricCard
          title="P50 Latency"
          value={metrics ? `${metrics.p50_ms}ms` : "--"}
          icon={Timer}
          description="Median response time"
        />
        <MetricCard
          title="P99 Latency"
          value={metrics ? `${metrics.p99_ms}ms` : "--"}
          icon={Timer}
          description="99th percentile"
        />
        <MetricCard
          title="Error Rate"
          value={metrics ? `${metrics.error_rate}%` : "--"}
          icon={AlertTriangle}
          description="5xx responses"
        />
        <MetricCard
          title="Active Connections"
          value={metrics?.active_connections ?? "--"}
          icon={Users}
          description="Current active"
        />
      </div>

      {/* Charts (lazy-loaded with Recharts) */}
      <TrafficCharts
        chartData={history}
        series={metricsData?.data}
        groupBy={groupBy}
        onDrillDown={(label) => setDrillDownTarget(label)}
      />

      {/* Top Routes table */}
      <Card>
        <CardHeader>
          <CardTitle>Top Routes</CardTitle>
        </CardHeader>
        <CardContent>
          {!topRoutes || topRoutes.length === 0 ? (
            <div className="flex h-24 items-center justify-center text-sm text-muted-foreground">
              No route traffic data available yet. Data appears when requests flow through your routes.
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Route</TableHead>
                  <TableHead className="text-right">Requests</TableHead>
                  <TableHead className="text-right">Avg Latency</TableHead>
                  <TableHead className="text-right">Errors</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {topRoutes.map((row) => (
                  <TableRow key={row.route_id}>
                    <TableCell className="font-mono text-sm">
                      {row.route_name}
                    </TableCell>
                    <TableCell className="text-right">
                      {row.request_count.toLocaleString()}
                    </TableCell>
                    <TableCell className="text-right">{row.avg_latency_ms}ms</TableCell>
                    <TableCell className="text-right">{row.error_count}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Drill-down panel (sliding overlay) */}
      {drillDownTarget && (
        <>
          <div
            className="fixed inset-0 z-40 bg-black/20"
            onClick={() => setDrillDownTarget(null)}
          />
          <DrillDownPanel
            target={drillDownTarget}
            groupBy={groupBy}
            window={window}
            onClose={() => setDrillDownTarget(null)}
          />
        </>
      )}
    </div>
  )
}
