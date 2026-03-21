"use client"

import * as React from "react"
import {
  LineChart as RechartsLineChart,
  BarChart as RechartsBarChart,
  Line,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
} from "recharts"

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"

// ---------------------------------------------------------------------------
// Color palette for multi-series charts
// ---------------------------------------------------------------------------

export const CHART_COLORS = [
  "var(--chart-1)", // primary blue
  "var(--chart-2)", // success green
  "var(--chart-3)", // warning amber
  "var(--chart-4)", // purple
  "var(--chart-5)", // destructive red
  "var(--primary)",  // fallback primary
] as const

// ---------------------------------------------------------------------------
// Shared props
// ---------------------------------------------------------------------------

interface BaseChartProps {
  data: Record<string, unknown>[]
  dataKeys: string[]
  xAxisKey: string
  height?: number
  className?: string
  /** Labels for each data key. Falls back to the key itself. */
  labels?: Record<string, string>
}

function buildConfig(
  dataKeys: string[],
  labels?: Record<string, string>
): ChartConfig {
  const config: ChartConfig = {}
  dataKeys.forEach((key, i) => {
    config[key] = {
      label: labels?.[key] ?? key,
      color: CHART_COLORS[i % CHART_COLORS.length],
    }
  })
  return config
}

// ---------------------------------------------------------------------------
// LineChart
// ---------------------------------------------------------------------------

function LineChart({
  data,
  dataKeys,
  xAxisKey,
  height = 300,
  className,
  labels,
}: BaseChartProps) {
  const config = React.useMemo(
    () => buildConfig(dataKeys, labels),
    [dataKeys, labels]
  )

  return (
    <ChartContainer config={config} className={className} style={{ height }}>
      <RechartsLineChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
        <XAxis
          dataKey={xAxisKey}
          tickLine={false}
          axisLine={false}
          className="text-muted-foreground"
          fontSize={12}
        />
        <YAxis
          tickLine={false}
          axisLine={false}
          className="text-muted-foreground"
          fontSize={12}
        />
        <ChartTooltip content={<ChartTooltipContent />} />
        {dataKeys.map((key, i) => (
          <Line
            key={key}
            type="monotone"
            dataKey={key}
            stroke={CHART_COLORS[i % CHART_COLORS.length]}
            strokeWidth={2}
            dot={false}
            activeDot={{ r: 4 }}
          />
        ))}
      </RechartsLineChart>
    </ChartContainer>
  )
}

// ---------------------------------------------------------------------------
// BarChart
// ---------------------------------------------------------------------------

function BarChart({
  data,
  dataKeys,
  xAxisKey,
  height = 300,
  className,
  labels,
}: BaseChartProps) {
  const config = React.useMemo(
    () => buildConfig(dataKeys, labels),
    [dataKeys, labels]
  )

  return (
    <ChartContainer config={config} className={className} style={{ height }}>
      <RechartsBarChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
        <XAxis
          dataKey={xAxisKey}
          tickLine={false}
          axisLine={false}
          className="text-muted-foreground"
          fontSize={12}
        />
        <YAxis
          tickLine={false}
          axisLine={false}
          className="text-muted-foreground"
          fontSize={12}
        />
        <ChartTooltip content={<ChartTooltipContent />} />
        {dataKeys.map((key, i) => (
          <Bar
            key={key}
            dataKey={key}
            fill={CHART_COLORS[i % CHART_COLORS.length]}
            radius={[4, 4, 0, 0]}
          />
        ))}
      </RechartsBarChart>
    </ChartContainer>
  )
}

export { LineChart, BarChart }
export type { BaseChartProps as ChartProps }
