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

import { useTrafficStream } from "@/lib/api/sse"
import type { TrafficPoint } from "@/lib/api/sse"
import { useTopRoutes } from "@/lib/api/hooks"
import { MetricCard } from "@/components/ui/metric-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

// Lazy-load chart section to keep Recharts out of the initial page bundle
const TrafficCharts = dynamic(() => import("./traffic-charts"), {
  loading: () => <ChartSkeleton />,
})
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

function TopRoutesSkeleton() {
  return (
    <Card>
      <CardHeader>
        <div className="h-5 w-24 animate-pulse rounded bg-muted" />
      </CardHeader>
      <CardContent className="space-y-3">
        {Array.from({ length: 5 }).map((_, i) => (
          <div key={i} className="flex items-center gap-4">
            <div className="h-4 w-40 animate-pulse rounded bg-muted" />
            <div className="ml-auto h-4 w-16 animate-pulse rounded bg-muted" />
            <div className="h-4 w-16 animate-pulse rounded bg-muted" />
            <div className="h-4 w-12 animate-pulse rounded bg-muted" />
          </div>
        ))}
      </CardContent>
    </Card>
  )
}

function TrafficPageSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="h-7 w-24 animate-pulse rounded bg-muted" />
          <div className="h-5 w-14 animate-pulse rounded-full bg-muted" />
        </div>
        <div className="flex items-center gap-3">
          <div className="h-9 w-28 animate-pulse rounded-md bg-muted" />
          <div className="h-9 w-24 animate-pulse rounded-md bg-muted" />
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        {Array.from({ length: 5 }).map((_, i) => (
          <MetricCardSkeleton key={i} />
        ))}
      </div>
      <ChartSkeleton />
      <TopRoutesSkeleton />
    </div>
  )
}

// ---------------------------------------------------------------------------
// Time range filtering
// ---------------------------------------------------------------------------

type TimeRange = "5m" | "15m" | "1h" | "24h"

const TIME_RANGE_OPTIONS: { value: TimeRange; label: string }[] = [
  { value: "5m", label: "Last 5m" },
  { value: "15m", label: "Last 15m" },
  { value: "1h", label: "Last 1h" },
  { value: "24h", label: "Last 24h" },
]

const TIME_RANGE_MS: Record<TimeRange, number> = {
  "5m": 5 * 60 * 1000,
  "15m": 15 * 60 * 1000,
  "1h": 60 * 60 * 1000,
  "24h": 24 * 60 * 60 * 1000,
}

function filterByTimeRange(
  points: TrafficPoint[],
  range: TimeRange
): TrafficPoint[] {
  const cutoff = Date.now() - TIME_RANGE_MS[range]
  return points.filter((p) => new Date(p.timestamp).getTime() >= cutoff)
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" })
}

// ---------------------------------------------------------------------------
// Traffic Page
// ---------------------------------------------------------------------------

export default function TrafficPage() {
  const [paused, setPaused] = React.useState(false)
  const [timeRange, setTimeRange] = React.useState<TimeRange>("5m")
  const [initialLoad, setInitialLoad] = React.useState(true)

  const { metrics, history, isLive } = useTrafficStream({ enabled: !paused })
  const { data: topRoutes, isLoading: topRoutesLoading } = useTopRoutes()

  // Clear initial loading state once we have first data
  React.useEffect(() => {
    if (metrics || history.length > 0) {
      setInitialLoad(false)
    }
  }, [metrics, history])

  // Filter history by time range and format timestamps for charts
  const chartData = React.useMemo(() => {
    const filtered = filterByTimeRange(history, timeRange)
    return filtered.map((p) => ({
      ...p,
      time: formatTime(p.timestamp),
    }))
  }, [history, timeRange])

  if (initialLoad && topRoutesLoading) {
    return <TrafficPageSkeleton />
  }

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
            {isLive ? "Live" : "Paused"}
          </Badge>
        </div>
        <div className="flex items-center gap-3">
          <Select value={timeRange} onValueChange={(v) => setTimeRange(v as TimeRange)}>
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {TIME_RANGE_OPTIONS.map((opt) => (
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
      <TrafficCharts chartData={chartData} />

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
    </div>
  )
}
