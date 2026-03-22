"use client"

import { Activity, TrendingUp, AlertTriangle, Calendar } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { MetricCard } from "@/components/ui/metric-card"
import { BarChart } from "@/components/ui/charts"
import type {
  BillingUsage,
  BillingSubscription,
  BudgetAlert,
} from "@/lib/api/types"

interface UsageSectionProps {
  usage: BillingUsage
  subscription: BillingSubscription
  alerts: BudgetAlert[]
}

function progressColor(pct: number): string {
  if (pct >= 80) return "bg-red-500"
  if (pct >= 60) return "bg-amber-500"
  return "bg-emerald-500"
}

function thresholdVariant(
  threshold: number
): "warning" | "error" | "destructive" {
  if (threshold >= 100) return "destructive"
  if (threshold >= 90) return "error"
  return "warning"
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  })
}

export function UsageSection({
  usage,
  subscription,
  alerts,
}: UsageSectionProps) {
  const usagePct =
    usage.plan_limit > 0
      ? Math.min(100, (usage.current_usage / usage.plan_limit) * 100)
      : 0

  const chartData = usage.daily_breakdown.map((d) => {
    const date = new Date(d.date)
    return {
      day: `${date.getMonth() + 1}/${date.getDate()}`,
      requests: d.requests,
      errors: d.errors,
    }
  })

  return (
    <div className="space-y-6">
      {/* Period */}
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <Calendar className="size-4" />
        <span>
          Billing period: {formatDate(subscription.current_period_start)} -{" "}
          {formatDate(subscription.current_period_end)}
        </span>
      </div>

      {/* Usage progress */}
      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="text-sm font-medium">
            Request Usage
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex items-end justify-between">
            <div>
              <span className="text-2xl font-bold">
                {usage.current_usage.toLocaleString()}
              </span>
              <span className="text-sm text-muted-foreground ml-1">
                / {usage.plan_limit.toLocaleString()} requests
              </span>
            </div>
            <span className="text-sm font-medium tabular-nums">
              {usagePct.toFixed(1)}%
            </span>
          </div>
          <div className="h-3 w-full rounded-full bg-muted overflow-hidden">
            <div
              className={`h-full rounded-full transition-all ${progressColor(usagePct)}`}
              style={{ width: `${usagePct}%` }}
            />
          </div>
        </CardContent>
      </Card>

      {/* Metrics row */}
      <div className="grid gap-4 grid-cols-1 sm:grid-cols-3">
        <MetricCard
          title="Daily Average"
          value={`${Math.round(usage.forecast.daily_rate).toLocaleString()}`}
          icon={Activity}
          description="requests/day"
        />
        <MetricCard
          title="Est. Month End"
          value={usage.forecast.estimated_total.toLocaleString()}
          icon={TrendingUp}
          description={`${usage.forecast.days_remaining} days remaining`}
        />
        <MetricCard
          title="Budget Status"
          value={
            usage.forecast.will_exceed_limit ? "Over limit" : "On track"
          }
          icon={AlertTriangle}
          description={
            usage.forecast.will_exceed_limit
              ? "Projected to exceed plan limit"
              : "Usage within plan allowance"
          }
        />
      </div>

      {/* Forecast warning */}
      {usage.forecast.will_exceed_limit && (
        <Card className="border-amber-500/50 bg-amber-500/5">
          <CardContent className="flex items-start gap-3 py-3">
            <AlertTriangle className="size-5 text-amber-500 shrink-0 mt-0.5" />
            <div className="text-sm">
              <p className="font-medium text-foreground">
                Usage forecast exceeds plan limit
              </p>
              <p className="text-muted-foreground mt-0.5">
                At your current rate of{" "}
                {Math.round(usage.forecast.daily_rate).toLocaleString()}{" "}
                requests/day, you are projected to reach{" "}
                {usage.forecast.estimated_total.toLocaleString()} requests by
                end of period. Consider upgrading your plan to avoid
                throttling.
              </p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Daily usage chart */}
      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="text-sm font-medium">
            Daily Usage (Last 30 Days)
          </CardTitle>
        </CardHeader>
        <CardContent>
          <BarChart
            data={chartData}
            dataKeys={["requests", "errors"]}
            xAxisKey="day"
            height={220}
            labels={{ requests: "Requests", errors: "Errors" }}
          />
        </CardContent>
      </Card>

      {/* Budget alerts */}
      {alerts.length > 0 && (
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium">
              Budget Alerts
            </CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="space-y-2">
              {alerts.map((alert) => (
                <li
                  key={alert.id}
                  className="flex items-center justify-between rounded-md border border-border p-3"
                >
                  <div className="flex items-center gap-3">
                    <Badge variant={thresholdVariant(alert.threshold)}>
                      {alert.threshold}%
                    </Badge>
                    <span className="text-sm text-foreground">
                      Usage reached {alert.threshold}% of plan limit
                    </span>
                  </div>
                  {alert.notified_at && (
                    <span className="text-xs text-muted-foreground">
                      {formatDate(alert.notified_at)}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
