"use client"

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { BarChart } from "@/components/ui/charts"
import { useBillingUsage } from "@/lib/api/hooks"

// ---------------------------------------------------------------------------
// Cost Breakdown Section
// ---------------------------------------------------------------------------

export default function CostBreakdownSection() {
  const { data, isLoading } = useBillingUsage()

  const dailyChartData = (data?.daily_breakdown ?? []).slice(-14).map((d) => ({
    name: new Date(d.date).toLocaleDateString([], { month: "short", day: "numeric" }),
    requests: d.requests,
    errors: d.errors,
  }))

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Usage by Day</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="animate-pulse rounded-lg bg-muted h-[250px]" />
          ) : dailyChartData.length === 0 ? (
            <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
              No usage data available yet. Data appears when AI requests are processed.
            </div>
          ) : (
            <BarChart
              data={dailyChartData}
              dataKeys={["requests"]}
              xAxisKey="name"
              height={250}
              labels={{ requests: "Requests" }}
            />
          )}
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Errors by Day</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="animate-pulse rounded-lg bg-muted h-[250px]" />
          ) : dailyChartData.length === 0 ? (
            <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
              No error data available yet.
            </div>
          ) : (
            <BarChart
              data={dailyChartData}
              dataKeys={["errors"]}
              xAxisKey="name"
              height={250}
              labels={{ errors: "Errors" }}
            />
          )}
        </CardContent>
      </Card>
    </div>
  )
}
