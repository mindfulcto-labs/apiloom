"use client"

import dynamic from "next/dynamic"
import type { WidgetType, WidgetConfig } from "@/lib/api/obs-types"
import type { ComponentType } from "react"

// ---------------------------------------------------------------------------
// Widget registry
// ---------------------------------------------------------------------------

export interface WidgetMeta {
  label: string
  description: string
  defaultConfig: Omit<WidgetConfig, "id" | "col" | "row">
  Component: ComponentType<{ config: WidgetConfig }>
}

const MetricCardWidget = dynamic(() => import("./widgets/metric-card-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})
const LineChartWidget = dynamic(() => import("./widgets/line-chart-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})
const BarChartWidget = dynamic(() => import("./widgets/bar-chart-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})
const HeatmapWidget = dynamic(() => import("./widgets/heatmap-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})
const AlertListWidget = dynamic(() => import("./widgets/alert-list-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})
const AICostWidget = dynamic(() => import("./widgets/ai-cost-widget"), {
  loading: () => <div className="h-full animate-pulse rounded bg-muted/50" />,
})

export const WIDGET_REGISTRY: Record<WidgetType, WidgetMeta> = {
  metric_card: {
    label: "Metric Card",
    description: "Single numeric KPI with trend indicator",
    defaultConfig: { type: "metric_card", title: "Requests/s", metric: "rps", window: "1h", w: 3, h: 1 },
    Component: MetricCardWidget,
  },
  line_chart: {
    label: "Line Chart",
    description: "P99 latency trend over time",
    defaultConfig: { type: "line_chart", title: "Latency P99", group_by: "route", window: "1h", w: 6, h: 2 },
    Component: LineChartWidget,
  },
  bar_chart: {
    label: "Bar Chart",
    description: "Top N routes / consumers by request volume",
    defaultConfig: { type: "bar_chart", title: "Top Routes", group_by: "route", window: "1h", w: 6, h: 2 },
    Component: BarChartWidget,
  },
  heatmap: {
    label: "Latency Heatmap",
    description: "Route × time grid colored by P95 latency",
    defaultConfig: { type: "heatmap", title: "Latency Heatmap", window: "1h", w: 6, h: 2 },
    Component: HeatmapWidget,
  },
  alert_list: {
    label: "Active Alerts",
    description: "List of currently firing alert rules",
    defaultConfig: { type: "alert_list", title: "Active Alerts", w: 4, h: 2 },
    Component: AlertListWidget,
  },
  ai_cost: {
    label: "AI Cost",
    description: "LLM provider cost breakdown (donut + top models)",
    defaultConfig: { type: "ai_cost", title: "AI Cost (24 h)", window: "24h", w: 4, h: 2 },
    Component: AICostWidget,
  },
}

export const ALL_WIDGET_TYPES = Object.keys(WIDGET_REGISTRY) as WidgetType[]
