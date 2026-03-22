"use client"

import Link from "next/link"
import {
  Route,
  Users,
  Zap,
  AlertTriangle,
  ArrowRight,
  Activity,
  Lightbulb,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
} from "lucide-react"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart, BarChart } from "@/components/ui/charts"
import {
  useApiStatus,
  useTrafficMetrics,
  useTopRoutes,
  useAuditLog,
  useInsights,
  useDismissInsight,
} from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { FirstRunWizard } from "@/components/portal/first-run-wizard"
import { OnboardingChecklist } from "@/components/portal/onboarding-checklist"
import { InsightCard } from "@/components/insights/insight-card"
import type { Insight as InsightCardType } from "@/components/insights/insight-card"
import { Badge } from "@/components/ui/badge"

// ---------------------------------------------------------------------------
// Dashboard Page
// ---------------------------------------------------------------------------

export default function DashboardPage() {
  const { routeCount, consumerCount, backendCount, isLoading } = useApiStatus()
  const user = useAuthStore((s) => s.user)
  const orgName = user?.currentOrg?.name ?? "Apiloom"

  // Real API hooks
  const { data: trafficData, isLoading: trafficLoading, error: trafficError, refetch: refetchTraffic } = useTrafficMetrics({ period: "7d" })
  const { data: topRoutes, isLoading: topRoutesLoading } = useTopRoutes({ period: "7d" })
  const { data: auditData, isLoading: auditLoading } = useAuditLog({ limit: 5 })
  const { data: insightsData } = useInsights({ status: "active", limit: 3 })
  const dismissInsight = useDismissInsight()

  // Transform traffic time_series for charts
  const trafficChartData = (trafficData?.time_series ?? []).map((point) => ({
    day: new Date(point.timestamp).toLocaleDateString([], { weekday: "short" }),
    requests: point.requests,
    errors: point.errors,
  }))

  // Transform top routes for bar chart
  const topRoutesChartData = (topRoutes ?? []).slice(0, 5).map((r) => ({
    name: r.route_name,
    requests: r.request_count,
  }))

  // Transform audit entries for activity list
  const recentActivity = (auditData?.data ?? []).map((entry) => ({
    icon: Activity,
    text: `${entry.actor_email} ${entry.action} ${entry.resource_type} ${entry.resource_name}`,
    time: formatRelativeTime(entry.timestamp),
  }))

  // Map insights to InsightCard type (it has its own local interface)
  const insights: InsightCardType[] = (insightsData ?? []).map((i) => ({
    id: i.id,
    org_id: i.org_id,
    type: i.type,
    severity: i.severity,
    title: i.title,
    description: i.description,
    recommendation: i.recommendation,
    action_url: i.action_url ?? "",
    node_id: i.node_id ?? "",
    node_type: i.node_type ?? "",
    created_at: i.created_at,
  }))

  return (
    <div className="space-y-6">
      {/* First-run wizard (self-manages visibility) */}
      <FirstRunWizard />

      {/* Page header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground">{orgName} overview</p>
      </div>

      {/* Onboarding checklist (visible until dismissed or all complete) */}
      <OnboardingChecklist />

      {/* Top row -- 4 MetricCards (clickable drill-downs) */}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Link href="/routes" className="group">
          <MetricCard
            title="Total Routes"
            value={isLoading ? "..." : routeCount}
            icon={Route}
            description="active routes"
            className="transition-colors group-hover:border-primary/50"
          />
        </Link>
        <Link href="/consumers" className="group">
          <MetricCard
            title="Total Consumers"
            value={isLoading ? "..." : consumerCount}
            icon={Users}
            description="registered consumers"
            className="transition-colors group-hover:border-primary/50"
          />
        </Link>
        <Link href="/traffic" className="group">
          <MetricCard
            title="Requests / sec"
            value={trafficLoading ? "..." : (trafficData?.requests_per_second?.toLocaleString() ?? "--")}
            icon={Zap}
            description="current"
            className="transition-colors group-hover:border-primary/50"
          />
        </Link>
        <Link href="/logs?status=5xx" className="group">
          <MetricCard
            title="Error Rate"
            value={trafficLoading ? "..." : (trafficData ? `${trafficData.error_rate}%` : "--")}
            icon={AlertTriangle}
            description="current period"
            className="transition-colors group-hover:border-primary/50"
          />
        </Link>
      </div>

      {/* Insights -- proactive issue detection */}
      {insights.length > 0 ? (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Lightbulb className="h-4 w-4" />
              Insights
            </CardTitle>
            <CardDescription>
              Proactive issues detected across your gateway
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              {insights.slice(0, 3).map((insight) => (
                <InsightCard
                  key={insight.id}
                  insight={insight}
                  compact
                  onDismiss={(id) => {
                    dismissInsight.mutate(id)
                  }}
                />
              ))}
            </div>
            <div className="mt-3 border-t border-border pt-3">
              <Link
                href="/insights"
                className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
              >
                View all insights
                <ArrowRight className="h-3 w-3" />
              </Link>
            </div>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="flex items-center gap-3 p-4">
            <CheckCircle2 className="size-5 text-green-500" />
            <p className="text-sm text-muted-foreground">
              All clear -- no active insights detected.
            </p>
          </CardContent>
        </Card>
      )}

      {/* Middle row -- Charts */}
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Traffic (7d)</CardTitle>
            <CardDescription>Requests and errors over the past week</CardDescription>
          </CardHeader>
          <CardContent>
            {trafficError ? (
              <div className="flex flex-col items-center justify-center py-8">
                <AlertCircle className="mb-2 h-6 w-6 text-destructive" />
                <p className="text-sm text-muted-foreground mb-2">Failed to load traffic data</p>
                <Button variant="outline" size="sm" onClick={() => refetchTraffic()}>
                  <RefreshCw className="mr-2 h-3.5 w-3.5" />
                  Retry
                </Button>
              </div>
            ) : trafficChartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
                No traffic data available yet. Data appears when requests flow through your routes.
              </div>
            ) : (
              <LineChart
                data={trafficChartData}
                dataKeys={["requests", "errors"]}
                xAxisKey="day"
                height={250}
                labels={{ requests: "Requests", errors: "Errors" }}
              />
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Top Routes by Traffic</CardTitle>
            <CardDescription>Most active routes this week</CardDescription>
          </CardHeader>
          <CardContent>
            {topRoutesChartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
                No route traffic data yet. Create some routes and send traffic to see stats.
              </div>
            ) : (
              <BarChart
                data={topRoutesChartData}
                dataKeys={["requests"]}
                xAxisKey="name"
                height={250}
                labels={{ requests: "Requests" }}
              />
            )}
          </CardContent>
        </Card>
      </div>

      {/* Bottom row -- Recent Activity */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Activity className="h-4 w-4" />
            Recent Activity
          </CardTitle>
          <CardDescription>Latest changes across your gateway</CardDescription>
        </CardHeader>
        <CardContent>
          {auditLoading ? (
            <div className="space-y-4">
              {Array.from({ length: 3 }).map((_, i) => (
                <div key={i} className="flex items-center gap-3">
                  <div className="h-8 w-8 animate-pulse rounded-md bg-muted" />
                  <div className="flex-1 h-4 animate-pulse rounded bg-muted" />
                  <div className="h-3 w-12 animate-pulse rounded bg-muted" />
                </div>
              ))}
            </div>
          ) : recentActivity.length === 0 ? (
            <div className="flex h-24 items-center justify-center text-sm text-muted-foreground">
              No recent activity. Events appear as changes are made to your gateway.
            </div>
          ) : (
            <div className="space-y-4">
              {recentActivity.map((item, i) => (
                <div key={i} className="flex items-center gap-3">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-muted">
                    <item.icon className="h-4 w-4 text-muted-foreground" />
                  </div>
                  <div className="flex-1 text-sm">{item.text}</div>
                  <div className="text-xs text-muted-foreground">{item.time}</div>
                </div>
              ))}
            </div>
          )}
          <div className="mt-4 border-t border-border pt-4">
            <Link
              href="/audit"
              className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
            >
              View audit log
              <ArrowRight className="h-3 w-3" />
            </Link>
          </div>
        </CardContent>
      </Card>

      {/* Quick Actions */}
      <div className="grid gap-4 sm:grid-cols-3">
        <Link href="/routes" className="group">
          <Card className="transition-colors group-hover:border-primary/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Route className="h-4 w-4" />
                Manage Routes
              </CardTitle>
              <CardDescription>
                Create, edit, and monitor gateway routes
              </CardDescription>
            </CardHeader>
          </Card>
        </Link>
        <Link href="/consumers" className="group">
          <Card className="transition-colors group-hover:border-primary/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Users className="h-4 w-4" />
                Manage Consumers
              </CardTitle>
              <CardDescription>
                Manage API consumers and their keys
              </CardDescription>
            </CardHeader>
          </Card>
        </Link>
        <Link href="/traffic" className="group">
          <Card className="transition-colors group-hover:border-primary/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Activity className="h-4 w-4" />
                View Traffic
              </CardTitle>
              <CardDescription>
                Monitor real-time API traffic and analytics
              </CardDescription>
            </CardHeader>
          </Card>
        </Link>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatRelativeTime(dateStr: string) {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return "just now"
  if (mins < 60) return `${mins}m ago`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h ago`
  const days = Math.floor(hrs / 24)
  return `${days}d ago`
}
