"use client"

import { useState } from "react"
import {
  ResponsiveContainer,
  BarChart as ReBarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  AreaChart,
  Area,
  Legend,
} from "recharts"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { MetricSeries } from "@/lib/api/obs-types"

// ---------------------------------------------------------------------------
// Legacy chart props (kept for backward compat with page.tsx time-series history)
// ---------------------------------------------------------------------------

interface ChartDataPoint {
  time: string
  rps?: number
  errors?: number
  latency_p99?: number
  [key: string]: unknown
}

// ---------------------------------------------------------------------------
// GroupedBarChart — one bar per series label showing request/error counts
// ---------------------------------------------------------------------------

interface GroupedBarChartProps {
  series: MetricSeries[]
  onDrillDown?: (label: string) => void
  loading?: boolean
}

export function GroupedBarChart({ series, onDrillDown, loading }: GroupedBarChartProps) {
  if (loading) {
    return (
      <div className="flex h-[300px] items-center justify-center text-sm text-muted-foreground">
        Loading...
      </div>
    )
  }

  if (!series || series.length === 0) {
    return (
      <div className="flex h-[300px] items-center justify-center text-sm text-muted-foreground">
        No data for this time window
      </div>
    )
  }

  // Aggregate each series label into a single bar (sum all points)
  const data = series.map((s) => ({
    label: s.label,
    requests: s.points.reduce((sum, p) => sum + p.requests, 0),
    errors: s.points.reduce((sum, p) => sum + p.errors, 0),
  }))

  return (
    <ResponsiveContainer width="100%" height={300}>
      <ReBarChart
        data={data}
        onClick={(chartData) => {
          if (onDrillDown && chartData?.activeLabel) {
            onDrillDown(chartData.activeLabel)
          }
        }}
      >
        <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
        <XAxis
          dataKey="label"
          className="text-xs fill-muted-foreground"
          tick={{ fontSize: 11 }}
          tickFormatter={(v: string) => v.length > 20 ? v.slice(0, 20) + "…" : v}
        />
        <YAxis className="text-xs fill-muted-foreground" />
        <Tooltip
          contentStyle={{
            background: "hsl(var(--card))",
            border: "1px solid hsl(var(--border))",
            borderRadius: "8px",
            fontSize: 12,
          }}
        />
        <Legend />
        <Bar dataKey="requests" name="Requests" fill="hsl(var(--primary))" radius={[4, 4, 0, 0]} />
        <Bar dataKey="errors" name="Errors" fill="hsl(var(--destructive))" radius={[4, 4, 0, 0]} />
      </ReBarChart>
    </ResponsiveContainer>
  )
}

// ---------------------------------------------------------------------------
// LatencyLineChart — p50/p95/p99 area chart over time (from SSE history)
// ---------------------------------------------------------------------------

interface LatencyLineChartProps {
  data: ChartDataPoint[]
}

export function LatencyLineChart({ data }: LatencyLineChartProps) {
  if (data.length === 0) {
    return (
      <div className="flex h-[300px] items-center justify-center text-sm text-muted-foreground">
        Waiting for data...
      </div>
    )
  }

  return (
    <ResponsiveContainer width="100%" height={300}>
      <AreaChart data={data}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
        <XAxis dataKey="time" className="text-xs fill-muted-foreground" tick={{ fontSize: 10 }} />
        <YAxis className="text-xs fill-muted-foreground" />
        <Tooltip
          contentStyle={{
            background: "hsl(var(--card))",
            border: "1px solid hsl(var(--border))",
            borderRadius: "8px",
            fontSize: 12,
          }}
          formatter={(value: number) => [`${value}ms`, ""]}
        />
        <Legend />
        <Area
          type="monotone"
          dataKey="latency_p99"
          name="P99"
          stroke="hsl(var(--destructive))"
          fill="hsl(var(--destructive) / 0.1)"
          strokeWidth={2}
        />
        <Area
          type="monotone"
          dataKey="latency_p95"
          name="P95"
          stroke="hsl(38, 92%, 50%)"
          fill="hsl(38, 92%, 50% / 0.1)"
          strokeWidth={2}
        />
        <Area
          type="monotone"
          dataKey="latency_p50"
          name="P50"
          stroke="hsl(142, 70%, 45%)"
          fill="hsl(142, 70%, 45% / 0.1)"
          strokeWidth={2}
        />
      </AreaChart>
    </ResponsiveContainer>
  )
}

// ---------------------------------------------------------------------------
// TrafficCharts — default export wrapping both charts
// ---------------------------------------------------------------------------

interface TrafficChartsProps {
  chartData: ChartDataPoint[]
  series?: MetricSeries[]
  groupBy?: string
  onDrillDown?: (label: string) => void
}

export default function TrafficCharts({
  chartData,
  series,
  groupBy,
  onDrillDown,
}: TrafficChartsProps) {
  return (
    <div className="space-y-4">
      {/* Latency percentile chart from SSE history */}
      <Card>
        <CardHeader>
          <CardTitle>Latency Percentiles (Live)</CardTitle>
        </CardHeader>
        <CardContent>
          <LatencyLineChart data={chartData} />
        </CardContent>
      </Card>

      {/* Grouped bar chart from historical metrics API */}
      {series && series.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>
              Requests by {groupBy
                ? groupBy.charAt(0).toUpperCase() + groupBy.slice(1).replace("_", " ")
                : "Dimension"}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <GroupedBarChart series={series} onDrillDown={onDrillDown} />
          </CardContent>
        </Card>
      )}
    </div>
  )
}
