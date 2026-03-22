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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  DollarSign,
  TrendingUp,
  Percent,
  Target,
} from "lucide-react"
import {
  ResponsiveContainer,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from "recharts"

type RevenueSummary = {
  lifetime_earnings: number
  current_period: number
  share_rate: number
  tier_status: string
  threshold_remaining: number
}

type Transaction = {
  id: string
  gross_amount: number
  partner_share: number
  platform_share: number
  tier_applied: string
  description: string
  created_at: string
}

type PayoutRecord = {
  id: string
  amount: number
  stripe_transfer_id: string
  status: string
  created_at: string
}

// Placeholder monthly data -- production will derive from API
const monthlyData = [
  { month: "Oct", earnings: 0 },
  { month: "Nov", earnings: 0 },
  { month: "Dec", earnings: 0 },
  { month: "Jan", earnings: 0 },
  { month: "Feb", earnings: 0 },
  { month: "Mar", earnings: 0 },
]

function formatCents(cents: number): string {
  return `$${(cents / 100).toFixed(2)}`
}

function ThresholdProgress({
  lifetime,
  threshold,
}: {
  lifetime: number
  threshold: number
}) {
  const total = 10_000_000 // $100K in cents
  const pct = Math.min(100, (lifetime / total) * 100)
  const remaining = Math.max(0, total - lifetime)
  return (
    <div className="space-y-2">
      <div className="flex justify-between text-sm">
        <span className="text-muted-foreground">Progress to $100K</span>
        <span className="font-medium">{pct.toFixed(1)}%</span>
      </div>
      <div className="h-2 w-full overflow-hidden rounded-full bg-secondary">
        <div
          className="h-full rounded-full bg-primary transition-all"
          style={{ width: `${pct}%` }}
        />
      </div>
      <p className="text-xs text-muted-foreground">
        {formatCents(remaining)} remaining until standard tier (85/15)
      </p>
    </div>
  )
}

export default function RevenuePage() {
  const [_requestingPayout, setRequestingPayout] = useState(false)

  // Placeholder data — production will fetch from API
  const summary: RevenueSummary = {
    lifetime_earnings: 0,
    current_period: 0,
    share_rate: 100,
    tier_status: "introductory",
    threshold_remaining: 10_000_000,
  }

  const transactions: Transaction[] = []
  const payouts: PayoutRecord[] = []

  return (
    <div className="space-y-6 p-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Revenue</h1>
        <p className="text-muted-foreground">
          Track your earnings and manage payouts
        </p>
      </div>

      {/* Stats cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Lifetime Earnings
            </CardTitle>
            <DollarSign className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">
              {formatCents(summary.lifetime_earnings)}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Current Period
            </CardTitle>
            <TrendingUp className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">
              {formatCents(summary.current_period)}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Revenue Share
            </CardTitle>
            <Percent className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">{summary.share_rate}%</p>
            <Badge
              variant={
                summary.tier_status === "introductory" ? "success" : "secondary"
              }
              className="mt-1"
            >
              {summary.tier_status}
            </Badge>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Tier Progress</CardTitle>
            <Target className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <ThresholdProgress
              lifetime={summary.lifetime_earnings}
              threshold={summary.threshold_remaining}
            />
          </CardContent>
        </Card>
      </div>

      {/* Monthly earnings chart */}
      <Card>
        <CardHeader>
          <CardTitle>Monthly Earnings</CardTitle>
          <CardDescription>Revenue trend over the last 6 months</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={monthlyData}>
                <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                <XAxis
                  dataKey="month"
                  className="text-xs text-muted-foreground"
                />
                <YAxis
                  className="text-xs text-muted-foreground"
                  tickFormatter={(v: number) => `$${v / 100}`}
                />
                <Tooltip
                  formatter={(value: number) => formatCents(value)}
                  labelStyle={{ color: "var(--foreground)" }}
                  contentStyle={{
                    backgroundColor: "var(--card)",
                    border: "1px solid var(--border)",
                    borderRadius: "0.5rem",
                  }}
                />
                <Bar
                  dataKey="earnings"
                  fill="var(--primary)"
                  radius={[4, 4, 0, 0]}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </CardContent>
      </Card>

      {/* Recent transactions */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle>Recent Transactions</CardTitle>
            <CardDescription>Revenue from API and plugin usage</CardDescription>
          </div>
        </CardHeader>
        <CardContent>
          {transactions.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">
              No transactions yet
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Description</TableHead>
                  <TableHead>Gross</TableHead>
                  <TableHead>Your Share</TableHead>
                  <TableHead>Platform</TableHead>
                  <TableHead>Tier</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transactions.map((txn) => (
                  <TableRow key={txn.id}>
                    <TableCell>{txn.description}</TableCell>
                    <TableCell>{formatCents(txn.gross_amount)}</TableCell>
                    <TableCell className="font-medium text-green-600">
                      {formatCents(txn.partner_share)}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {formatCents(txn.platform_share)}
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline">{txn.tier_applied}</Badge>
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {new Date(txn.created_at).toLocaleDateString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Payout history */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle>Payout History</CardTitle>
            <CardDescription>
              Payments sent via Stripe Connect
            </CardDescription>
          </div>
          <Button
            size="sm"
            onClick={() => setRequestingPayout(true)}
          >
            Request Payout
          </Button>
        </CardHeader>
        <CardContent>
          {payouts.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">
              No payouts yet
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Amount</TableHead>
                  <TableHead>Transfer ID</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payouts.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-medium">
                      {formatCents(p.amount)}
                    </TableCell>
                    <TableCell className="font-mono text-xs">
                      {p.stripe_transfer_id}
                    </TableCell>
                    <TableCell>
                      <Badge
                        variant={
                          p.status === "completed"
                            ? "success"
                            : p.status === "failed"
                              ? "destructive"
                              : "secondary"
                        }
                      >
                        {p.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {new Date(p.created_at).toLocaleDateString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
