"use client"

import * as React from "react"
import {
  Brain,
  DollarSign,
  Cpu,
  Shield,
  ExternalLink,
} from "lucide-react"
import type { ColumnDef } from "@tanstack/react-table"

import { useAIModels, useTokenBudgets, useDeleteAIModel } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import type { AIModel, TokenBudget } from "@/lib/api/types"
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart, BarChart } from "@/components/ui/charts"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { DataTable } from "@/components/ui/data-table"
import { StatusIndicator } from "@/components/ui/status-indicator"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatTokenPrice(pricePerToken?: number): string {
  if (pricePerToken == null) return "--"
  // Convert per-token price to per-1M-tokens
  const perMillion = pricePerToken * 1_000_000
  return `$${perMillion.toFixed(2)}`
}

function formatCost(usd: number): string {
  return `$${usd.toFixed(2)}`
}

function budgetLabel(budget: TokenBudget): string {
  if (budget.team) return budget.team
  if (budget.consumer_id) return `Consumer ${budget.consumer_id.slice(0, 8)}`
  return "Global"
}

function utilizationPercent(current: number, max?: number): number {
  if (!max || max === 0) return 0
  return Math.min(100, (current / max) * 100)
}

function utilizationColor(percent: number): string {
  if (percent < 50) return "bg-[#22C55E]"
  if (percent < 80) return "bg-[#F59E0B]"
  return "bg-[#EF4444]"
}

// ---------------------------------------------------------------------------
// Mock cost data (TODO: connect to real aggregation)
// ---------------------------------------------------------------------------

const MOCK_COST_BY_MODEL = [
  { name: "GPT-4o", cost: 142.50 },
  { name: "Claude 3.5", cost: 98.20 },
  { name: "GPT-4o-mini", cost: 45.80 },
  { name: "Gemini Pro", cost: 32.10 },
  { name: "Llama 3.1", cost: 12.40 },
]

const MOCK_COST_BY_CONSUMER = [
  { name: "Team Alpha", cost: 89.50 },
  { name: "Team Beta", cost: 72.30 },
  { name: "Bot Service", cost: 65.80 },
  { name: "Team Gamma", cost: 54.20 },
  { name: "Internal Tools", cost: 49.20 },
]

function generateMockTokenTrend(): Record<string, unknown>[] {
  const data: Record<string, unknown>[] = []
  const now = new Date()
  for (let i = 29; i >= 0; i--) {
    const d = new Date(now)
    d.setDate(d.getDate() - i)
    const label = d.toLocaleDateString([], { month: "short", day: "numeric" })
    const inputBase = 850000 + Math.random() * 400000
    const outputBase = 320000 + Math.random() * 200000
    data.push({
      day: label,
      input_tokens: Math.round(inputBase),
      output_tokens: Math.round(outputBase),
    })
  }
  return data
}

// ---------------------------------------------------------------------------
// Model columns
// ---------------------------------------------------------------------------

