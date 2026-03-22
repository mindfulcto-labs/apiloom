"use client"

import * as React from "react"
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
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart, BarChart } from "@/components/ui/charts"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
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
// Mock top routes data (TODO: connect to real metrics aggregation)
// ---------------------------------------------------------------------------

const MOCK_TOP_ROUTES = [
  { route: "/api/v1/users", rps: 420, avg_latency: 14, error_rate: 0.3, status: "healthy" as const },
  { route: "/api/v1/orders", rps: 310, avg_latency: 28, error_rate: 1.1, status: "healthy" as const },
  { route: "/api/v1/products", rps: 280, avg_latency: 18, error_rate: 0.5, status: "healthy" as const },
  { route: "/api/v1/auth/token", rps: 195, avg_latency: 45, error_rate: 2.3, status: "degraded" as const },
  { route: "/api/v1/search", rps: 175, avg_latency: 92, error_rate: 0.8, status: "healthy" as const },
  { route: "/api/v1/notifications", rps: 120, avg_latency: 22, error_rate: 0.2, status: "healthy" as const },
  { route: "/api/v1/analytics", rps: 85, avg_latency: 156, error_rate: 3.5, status: "degraded" as const },
  { route: "/api/v1/payments", rps: 72, avg_latency: 67, error_rate: 0.9, status: "healthy" as const },
  { route: "/api/v1/webhooks", rps: 45, avg_latency: 34, error_rate: 1.8, status: "healthy" as const },
  { route: "/api/v1/files/upload", rps: 28, avg_latency: 230, error_rate: 4.2, status: "degraded" as const },
]

// ---------------------------------------------------------------------------
// Traffic Page
// ---------------------------------------------------------------------------

export default function TrafficPage() {
  const [paused, setPaused] = React.useState(false)
  const [timeRange, setTimeRange] = React.useState<TimeRange>("5m")

  const { metrics, history, isLive } = useTrafficStream({ enabled: !paused })

  // Filter history by time range and format timestamps for charts
  const chartData = React.useMemo(() => {
    const filtered = filterByTimeRange(history, timeRange)
    return filtered.map((p) => ({
      ...p,
      time: formatTime(p.timestamp),
    }))
  }, [history, timeRange])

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

      {/* Top row — metric cards */}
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

      {/* Main chart — RPS + error rate over time */}
      <Card>
        <CardHeader>
          <CardTitle>Requests per Second</CardTitle>
        </CardHeader>
        <CardContent>
          {chartData.length === 0 ? (
            <div className="flex h-[350px] items-center justify-center text-muted-foreground">
              Waiting for data...
            </div>
          ) : (
            <LineChart
              data={chartData}
              dataKeys={["rps", "errors"]}
              xAxisKey="time"
              height={350}
              labels={{ rps: "RPS", errors: "Errors" }}
            />
          )}
        </CardContent>
      </Card>

      {/* Secondary charts row */}
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>P99 Latency (ms)</CardTitle>
          </CardHeader>
          <CardContent>
            {chartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-muted-foreground">
                Waiting for data...
              </div>
            ) : (
              <LineChart
                data={chartData}
                dataKeys={["latency_p99"]}
                xAxisKey="time"
                height={250}
                labels={{ latency_p99: "P99 Latency" }}
              />
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>Errors over Time</CardTitle>
          </CardHeader>
          <CardContent>
            {chartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-muted-foreground">
                Waiting for data...
              </div>
            ) : (
              <BarChart
                data={chartData}
                dataKeys={["errors"]}
                xAxisKey="time"
                height={250}
                labels={{ errors: "Errors" }}
              />
            )}
          </CardContent>
        </Card>
      </div>

      {/* Top Routes table */}
      <Card>
        <CardHeader>
          <CardTitle>Top Routes</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Route</TableHead>
                <TableHead className="text-right">RPS</TableHead>
                <TableHead className="text-right">Avg Latency</TableHead>
                <TableHead className="text-right">Error Rate</TableHead>
                <TableHead>Status</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {MOCK_TOP_ROUTES.map((row) => (
                <TableRow key={row.route}>
                  <TableCell className="font-mono text-sm">
                    {row.route}
                  </TableCell>
                  <TableCell className="text-right">{row.rps}</TableCell>
                  <TableCell className="text-right">{row.avg_latency}ms</TableCell>
                  <TableCell className="text-right">{row.error_rate}%</TableCell>
                  <TableCell>
                    <Badge
                      variant={row.status === "healthy" ? "success" : "warning"}
                    >
                      {row.status}
                    </Badge>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}
