"use client"

import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  Legend,
  PieChart,
  Pie,
  Cell,
  RadialBarChart,
  RadialBar,
  ResponsiveContainer,
} from "recharts"
import type { AIObsData } from "@/lib/api/obs-types"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatTokens(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`
  return String(n)
}

const PROVIDER_COLORS: Record<string, string> = {
  openai: "#3b82f6",
  anthropic: "#a855f7",
  google: "#22c55e",
  cohere: "#f97316",
}

function providerColor(provider: string): string {
  return PROVIDER_COLORS[provider.toLowerCase()] ?? "#6b7280"
}

function burnColor(utilization: number): string {
  if (utilization >= 0.8) return "#ef4444"
  if (utilization >= 0.6) return "#f59e0b"
  return "#22c55e"
}

// ---------------------------------------------------------------------------
// Token Usage by Model (horizontal stacked bar)
// ---------------------------------------------------------------------------

function TokenUsageChart({ data }: { data: AIObsData }) {
  const chartData = data.providers.map((p) => ({
    name: `${p.provider} / ${p.model}`,
    tokens_in: p.tokens_in,
    tokens_out: p.tokens_out,
  }))

  if (chartData.length === 0) {
    return (
      <div className="flex h-40 items-center justify-center text-sm text-muted-foreground">
        No token usage data
      </div>
    )
  }

  return (
    <ResponsiveContainer width="100%" height={Math.max(120, chartData.length * 44)}>
      <BarChart data={chartData} layout="vertical" margin={{ left: 8, right: 16 }}>
        <XAxis
          type="number"
          tick={{ fontSize: 10 }}
          tickFormatter={formatTokens}
          stroke="hsl(var(--muted-foreground))"
        />
        <YAxis
          type="category"
          dataKey="name"
          width={160}
          tick={{ fontSize: 10 }}
          stroke="hsl(var(--muted-foreground))"
        />
        <Tooltip
          formatter={(value: number, name: string) => [
            formatTokens(value),
            name === "tokens_in" ? "Tokens In" : "Tokens Out",
          ]}
          contentStyle={{
            background: "hsl(var(--card))",
            border: "1px solid hsl(var(--border))",
            borderRadius: "8px",
            fontSize: 12,
          }}
        />
        <Legend
          formatter={(value) => (value === "tokens_in" ? "Tokens In" : "Tokens Out")}
          wrapperStyle={{ fontSize: 12 }}
        />
        <Bar dataKey="tokens_in" stackId="a" fill="#3b82f6" radius={[4, 0, 0, 4]} />
        <Bar dataKey="tokens_out" stackId="a" fill="#a855f7" radius={[0, 4, 4, 0]} />
      </BarChart>
    </ResponsiveContainer>
  )
}

// ---------------------------------------------------------------------------
// Cost per Provider (donut)
// ---------------------------------------------------------------------------

function CostDonutChart({ data }: { data: AIObsData }) {
  // Aggregate cost by provider
  const byProvider = data.providers.reduce<Record<string, number>>((acc, p) => {
    acc[p.provider] = (acc[p.provider] ?? 0) + p.cost_usd
    return acc
  }, {})

  const chartData = Object.entries(byProvider).map(([provider, cost]) => ({
    name: provider,
    value: parseFloat(cost.toFixed(4)),
  }))

  if (chartData.length === 0) {
    return (
      <div className="flex h-40 items-center justify-center text-sm text-muted-foreground">
        No cost data
      </div>
    )
  }

  return (
    <div className="relative">
      <ResponsiveContainer width="100%" height={220}>
        <PieChart>
          <Pie
            data={chartData}
            cx="50%"
            cy="50%"
            innerRadius={60}
            outerRadius={90}
            dataKey="value"
            label={({ name, percent }) =>
              `${name} ${(percent * 100).toFixed(0)}%`
            }
            labelLine={false}
          >
            {chartData.map((entry) => (
              <Cell key={entry.name} fill={providerColor(entry.name)} />
            ))}
          </Pie>
          <Tooltip
            formatter={(value: number) => [`$${value.toFixed(4)}`, "Cost"]}
            contentStyle={{
              background: "hsl(var(--card))",
              border: "1px solid hsl(var(--border))",
              borderRadius: "8px",
              fontSize: 12,
            }}
          />
        </PieChart>
      </ResponsiveContainer>
      {/* Center label */}
      <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
        <div className="text-center">
          <div className="text-lg font-bold">${data.total_cost_usd.toFixed(2)}</div>
          <div className="text-[10px] text-muted-foreground">Total</div>
        </div>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Budget Burn Rate (radial bars)
// ---------------------------------------------------------------------------

function BudgetBurnChart({
  budgetUtilization,
}: {
  budgetUtilization: Record<string, number>
}) {
  const entries = Object.entries(budgetUtilization)

  if (entries.length === 0) {
    return (
      <div className="flex h-40 items-center justify-center text-sm text-muted-foreground">
        No budgets configured. Create token budgets in AI Gateway to track spend.
      </div>
    )
  }

  const chartData = entries.map(([consumerId, util]) => ({
    name: consumerId.slice(0, 8) + "…",
    value: parseFloat((util * 100).toFixed(1)),
    fill: burnColor(util),
  }))

  return (
    <div className="space-y-1">
      <ResponsiveContainer width="100%" height={Math.max(120, entries.length * 40)}>
        <RadialBarChart
          cx="50%"
          cy="50%"
          innerRadius="20%"
          outerRadius="80%"
          data={chartData}
          startAngle={90}
          endAngle={-270}
        >
          <RadialBar dataKey="value" background label={{ position: "insideStart", fill: "#fff", fontSize: 10 }}>
            {chartData.map((entry, i) => (
              <Cell key={i} fill={entry.fill} />
            ))}
          </RadialBar>
          <Tooltip
            formatter={(value: number) => [`${value}%`, "Budget used"]}
            contentStyle={{
              background: "hsl(var(--card))",
              border: "1px solid hsl(var(--border))",
              borderRadius: "8px",
              fontSize: 12,
            }}
          />
          <Legend wrapperStyle={{ fontSize: 11 }} />
        </RadialBarChart>
      </ResponsiveContainer>

      {/* Color legend */}
      <div className="flex justify-center gap-4 text-xs text-muted-foreground">
        <span className="flex items-center gap-1">
          <span className="inline-block h-2 w-2 rounded-full bg-green-500" /> Under 60%
        </span>
        <span className="flex items-center gap-1">
          <span className="inline-block h-2 w-2 rounded-full bg-amber-500" /> 60–80%
        </span>
        <span className="flex items-center gap-1">
          <span className="inline-block h-2 w-2 rounded-full bg-red-500" /> Over 80%
        </span>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Default export: all charts
// ---------------------------------------------------------------------------

interface AIObsChartsProps {
  data: AIObsData
}

export default function AIObsCharts({ data }: AIObsChartsProps) {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      {/* Token Usage by Model */}
      <div className="rounded-xl border bg-card p-4 space-y-3">
        <h2 className="text-sm font-semibold">Token Usage by Model</h2>
        <TokenUsageChart data={data} />
      </div>

      {/* Cost per Provider */}
      <div className="rounded-xl border bg-card p-4 space-y-3">
        <h2 className="text-sm font-semibold">Cost per Provider</h2>
        <CostDonutChart data={data} />
      </div>

      {/* Budget Burn Rate — full width */}
      <div className="lg:col-span-2 rounded-xl border bg-card p-4 space-y-3">
        <h2 className="text-sm font-semibold">Budget Burn Rate</h2>
        <BudgetBurnChart budgetUtilization={data.budget_utilization} />
      </div>
    </div>
  )
}