function createModelColumns(opts: {
  canWrite: boolean
  onDelete: (model: AIModel) => void
}): ColumnDef<AIModel, unknown>[] {
  const cols: ColumnDef<AIModel, unknown>[] = [
    {
      accessorKey: "provider",
      header: "Provider",
      cell: ({ row }) => (
        <Badge variant="outline">{row.original.provider}</Badge>
      ),
    },
    {
      accessorKey: "model_name",
      header: "Model",
    },
    {
      accessorKey: "display_name",
      header: "Display Name",
      cell: ({ row }) => row.original.display_name || "--",
    },
    {
      id: "input_price",
      header: "Input ($/1M)",
      cell: ({ row }) => formatTokenPrice(row.original.input_price_per_token),
    },
    {
      id: "output_price",
      header: "Output ($/1M)",
      cell: ({ row }) => formatTokenPrice(row.original.output_price_per_token),
    },
    {
      id: "capabilities",
      header: "Capabilities",
      cell: ({ row }) => {
        const caps = row.original.capabilities
        if (!caps || caps.length === 0) return "--"
        return (
          <div className="flex flex-wrap gap-1">
            {caps.map((c) => (
              <Badge key={c} variant="secondary">
                {c}
              </Badge>
            ))}
          </div>
        )
      },
    },
    {
      accessorKey: "is_active",
      header: "Status",
      cell: ({ row }) => (
        <StatusIndicator
          status={row.original.is_active ? "healthy" : "down"}
          label={row.original.is_active ? "Active" : "Inactive"}
          size="sm"
        />
      ),
    },
    {
      accessorKey: "weight",
      header: "Weight",
    },
  ]

  if (opts.canWrite) {
    cols.push({
      id: "actions",
      header: "",
      cell: ({ row }) => (
        <Button
          variant="ghost"
          size="sm"
          className="text-destructive"
          onClick={() => opts.onDelete(row.original)}
        >
          Delete
        </Button>
      ),
    })
  }

  return cols
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function SectionSkeleton({ height = "h-40" }: { height?: string }) {
  return (
    <div className={`animate-pulse rounded-lg bg-muted ${height}`} />
  )
}

// ---------------------------------------------------------------------------
// Budget Card
// ---------------------------------------------------------------------------

function BudgetCard({ budget }: { budget: TokenBudget }) {
  const tokenPct = utilizationPercent(budget.current_tokens, budget.max_tokens)
  const costPct = utilizationPercent(budget.current_cost_usd, budget.max_cost_usd)

  return (
    <Card>
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <CardTitle className="text-sm font-medium">
            {budgetLabel(budget)}
          </CardTitle>
          <Badge
            variant={budget.enforcement === "hard" ? "destructive" : "warning"}
          >
            {budget.enforcement}
          </Badge>
        </div>
        <CardDescription className="text-xs capitalize">
          {budget.period} budget
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        {/* Token utilization */}
        {budget.max_tokens != null && budget.max_tokens > 0 && (
          <div>
            <div className="mb-1 flex justify-between text-xs text-muted-foreground">
              <span>Tokens</span>
              <span>
                {budget.current_tokens.toLocaleString()} /{" "}
                {budget.max_tokens.toLocaleString()}
              </span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
              <div
                className={`h-full rounded-full transition-all ${utilizationColor(tokenPct)}`}
                style={{ width: `${Math.min(tokenPct, 100)}%` }}
              />
            </div>
          </div>
        )}

        {/* Cost utilization */}
        {budget.max_cost_usd != null && budget.max_cost_usd > 0 && (
          <div>
            <div className="mb-1 flex justify-between text-xs text-muted-foreground">
              <span>Cost</span>
              <span>
                {formatCost(budget.current_cost_usd)} /{" "}
                {formatCost(budget.max_cost_usd)}
              </span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
              <div
                className={`h-full rounded-full transition-all ${utilizationColor(costPct)}`}
                style={{ width: `${Math.min(costPct, 100)}%` }}
              />
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// AI Gateway Page
// ---------------------------------------------------------------------------

export default function AIGatewayPage() {
  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "ai-gateway:write") : false

  // Data
  const {
    data: modelsData,
    isLoading: modelsLoading,
    error: modelsError,
    refetch: refetchModels,
  } = useAIModels()
  const {
    data: budgetsData,
    isLoading: budgetsLoading,
    error: budgetsError,
    refetch: refetchBudgets,
  } = useTokenBudgets()
  const deleteMutation = useDeleteAIModel()

  const [deleteModel, setDeleteModel] = React.useState<AIModel | null>(null)

  const models = modelsData?.data ?? []
  const budgets = budgetsData?.data ?? []

  // Derived metrics
  const totalTokens = budgets.reduce((sum, b) => sum + b.current_tokens, 0)
  const totalCost = budgets.reduce((sum, b) => sum + b.current_cost_usd, 0)
  const activeModels = models.filter((m) => m.is_active).length
  const activeBudgets = budgets.length

  // Mock data (memoized)
  const tokenTrend = React.useMemo(() => generateMockTokenTrend(), [])

  // Model table columns
  const columns = React.useMemo(
    () =>
      createModelColumns({
        canWrite,
        onDelete: (model) => setDeleteModel(model),
      }),
    [canWrite]
  )

  // Delete handler
  function handleDelete() {
    if (!deleteModel) return
    deleteMutation.mutate(deleteModel.id, {
      onSuccess: () => setDeleteModel(null),
    })
  }

  const isLoading = modelsLoading || budgetsLoading

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center gap-3">
        <h1 className="text-2xl font-bold tracking-tight">AI Gateway</h1>
        <Badge variant="warning">Beta</Badge>
      </div>

      {/* Top row — metric cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          title="Total Tokens Used"
          value={isLoading ? "--" : totalTokens.toLocaleString()}
          icon={Brain}
          description="Current month"
        />
        <MetricCard
          title="Total Cost"
          value={isLoading ? "--" : formatCost(totalCost)}
          icon={DollarSign}
          description="Current month"
        />
        <MetricCard
          title="Active Models"
          value={isLoading ? "--" : activeModels}
          icon={Cpu}
          description={`${models.length} total registered`}
        />
        <MetricCard
          title="Active Budgets"
          value={isLoading ? "--" : activeBudgets}
          icon={Shield}
          description="Enforced budgets"
        />
      </div>

      {/* Budget Utilization */}
      <div>
        <h2 className="mb-4 text-lg font-semibold">Budget Utilization</h2>
        {budgetsLoading ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <SectionSkeleton />
            <SectionSkeleton />
            <SectionSkeleton />
          </div>
        ) : budgetsError ? (
          <Card>
            <CardHeader>
              <CardTitle className="text-destructive">
                Failed to load budgets
              </CardTitle>
              <CardDescription>
                {budgetsError.detail || budgetsError.message}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button variant="outline" onClick={() => refetchBudgets()}>
                Retry
              </Button>
            </CardContent>
          </Card>
        ) : budgets.length === 0 ? (
          <Card>
            <CardContent className="flex flex-col items-center justify-center py-12">
              <p className="text-lg font-medium text-muted-foreground">
                No token budgets configured
              </p>
              <p className="mt-1 text-sm text-muted-foreground">
                Set up budgets to control AI token spend.
              </p>
              <a
                href="https://docs.flexgateway.io/ai/budgets"
                target="_blank"
                rel="noopener noreferrer"
                className="mt-4 inline-flex items-center gap-1 text-sm text-primary hover:underline"
              >
                Read the docs
                <ExternalLink className="h-3 w-3" />
              </a>
            </CardContent>
          </Card>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {budgets.map((b) => (
              <BudgetCard key={b.id} budget={b} />
            ))}
          </div>
        )}
      </div>

      {/* Model Registry */}
      <div>
        <h2 className="mb-4 text-lg font-semibold">Model Registry</h2>
        {modelsLoading ? (
          <SectionSkeleton height="h-64" />
        ) : modelsError ? (
          <Card>
            <CardHeader>
              <CardTitle className="text-destructive">
                Failed to load models
              </CardTitle>
              <CardDescription>
                {modelsError.detail || modelsError.message}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button variant="outline" onClick={() => refetchModels()}>
                Retry
              </Button>
            </CardContent>
          </Card>
        ) : (
          <DataTable
            columns={columns}
            data={models}
            searchKey="model_name"
            searchPlaceholder="Search models..."
          />
        )}
      </div>

      {/* Cost Breakdown */}
      <div>
        <h2 className="mb-4 text-lg font-semibold">Cost Breakdown</h2>
        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Cost by Model</CardTitle>
            </CardHeader>
            <CardContent>
              <BarChart
                data={MOCK_COST_BY_MODEL}
                dataKeys={["cost"]}
                xAxisKey="name"
                height={250}
                labels={{ cost: "Cost ($)" }}
              />
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Cost by Consumer</CardTitle>
            </CardHeader>
            <CardContent>
              <BarChart
                data={MOCK_COST_BY_CONSUMER}
                dataKeys={["cost"]}
                xAxisKey="name"
                height={250}
                labels={{ cost: "Cost ($)" }}
              />
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Token Usage Trend */}
      <Card>
        <CardHeader>
          <CardTitle>Token Usage Trend (30 days)</CardTitle>
        </CardHeader>
        <CardContent>
          <LineChart
            data={tokenTrend}
            dataKeys={["input_tokens", "output_tokens"]}
            xAxisKey="day"
            height={300}
            labels={{ input_tokens: "Input Tokens", output_tokens: "Output Tokens" }}
          />
        </CardContent>
      </Card>

      {/* Delete Confirmation Dialog */}
      {deleteModel && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Delete Model</CardTitle>
              <CardDescription>
                Are you sure you want to delete &ldquo;{deleteModel.display_name || deleteModel.model_name}&rdquo;?
                This action cannot be undone.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setDeleteModel(null)}>
                Cancel
              </Button>
              <Button
                variant="destructive"
                onClick={handleDelete}
                disabled={deleteMutation.isPending}
              >
                {deleteMutation.isPending ? "Deleting..." : "Delete"}
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}
