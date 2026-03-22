"use client"

import { useState } from "react"
import {
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  CardDescription,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { MetricCard } from "@/components/ui/metric-card"
import {
  DollarSign,
  TrendingUp,
  Users,
  Building2,
  ArrowUpRight,
  ArrowDownRight,
  CreditCard,
  ShoppingBag,
  Download,
} from "lucide-react"
import {
  ResponsiveContainer,
  AreaChart,
  Area,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from "recharts"

// ---------------------------------------------------------------------------
// Platform Revenue Dashboard — Platform Owner's view
// ---------------------------------------------------------------------------

const mrrHistory = [
  { month: "Oct", mrr: 18200, tenants: 12 },
  { month: "Nov", mrr: 21400, tenants: 14 },
  { month: "Dec", mrr: 23800, tenants: 15 },
  { month: "Jan", mrr: 28500, tenants: 18 },
  { month: "Feb", mrr: 32100, tenants: 21 },
  { month: "Mar", mrr: 36800, tenants: 24 },
]

const revenueBySource = [
  { source: "Subscriptions", amount: 31200, pct: 84.8 },
  { source: "Usage Overages", amount: 3400, pct: 9.2 },
  { source: "Marketplace Commission", amount: 1850, pct: 5.0 },
  { source: "Support Plans", amount: 350, pct: 1.0 },
]

type Tenant = {
  id: string
  name: string
  plan: string
  mrr: number
  routes: number
  requests_30d: number
  status: "active" | "trial" | "churned"
  since: string
}

const tenants: Tenant[] = [
  { id: "t1", name: "Acme Corp", plan: "Enterprise", mrr: 4990, routes: 24, requests_30d: 12400000, status: "active", since: "2025-08-15" },
  { id: "t2", name: "TechStart Inc", plan: "Business", mrr: 4990, routes: 18, requests_30d: 3200000, status: "active", since: "2025-10-01" },
  { id: "t3", name: "DataFlow Labs", plan: "Enterprise", mrr: 4990, routes: 42, requests_30d: 28500000, status: "active", since: "2025-06-20" },
  { id: "t4", name: "CloudNine SaaS", plan: "Business", mrr: 4990, routes: 15, requests_30d: 1800000, status: "active", since: "2025-11-12" },
  { id: "t5", name: "Nexus AI", plan: "Enterprise", mrr: 4990, routes: 31, requests_30d: 18900000, status: "active", since: "2025-09-05" },
  { id: "t6", name: "FinServ Global", plan: "Enterprise", mrr: 4990, routes: 28, requests_30d: 9200000, status: "active", since: "2025-07-18" },
  { id: "t7", name: "RetailHub", plan: "Pro", mrr: 990, routes: 8, requests_30d: 420000, status: "active", since: "2026-01-10" },
  { id: "t8", name: "HealthBridge", plan: "Enterprise", mrr: 4990, routes: 35, requests_30d: 7600000, status: "active", since: "2025-12-01" },
  { id: "t9", name: "EduPlatform", plan: "Pro", mrr: 990, routes: 6, requests_30d: 180000, status: "trial", since: "2026-03-10" },
  { id: "t10", name: "GreenLogistics", plan: "Business", mrr: 4990, routes: 12, requests_30d: 2100000, status: "active", since: "2026-02-14" },
]

type PartnerRevenue = {
  partner: string
  product: string
  gross: number
  commission: number
  commission_rate: number
  transactions: number
}

const partnerRevenue: PartnerRevenue[] = [
  { partner: "SecureGate Labs", product: "JWT Validator Pro", gross: 12400, commission: 1860, commission_rate: 15, transactions: 340 },
  { partner: "GraphTools Inc", product: "GraphQL Rate Limiter", gross: 8200, commission: 1230, commission_rate: 15, transactions: 180 },
  { partner: "LogStream", product: "Request Logger Pro", gross: 5600, commission: 840, commission_rate: 15, transactions: 120 },
  { partner: "GeoAPI", product: "IP Geolocation", gross: 3200, commission: 480, commission_rate: 15, transactions: 95 },
]

function formatCurrency(amount: number): string {
  return `$${amount.toLocaleString()}`
}

function formatRequests(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
  if (n >= 1_000) return `${(n / 1_000).toFixed(0)}K`
  return String(n)
}

const planColors: Record<string, string> = {
  Enterprise: "bg-violet-500/10 text-violet-400 border-violet-500/20",
  Business: "bg-blue-500/10 text-blue-400 border-blue-500/20",
  Pro: "bg-emerald-500/10 text-emerald-400 border-emerald-500/20",
  Community: "bg-gray-500/10 text-gray-400 border-gray-500/20",
}

export default function RevenuePage() {
  const [tab, setTab] = useState("overview")
  const totalMRR = tenants.reduce((s, t) => s + t.mrr, 0)
  const arr = totalMRR * 12
  const activeTenants = tenants.filter((t) => t.status === "active").length
  const trialTenants = tenants.filter((t) => t.status === "trial").length
  const marketplaceCommission = partnerRevenue.reduce((s, p) => s + p.commission, 0)

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Platform Revenue</h1>
          <p className="text-muted-foreground">
            Revenue across tenant subscriptions, usage billing, and marketplace
          </p>
        </div>
        <Button variant="outline" size="sm">
          <Download className="mr-2 h-4 w-4" />
          Export Report
        </Button>
      </div>

      {/* Summary cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          title="Monthly Recurring Revenue"
          value={formatCurrency(totalMRR)}
          icon={DollarSign}
          description="+14.6% vs last month"
          trend={{ value: 14.6, direction: "up" }}
        />
        <MetricCard
          title="Annual Run Rate"
          value={formatCurrency(arr)}
          icon={TrendingUp}
          description="Projected ARR"
        />
        <MetricCard
          title="Active Tenants"
          value={activeTenants}
          icon={Building2}
          description={`${trialTenants} in trial`}
        />
        <MetricCard
          title="Marketplace Revenue"
          value={formatCurrency(marketplaceCommission)}
          icon={ShoppingBag}
          description="15% commission this month"
        />
      </div>

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="tenants">Tenants</TabsTrigger>
          <TabsTrigger value="marketplace">Marketplace</TabsTrigger>
        </TabsList>

        {/* --- Overview Tab --- */}
        <TabsContent value="overview" className="space-y-4 mt-4">
          <div className="grid gap-4 lg:grid-cols-2">
            {/* MRR Trend */}
            <Card>
              <CardHeader>
                <CardTitle>MRR Growth</CardTitle>
                <CardDescription>Monthly recurring revenue over 6 months</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="h-64">
                  <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={mrrHistory}>
                      <defs>
                        <linearGradient id="mrrGrad" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="var(--primary)" stopOpacity={0.3} />
                          <stop offset="95%" stopColor="var(--primary)" stopOpacity={0} />
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                      <XAxis dataKey="month" className="text-xs text-muted-foreground" />
                      <YAxis className="text-xs text-muted-foreground" tickFormatter={(v: number) => `$${(v / 1000).toFixed(0)}K`} />
                      <Tooltip
                        formatter={(value: number) => formatCurrency(value)}
                        contentStyle={{ backgroundColor: "var(--card)", border: "1px solid var(--border)", borderRadius: "0.5rem" }}
                      />
                      <Area type="monotone" dataKey="mrr" stroke="var(--primary)" fill="url(#mrrGrad)" strokeWidth={2} />
                    </AreaChart>
                  </ResponsiveContainer>
                </div>
              </CardContent>
            </Card>

            {/* Revenue by Source */}
            <Card>
              <CardHeader>
                <CardTitle>Revenue by Source</CardTitle>
                <CardDescription>Breakdown of this month's revenue streams</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="h-64">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={revenueBySource} layout="vertical">
                      <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                      <XAxis type="number" className="text-xs text-muted-foreground" tickFormatter={(v: number) => `$${(v / 1000).toFixed(0)}K`} />
                      <YAxis type="category" dataKey="source" className="text-xs text-muted-foreground" width={140} />
                      <Tooltip
                        formatter={(value: number) => formatCurrency(value)}
                        contentStyle={{ backgroundColor: "var(--card)", border: "1px solid var(--border)", borderRadius: "0.5rem" }}
                      />
                      <Bar dataKey="amount" fill="var(--primary)" radius={[0, 4, 4, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* Revenue Sources Breakdown */}
          <Card>
            <CardHeader>
              <CardTitle>Revenue Streams</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {revenueBySource.map((src) => (
                  <div key={src.source} className="flex items-center gap-4">
                    <div className="flex-1">
                      <div className="flex items-center justify-between mb-1">
                        <span className="text-sm font-medium">{src.source}</span>
                        <span className="text-sm text-muted-foreground">{formatCurrency(src.amount)} ({src.pct}%)</span>
                      </div>
                      <div className="h-2 w-full rounded-full bg-secondary">
                        <div className="h-full rounded-full bg-primary transition-all" style={{ width: `${src.pct}%` }} />
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* --- Tenants Tab --- */}
        <TabsContent value="tenants" className="space-y-4 mt-4">
          <Card>
            <CardHeader>
              <CardTitle>Tenant Subscriptions</CardTitle>
              <CardDescription>All tenants on the platform with their plans and usage</CardDescription>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Tenant</TableHead>
                    <TableHead>Plan</TableHead>
                    <TableHead className="text-right">MRR</TableHead>
                    <TableHead className="text-right">Routes</TableHead>
                    <TableHead className="text-right">Requests (30d)</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Since</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {tenants.map((t) => (
                    <TableRow key={t.id}>
                      <TableCell className="font-medium">{t.name}</TableCell>
                      <TableCell>
                        <Badge variant="outline" className={planColors[t.plan] ?? ""}>
                          {t.plan}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-right font-mono">{formatCurrency(t.mrr)}</TableCell>
                      <TableCell className="text-right">{t.routes}</TableCell>
                      <TableCell className="text-right">{formatRequests(t.requests_30d)}</TableCell>
                      <TableCell>
                        <Badge variant={t.status === "active" ? "success" : t.status === "trial" ? "secondary" : "destructive"}>
                          {t.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm">
                        {new Date(t.since).toLocaleDateString()}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>

        {/* --- Marketplace Tab --- */}
        <TabsContent value="marketplace" className="space-y-4 mt-4">
          <Card>
            <CardHeader>
              <CardTitle>Partner Revenue Share</CardTitle>
              <CardDescription>Your 15% commission from marketplace partner transactions</CardDescription>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Partner</TableHead>
                    <TableHead>Product</TableHead>
                    <TableHead className="text-right">Gross Sales</TableHead>
                    <TableHead className="text-right">Your Commission</TableHead>
                    <TableHead className="text-right">Rate</TableHead>
                    <TableHead className="text-right">Transactions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {partnerRevenue.map((p, i) => (
                    <TableRow key={i}>
                      <TableCell className="font-medium">{p.partner}</TableCell>
                      <TableCell>{p.product}</TableCell>
                      <TableCell className="text-right font-mono">{formatCurrency(p.gross)}</TableCell>
                      <TableCell className="text-right font-mono text-green-500">{formatCurrency(p.commission)}</TableCell>
                      <TableCell className="text-right">{p.commission_rate}%</TableCell>
                      <TableCell className="text-right">{p.transactions}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
              <div className="mt-4 flex items-center justify-between rounded-lg border border-border bg-muted/30 p-3">
                <span className="text-sm font-medium">Total Marketplace Commission</span>
                <span className="text-lg font-bold text-green-500">{formatCurrency(marketplaceCommission)}</span>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  )
}
