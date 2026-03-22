"use client"

import Link from "next/link"
import {
  Route,
  Users,
  Zap,
  AlertTriangle,
  ArrowRight,
  GitBranch,
  Key,
  Shield,
  Settings,
  Activity,
  Lightbulb,
  CheckCircle2,
} from "lucide-react"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart, BarChart } from "@/components/ui/charts"
import { useApiStatus } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { FirstRunWizard } from "@/components/portal/first-run-wizard"
import { OnboardingChecklist } from "@/components/portal/onboarding-checklist"
import { InsightCard, type Insight } from "@/components/insights/insight-card"

// ---------------------------------------------------------------------------
// Mock data — TODO: Replace with real-time data from SSE in Plan 04
// ---------------------------------------------------------------------------

const mockTrafficData = [
  { day: "Mon", requests: 12400, errors: 45 },
  { day: "Tue", requests: 14200, errors: 62 },
  { day: "Wed", requests: 13800, errors: 38 },
  { day: "Thu", requests: 15600, errors: 71 },
  { day: "Fri", requests: 16200, errors: 55 },
  { day: "Sat", requests: 9800, errors: 22 },
  { day: "Sun", requests: 8400, errors: 18 },
]

const mockTopRoutes = [
  { name: "user-service", requests: 45200 },
  { name: "order-api", requests: 32100 },
  { name: "auth-token", requests: 28700 },
  { name: "product-catalog", requests: 19400 },
  { name: "webhook-handler", requests: 12300 },
]

// TODO: Replace with real insight data from /api/v1/insights?status=active&limit=3
const mockInsights: Insight[] = [
  {
    id: "ins-1",
    org_id: "org-1",
    type: "budget_approaching",
    severity: "warning",
    title: "Agent data-pipeline approaching budget limit",
    description: "Agent data-pipeline has used 87% of its budget with 5 hours remaining.",
    recommendation: "Consider increasing budget or reviewing agent activity.",
    action_url: "/agents/data-pipeline",
    node_id: "agent-data-pipeline",
    node_type: "agent",
    created_at: new Date().toISOString(),
  },
  {
    id: "ins-2",
    org_id: "org-1",
    type: "high_error_rate",
    severity: "critical",
    title: "Route 'payment-api' has 8.2% error rate",
    description: "Route payment-api has sustained an 8.2% error rate over the past hour.",
    recommendation: "Check backend health and recent changes.",
    action_url: "/routes/payment-api",
    node_id: "route-payment-api",
    node_type: "route",
    created_at: new Date().toISOString(),
  },
  {
    id: "ins-3",
    org_id: "org-1",
    type: "cert_expiry",
    severity: "warning",
    title: "Certificate for api.example.com expires in 5 days",
    description: "TLS certificate for api.example.com will expire on 2026-03-27.",
    recommendation: "Rotate certificate or check cert-manager.",
    action_url: "/certificates/cert-api",
    node_id: "cert-api",
    node_type: "certificate",
    created_at: new Date().toISOString(),
  },
]

// TODO: Replace with real audit log data from API in Plan 04
const mockActivity = [
  { icon: GitBranch, text: "Route user-service created", time: "2m ago" },
  { icon: Key, text: "Consumer acme-corp key rotated", time: "15m ago" },
  { icon: Shield, text: "Plugin rate-limit enabled on order-api", time: "32m ago" },
  { icon: Settings, text: "Backend payment-svc config updated", time: "1h ago" },
  { icon: Users, text: "Consumer dev-team added", time: "2h ago" },
  { icon: GitBranch, text: "Route webhook-handler updated", time: "3h ago" },
]

// ---------------------------------------------------------------------------
// Dashboard Page
// ---------------------------------------------------------------------------

export default function DashboardPage() {
  const { routeCount, consumerCount, backendCount, isLoading } = useApiStatus()
  const user = useAuthStore((s) => s.user)
  const orgName = user?.currentOrg?.name ?? "FlexGateway"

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

      {/* Top row — 4 MetricCards */}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          title="Total Routes"
          value={isLoading ? "..." : routeCount}
          icon={Route}
          description="active routes"
        />
        <MetricCard
          title="Total Consumers"
          value={isLoading ? "..." : consumerCount}
          icon={Users}
          description="registered consumers"
        />
        {/* TODO: Connect to real-time SSE in Plan 04 */}
        <MetricCard
          title="Requests / sec"
          value="1,247"
          icon={Zap}
          trend={{ value: 12.5, direction: "up" }}
          description="Live"
        />
        <MetricCard
          title="Error Rate"
          value="0.34%"
          icon={AlertTriangle}
          trend={{ value: -0.12, direction: "down" }}
          description="vs last hour"
        />
      </div>

      {/* Insights — proactive issue detection */}
      {mockInsights.length > 0 ? (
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
              {mockInsights.slice(0, 3).map((insight) => (
                <InsightCard
                  key={insight.id}
                  insight={insight}
                  compact
                  onDismiss={(id) => {
                    // TODO: Call POST /api/v1/insights/:id/dismiss
                    console.log("Dismiss insight:", id)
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
              All clear — no active insights detected.
            </p>
          </CardContent>
        </Card>
      )}

      {/* Middle row — Charts */}
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Traffic (7d)</CardTitle>
            <CardDescription>Requests and errors over the past week</CardDescription>
          </CardHeader>
          <CardContent>
            {/* TODO: Connect to real traffic metrics in Plan 04 */}
            <LineChart
              data={mockTrafficData}
              dataKeys={["requests", "errors"]}
              xAxisKey="day"
              height={250}
              labels={{ requests: "Requests", errors: "Errors" }}
            />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Top Routes by Traffic</CardTitle>
            <CardDescription>Most active routes this week</CardDescription>
          </CardHeader>
          <CardContent>
            {/* TODO: Connect to real route traffic stats in Plan 04 */}
            <BarChart
              data={mockTopRoutes}
              dataKeys={["requests"]}
              xAxisKey="name"
              height={250}
              labels={{ requests: "Requests" }}
            />
          </CardContent>
        </Card>
      </div>

      {/* Bottom row — Recent Activity */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Activity className="h-4 w-4" />
            Recent Activity
          </CardTitle>
          <CardDescription>Latest changes across your gateway</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {mockActivity.map((item, i) => (
              <div key={i} className="flex items-center gap-3">
                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-muted">
                  <item.icon className="h-4 w-4 text-muted-foreground" />
                </div>
                <div className="flex-1 text-sm">{item.text}</div>
                <div className="text-xs text-muted-foreground">{item.time}</div>
              </div>
            ))}
          </div>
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
