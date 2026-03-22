"use client"

import { useState, useCallback } from "react"
import Link from "next/link"
import { BarChart3, RefreshCw, Activity, AlertCircle, Clock } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { MetricCard } from "@/components/ui/metric-card"
import { BarChart } from "@/components/ui/charts"
import { useClientStore } from "@/lib/api/mock-catalog"
import type { UsageSummary } from "@/lib/api/types"

type Period = 7 | 30

export default function UsagePage() {
  const subscriptions = useClientStore((s) => s.subscriptions)
  const getUsageData = useClientStore((s) => s.getUsageData)
  const getDailyUsage = useClientStore((s) => s.getDailyUsage)

  const [period, setPeriod] = useState<Period>(7)
  const [usageData, setUsageData] = useState<UsageSummary[]>(() =>
    getUsageData()
  )
  const [refreshKey, setRefreshKey] = useState(0)

  const hasSubscriptions = subscriptions.some((s) => s.status === "active")

  const handleRefresh = useCallback(() => {
    setUsageData(getUsageData())
    setRefreshKey((k) => k + 1)
  }, [getUsageData])

  // Aggregated metrics
  const totalRequests = usageData.reduce((a, u) => a + u.total_requests, 0)
  const totalErrors = usageData.reduce((a, u) => a + u.error_count, 0)
  const avgLatency =
    usageData.length > 0
      ? Math.round(
          usageData.reduce((a, u) => a + u.avg_latency_ms, 0) /
            usageData.length
        )
      : 0

  if (!hasSubscriptions) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Usage
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Monitor your API consumption
          </p>
        </div>
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <BarChart3 className="size-10 text-muted-foreground" />
            <div className="text-center space-y-1">
              <p className="text-sm font-medium text-foreground">
                No usage data yet
              </p>
              <p className="text-sm text-muted-foreground">
                Subscribe to an API to start tracking usage.
              </p>
            </div>
            <Link href="/catalog">
              <Button>Browse API Catalog</Button>
            </Link>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Usage
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Monitor your API consumption
          </p>
        </div>
        <div className="flex items-center gap-2">
          {/* Period toggle */}
          <div className="flex rounded-lg border border-border">
            <button
              onClick={() => setPeriod(7)}
              className={`px-3 py-1 text-xs font-medium rounded-l-lg transition-colors ${
                period === 7
                  ? "bg-primary text-primary-foreground"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              Last 7 days
            </button>
            <button
              onClick={() => setPeriod(30)}
              className={`px-3 py-1 text-xs font-medium rounded-r-lg transition-colors ${
                period === 30
                  ? "bg-primary text-primary-foreground"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              Last 30 days
            </button>
          </div>
          <Button size="sm" variant="outline" onClick={handleRefresh}>
            <RefreshCw className="size-3.5 mr-1" />
            Refresh
          </Button>
        </div>
      </div>

      {/* Summary metrics */}
      <div className="grid gap-4 grid-cols-1 sm:grid-cols-3">
        <MetricCard
          title="Total Requests"
          value={totalRequests.toLocaleString()}
          icon={Activity}
          description={`Last ${period} days`}
        />
        <MetricCard
          title="Total Errors"
          value={totalErrors.toLocaleString()}
          icon={AlertCircle}
          description={
            totalRequests > 0
              ? `${((totalErrors / totalRequests) * 100).toFixed(1)}% error rate`
              : "0% error rate"
          }
        />
        <MetricCard
          title="Avg Latency"
          value={`${avgLatency}ms`}
          icon={Clock}
          description={`Across ${usageData.length} API${usageData.length !== 1 ? "s" : ""}`}
        />
      </div>

      {/* Per-API cards */}
      <div className="grid gap-4 grid-cols-1 lg:grid-cols-2">
        {usageData.map((usage) => {
          const errorRate =
            usage.total_requests > 0
              ? (usage.error_count / usage.total_requests) * 100
              : 0
          const errorColor =
            errorRate < 2
              ? "text-emerald-500"
              : errorRate < 5
                ? "text-amber-500"
                : "text-red-500"

          const dailyData = getDailyUsage(usage.api_id, period)

          return (
            <Card key={`${usage.api_id}-${refreshKey}`}>
              <CardHeader className="pb-2">
                <div className="flex items-center justify-between">
                  <CardTitle className="text-sm font-medium">
                    {usage.api_name}
                  </CardTitle>
                  <Badge variant="success">Active</Badge>
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                {/* Inline metrics */}
                <div className="grid grid-cols-3 gap-3 text-sm">
                  <div>
                    <p className="text-muted-foreground text-xs">Requests</p>
                    <p className="font-semibold">
                      {usage.total_requests.toLocaleString()}
                    </p>
                  </div>
                  <div>
                    <p className="text-muted-foreground text-xs">Errors</p>
                    <p className="font-semibold">
                      {usage.error_count.toLocaleString()}
                    </p>
                  </div>
                  <div>
                    <p className="text-muted-foreground text-xs">Avg Latency</p>
                    <p className="font-semibold">{usage.avg_latency_ms}ms</p>
                  </div>
                </div>

                {/* Error rate */}
                <div className="flex items-center gap-2">
                  <span className="text-xs text-muted-foreground">
                    Error rate:
                  </span>
                  <span className={`text-xs font-medium ${errorColor}`}>
                    {errorRate.toFixed(1)}%
                  </span>
                </div>

                {/* Bar chart */}
                <BarChart
                  data={dailyData}
                  dataKeys={["requests"]}
                  xAxisKey="day"
                  height={140}
                  labels={{ requests: "Requests" }}
                />
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
