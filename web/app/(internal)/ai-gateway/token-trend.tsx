"use client"

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { LineChart } from "@/components/ui/charts"
import { useTrafficMetrics } from "@/lib/api/hooks"

// ---------------------------------------------------------------------------
// Token Trend Section
// ---------------------------------------------------------------------------

export default function TokenTrendSection() {
  const { data, isLoading } = useTrafficMetrics({ period: "30d" })

  const chartData = (data?.time_series ?? []).map((point) => ({
    day: new Date(point.timestamp).toLocaleDateString([], { month: "short", day: "numeric" }),
    requests: point.requests,
    errors: point.errors,
  }))

  return (
    <Card>
      <CardHeader>
        <CardTitle>Token Usage Trend (30 days)</CardTitle>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="animate-pulse rounded-lg bg-muted h-[300px]" />
        ) : chartData.length === 0 ? (
          <div className="flex h-[300px] items-center justify-center text-sm text-muted-foreground">
            No token usage data available yet. Data appears when AI requests flow through the gateway.
          </div>
        ) : (
          <LineChart
            data={chartData}
            dataKeys={["requests", "errors"]}
            xAxisKey="day"
            height={300}
            labels={{ requests: "Requests", errors: "Errors" }}
          />
        )}
      </CardContent>
    </Card>
  )
}
