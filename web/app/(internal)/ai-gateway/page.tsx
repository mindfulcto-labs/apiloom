"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import {
  Brain,
  DollarSign,
  Cpu,
  Shield,
  ExternalLink,
  ShieldCheck,
  FileText,
  BarChart3,
  Network,
  Zap,
  Eye,
  EyeOff,
  AlertTriangle,
  Ban,
  MessageSquare,
  Clock,
  Hash,
  GitBranch,
} from "lucide-react"
import type { ColumnDef } from "@tanstack/react-table"

import { useAIModels, useTokenBudgets, useDeleteAIModel } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import type { AIModel, TokenBudget } from "@/lib/api/types"
import { MetricCard } from "@/components/ui/metric-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { DataTable } from "@/components/ui/data-table"
import { StatusIndicator } from "@/components/ui/status-indicator"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

// Lazy-load chart-heavy sections to keep Recharts out of the initial page bundle
const CostBreakdownSection = dynamic(() => import("./cost-breakdown"), {
  loading: () => <SectionSkeleton height="h-64" />,
})
const TokenTrendSection = dynamic(() => import("./token-trend"), {
  loading: () => <SectionSkeleton height="h-80" />,
})

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatTokenPrice(pricePerToken?: number): string {
  if (pricePerToken == null) return "--"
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
      cell: ({ row }) => {
        const provider = row.original.provider
        const healthMap: Record<string, "healthy" | "degraded" | "down"> = {
          openai: "healthy",
          anthropic: "healthy",
          google: "healthy",
          mistral: "degraded",
          cohere: "healthy",
        }
        const health = healthMap[provider.toLowerCase()] ?? "unknown" as const
        return (
          <div className="flex items-center gap-2">
            <StatusIndicator status={health} size="sm" />
            <Badge variant="outline">{provider}</Badge>
          </div>
        )
      },
    },
    {
      accessorKey: "model_name",
      header: "Model",
      cell: ({ row }) => (
        <span className="font-mono text-xs">{row.original.model_name}</span>
      ),
    },
    {
      accessorKey: "display_name",
      header: "Display Name",
      cell: ({ row }) => row.original.display_name || "--",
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
      id: "input_price",
      header: "Input ($/1M)",
      cell: ({ row }) => (
        <span className="font-mono text-xs">
          {formatTokenPrice(row.original.input_price_per_token)}
        </span>
      ),
    },
    {
      id: "output_price",
      header: "Output ($/1M)",
      cell: ({ row }) => (
        <span className="font-mono text-xs">
          {formatTokenPrice(row.original.output_price_per_token)}
        </span>
      ),
    },
    {
      accessorKey: "weight",
      header: "Weight",
      cell: ({ row }) => {
        const weight = row.original.weight ?? 0
        return (
          <div className="flex items-center gap-2">
            <div className="h-2 w-16 overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${Math.min(weight * 10, 100)}%` }}
              />
            </div>
            <span className="text-xs text-muted-foreground">{weight}</span>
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
// Guardrails mock data & types
// ---------------------------------------------------------------------------

interface Guardrail {
  id: string
  name: string
  description: string
  type: "input" | "output" | "both"
  action: "block" | "warn" | "redact"
  enabled: boolean
  config?: string
}

const MOCK_GUARDRAILS: Guardrail[] = [
  {
    id: "gr-1",
    name: "PII Detection",
    description: "Detects and redacts personally identifiable information (SSN, email, phone, addresses) from model outputs",
    type: "output",
    action: "redact",
    enabled: true,
  },
  {
    id: "gr-2",
    name: "Prompt Injection Shield",
    description: "Detects jailbreak attempts, role-play exploits, and instruction override patterns in user prompts",
    type: "input",
    action: "block",
    enabled: true,
  },
  {
    id: "gr-3",
    name: "Toxic Content Filter",
    description: "Blocks hate speech, harassment, and harmful content in both prompts and completions",
    type: "both",
    action: "block",
    enabled: true,
  },
  {
    id: "gr-4",
    name: "Cost Ceiling",
    description: "Warns when a single request is estimated to exceed $5.00 in token costs",
    type: "input",
    action: "warn",
    enabled: true,
    config: "$5.00 max per request",
  },
  {
    id: "gr-5",
    name: "Token Limit",
    description: "Blocks requests exceeding 128k total tokens (prompt + expected completion)",
    type: "input",
    action: "block",
    enabled: true,
    config: "128k max tokens",
  },
  {
    id: "gr-6",
    name: "Sensitive Topic Filter",
    description: "Redacts outputs related to medical diagnoses, legal advice, and financial recommendations",
    type: "output",
    action: "redact",
    enabled: false,
  },
]

// ---------------------------------------------------------------------------
// Prompt Templates mock data & types
// ---------------------------------------------------------------------------

interface PromptTemplate {
  id: string
  name: string
  model: string
  version: string
  route: string
  lastModified: string
  tokens: number
  status: "active" | "draft" | "archived"
}

const MOCK_PROMPT_TEMPLATES: PromptTemplate[] = [
  {
    id: "pt-1",
    name: "Customer Support Agent",
    model: "claude-sonnet-4",
    version: "v3",
    route: "/api/v1/ai/support",
    lastModified: "2 hours ago",
    tokens: 1247,
    status: "active",
  },
  {
    id: "pt-2",
    name: "Code Review Assistant",
    model: "gpt-4o",
    version: "v2",
    route: "/api/v1/ai/code-review",
    lastModified: "1 day ago",
    tokens: 892,
    status: "active",
  },
  {
    id: "pt-3",
    name: "Data Extraction",
    model: "gpt-4o-mini",
    version: "v5",
    route: "/api/v1/ai/extract",
    lastModified: "3 days ago",
    tokens: 634,
    status: "active",
  },
  {
    id: "pt-4",
    name: "Content Summarizer",
    model: "gemini-2.0-flash",
    version: "v1",
    route: "/api/v1/ai/summarize",
    lastModified: "1 week ago",
    tokens: 412,
    status: "draft",
  },
  {
    id: "pt-5",
    name: "SQL Query Generator",
    model: "claude-haiku",
    version: "v4",
    route: "/api/v1/ai/sql",
    lastModified: "5 days ago",
    tokens: 1089,
    status: "active",
  },
]

// ---------------------------------------------------------------------------
// Top consumers mock data
// ---------------------------------------------------------------------------

interface TopConsumer {
  id: string
  name: string
  tokens: number
  requests: number
  cost: number
}

const MOCK_TOP_CONSUMERS: TopConsumer[] = [
  { id: "c-1", name: "support-bot-prod", tokens: 4_872_310, requests: 12_847, cost: 48.72 },
  { id: "c-2", name: "code-review-ci", tokens: 2_341_600, requests: 3_219, cost: 35.12 },
  { id: "c-3", name: "data-pipeline-etl", tokens: 1_876_200, requests: 8_934, cost: 18.76 },
  { id: "c-4", name: "content-api-v2", tokens: 1_245_800, requests: 6_421, cost: 12.46 },
  { id: "c-5", name: "chatbot-staging", tokens: 634_200, requests: 2_103, cost: 6.34 },
]

// ---------------------------------------------------------------------------
// Guardrail columns
// ---------------------------------------------------------------------------

function createGuardrailColumns(): ColumnDef<Guardrail, unknown>[] {
  return [
    {
      accessorKey: "name",
      header: "Guardrail",
      cell: ({ row }) => (
        <div>
          <p className="font-medium">{row.original.name}</p>
          <p className="text-xs text-muted-foreground mt-0.5 max-w-[400px] truncate">
            {row.original.description}
          </p>
        </div>
      ),
    },
    {
      accessorKey: "type",
      header: "Scope",
      cell: ({ row }) => {
        const type = row.original.type
        const icons: Record<string, React.ReactNode> = {
          input: <Eye className="h-3 w-3" />,
          output: <EyeOff className="h-3 w-3" />,
          both: <Zap className="h-3 w-3" />,
        }
        const labels: Record<string, string> = {
          input: "Input",
          output: "Output",
          both: "Both",
        }
        return (
          <Badge variant="outline" className="gap-1">
            {icons[type]}
            {labels[type]}
          </Badge>
        )
      },
    },
    {
      accessorKey: "action",
      header: "Action",
      cell: ({ row }) => {
        const action = row.original.action
        const variants: Record<string, "destructive" | "warning" | "info"> = {
          block: "destructive",
          warn: "warning",
          redact: "info",
        }
        const icons: Record<string, React.ReactNode> = {
          block: <Ban className="h-3 w-3" />,
          warn: <AlertTriangle className="h-3 w-3" />,
          redact: <Eye className="h-3 w-3" />,
        }
        return (
          <Badge variant={variants[action]} className="gap-1">
            {icons[action]}
            {action.charAt(0).toUpperCase() + action.slice(1)}
          </Badge>
        )
      },
    },
    {
      id: "config",
      header: "Config",
      cell: ({ row }) => (
        <span className="text-xs text-muted-foreground">
          {row.original.config || "--"}
        </span>
      ),
    },
    {
      accessorKey: "enabled",
      header: "Status",
      cell: ({ row }) => (
        <div className="flex items-center gap-2">
          <Switch checked={row.original.enabled} />
          <span className="text-xs text-muted-foreground">
            {row.original.enabled ? "Enabled" : "Disabled"}
          </span>
        </div>
      ),
    },
  ]
}

// ---------------------------------------------------------------------------
// Prompt Template columns
// ---------------------------------------------------------------------------

function createPromptColumns(): ColumnDef<PromptTemplate, unknown>[] {
  return [
    {
      accessorKey: "name",
      header: "Template",
      cell: ({ row }) => (
        <div className="flex items-center gap-2">
          <MessageSquare className="h-4 w-4 text-muted-foreground" />
          <span className="font-medium">{row.original.name}</span>
        </div>
      ),
    },
    {
      accessorKey: "model",
      header: "Model",
      cell: ({ row }) => (
        <span className="font-mono text-xs">{row.original.model}</span>
      ),
    },
    {
      accessorKey: "version",
      header: "Version",
      cell: ({ row }) => (
        <div className="flex items-center gap-1">
          <GitBranch className="h-3 w-3 text-muted-foreground" />
          <span className="text-xs">{row.original.version}</span>
        </div>
      ),
    },
    {
      accessorKey: "route",
      header: "Route",
      cell: ({ row }) => (
        <span className="font-mono text-xs text-muted-foreground">
          {row.original.route}
        </span>
      ),
    },
    {
      id: "tokens",
      header: "Tokens",
      cell: ({ row }) => (
        <span className="text-xs">{row.original.tokens.toLocaleString()}</span>
      ),
    },
    {
      accessorKey: "lastModified",
      header: "Last Modified",
      cell: ({ row }) => (
        <div className="flex items-center gap-1">
          <Clock className="h-3 w-3 text-muted-foreground" />
          <span className="text-xs text-muted-foreground">
            {row.original.lastModified}
          </span>
        </div>
      ),
    },
    {
      accessorKey: "status",
      header: "Status",
      cell: ({ row }) => {
        const status = row.original.status
        const variants: Record<string, "success" | "warning" | "secondary"> = {
          active: "success",
          draft: "warning",
          archived: "secondary",
        }
        return <Badge variant={variants[status]}>{status}</Badge>
      },
    },
  ]
}

// ---------------------------------------------------------------------------
// Top Consumer columns
// ---------------------------------------------------------------------------

function createConsumerColumns(): ColumnDef<TopConsumer, unknown>[] {
  return [
    {
      accessorKey: "name",
      header: "Consumer",
      cell: ({ row }) => (
        <span className="font-mono text-xs font-medium">
          {row.original.name}
        </span>
      ),
    },
    {
      accessorKey: "tokens",
      header: "Tokens Used",
      cell: ({ row }) => row.original.tokens.toLocaleString(),
    },
    {
      accessorKey: "requests",
      header: "Requests",
      cell: ({ row }) => row.original.requests.toLocaleString(),
    },
    {
      accessorKey: "cost",
      header: "Cost",
      cell: ({ row }) => (
        <span className="font-mono text-xs">${row.original.cost.toFixed(2)}</span>
      ),
    },
    {
      id: "share",
      header: "Share",
      cell: ({ row }) => {
        const totalTokens = MOCK_TOP_CONSUMERS.reduce((s, c) => s + c.tokens, 0)
        const pct = ((row.original.tokens / totalTokens) * 100).toFixed(1)
        return (
          <div className="flex items-center gap-2">
            <div className="h-2 w-20 overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${pct}%` }}
              />
            </div>
            <span className="text-xs text-muted-foreground">{pct}%</span>
          </div>
        )
      },
    },
  ]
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
// Routing Strategy Card
// ---------------------------------------------------------------------------

const ROUTING_STRATEGIES = [
  { value: "weighted", label: "Weighted Round Robin", description: "Distribute requests based on model weights" },
  { value: "cost-optimized", label: "Cost Optimized", description: "Prefer cheapest model that meets capability requirements" },
  { value: "latency-optimized", label: "Latency Optimized", description: "Route to fastest responding provider" },
  { value: "failover", label: "Failover", description: "Use primary model, fall back to secondary on failure" },
  { value: "round-robin", label: "Round Robin", description: "Equal distribution across all active models" },
] as const

function RoutingStrategyCard() {
  const [strategy, setStrategy] = React.useState("weighted")
  const current = ROUTING_STRATEGIES.find((s) => s.value === strategy)

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <Network className="h-4 w-4 text-muted-foreground" />
          <CardTitle className="text-sm font-medium">Routing Strategy</CardTitle>
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        <Select value={strategy} onValueChange={(v) => { if (v) setStrategy(v) }}>
          <SelectTrigger className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {ROUTING_STRATEGIES.map((s) => (
              <SelectItem key={s.value} value={s.value}>
                {s.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {current && (
          <p className="text-xs text-muted-foreground">{current.description}</p>
        )}
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// Weight Distribution Card
// ---------------------------------------------------------------------------

function WeightDistributionCard({ models }: { models: AIModel[] }) {
  const activeModels = models.filter((m) => m.is_active && (m.weight ?? 0) > 0)
  const totalWeight = activeModels.reduce((sum, m) => sum + (m.weight ?? 0), 0)

  if (activeModels.length === 0) {
    return (
      <Card>
        <CardHeader>
          <div className="flex items-center gap-2">
            <BarChart3 className="h-4 w-4 text-muted-foreground" />
            <CardTitle className="text-sm font-medium">Weight Distribution</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            No active models with weights configured.
          </p>
        </CardContent>
      </Card>
    )
  }

  const colors = [
    "bg-[hsl(var(--chart-1))]",
    "bg-[hsl(var(--chart-2))]",
    "bg-[hsl(var(--chart-3))]",
    "bg-[hsl(var(--chart-4))]",
    "bg-[hsl(var(--chart-5))]",
    "bg-primary",
  ]

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <BarChart3 className="h-4 w-4 text-muted-foreground" />
          <CardTitle className="text-sm font-medium">Weight Distribution</CardTitle>
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        {/* Stacked bar */}
        <div className="flex h-4 w-full overflow-hidden rounded-full">
          {activeModels.map((model, i) => {
            const pct = totalWeight > 0 ? ((model.weight ?? 0) / totalWeight) * 100 : 0
            return (
              <div
                key={model.id}
                className={`${colors[i % colors.length]} transition-all`}
                style={{ width: `${pct}%` }}
                title={`${model.model_name}: ${pct.toFixed(1)}%`}
              />
            )
          })}
        </div>
        {/* Legend */}
        <div className="space-y-1.5">
          {activeModels.map((model, i) => {
            const pct = totalWeight > 0 ? ((model.weight ?? 0) / totalWeight) * 100 : 0
            return (
              <div key={model.id} className="flex items-center justify-between text-xs">
                <div className="flex items-center gap-2">
                  <div className={`h-2.5 w-2.5 rounded-full ${colors[i % colors.length]}`} />
                  <span className="text-muted-foreground">{model.display_name || model.model_name}</span>
                </div>
                <span className="font-mono">{pct.toFixed(1)}%</span>
              </div>
            )
          })}
        </div>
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
  const [activeTab, setActiveTab] = React.useState("models")

  const models = modelsData?.data ?? []
  const budgets = budgetsData?.data ?? []

  // Derived metrics
  const totalTokens = budgets.reduce((sum, b) => sum + b.current_tokens, 0)
  const totalCost = budgets.reduce((sum, b) => sum + b.current_cost_usd, 0)
  const activeModels = models.filter((m) => m.is_active).length
  const enabledGuardrails = MOCK_GUARDRAILS.filter((g) => g.enabled).length

  // Model table columns
  const modelColumns = React.useMemo(
    () =>
      createModelColumns({
        canWrite,
        onDelete: (model) => setDeleteModel(model),
      }),
    [canWrite]
  )

  const guardrailColumns = React.useMemo(() => createGuardrailColumns(), [])
  const promptColumns = React.useMemo(() => createPromptColumns(), [])
  const consumerColumns = React.useMemo(() => createConsumerColumns(), [])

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
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold tracking-tight">AI Gateway</h1>
          <Badge variant="warning">Beta</Badge>
        </div>
        <div className="flex items-center gap-2">
          <a
            href="https://docs.apiloom.io/ai-gateway"
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground transition-colors"
          >
            Documentation
            <ExternalLink className="h-3 w-3" />
          </a>
          {canWrite && (
            <Button size="sm">
              <Cpu className="mr-1.5 h-3.5 w-3.5" />
              Register Model
            </Button>
          )}
        </div>
      </div>

      {/* Top row -- metric cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          title="Total Tokens Used"
          value={isLoading ? "--" : totalTokens.toLocaleString()}
          icon={Hash}
          description="Current billing period"
          trend={{ value: 12, direction: "up" }}
        />
        <MetricCard
          title="Total Cost"
          value={isLoading ? "--" : formatCost(totalCost)}
          icon={DollarSign}
          description="Current billing period"
          trend={{ value: 8, direction: "up" }}
        />
        <MetricCard
          title="Active Models"
          value={isLoading ? "--" : activeModels}
          icon={Cpu}
          description={`${models.length} total registered`}
        />
        <MetricCard
          title="Active Guardrails"
          value={enabledGuardrails}
          icon={ShieldCheck}
          description={`${MOCK_GUARDRAILS.length} total configured`}
        />
      </div>

      {/* Tabs */}
      <Tabs
        value={activeTab}
        onValueChange={(val) => {
          if (typeof val === "string") setActiveTab(val)
        }}
      >
        <TabsList>
          <TabsTrigger value="models" className="gap-1.5">
            <Network className="h-3.5 w-3.5" />
            Models & Routing
          </TabsTrigger>
          <TabsTrigger value="guardrails" className="gap-1.5">
            <Shield className="h-3.5 w-3.5" />
            Guardrails
          </TabsTrigger>
          <TabsTrigger value="prompts" className="gap-1.5">
            <FileText className="h-3.5 w-3.5" />
            Prompt Management
          </TabsTrigger>
          <TabsTrigger value="usage" className="gap-1.5">
            <BarChart3 className="h-3.5 w-3.5" />
            Usage & Cost
          </TabsTrigger>
        </TabsList>

        {/* ----------------------------------------------------------------- */}
        {/* Tab 1: Models & Routing                                           */}
        {/* ----------------------------------------------------------------- */}
        <TabsContent value="models" className="space-y-6 mt-4">
          {/* Routing config row */}
          <div className="grid gap-4 lg:grid-cols-2">
            <RoutingStrategyCard />
            <WeightDistributionCard models={models} />
          </div>

          {/* Model Registry */}
          <div>
            <div className="flex items-center justify-between mb-4">
              <h2 className="text-lg font-semibold">Model Registry</h2>
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <StatusIndicator status="healthy" label="Healthy" size="sm" />
                <StatusIndicator status="degraded" label="Degraded" size="sm" />
                <StatusIndicator status="down" label="Down" size="sm" />
              </div>
            </div>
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
                columns={modelColumns}
                data={models}
                searchKey="model_name"
                searchPlaceholder="Search models..."
              />
            )}
          </div>
        </TabsContent>

        {/* ----------------------------------------------------------------- */}
        {/* Tab 2: Guardrails                                                 */}
        {/* ----------------------------------------------------------------- */}
        <TabsContent value="guardrails" className="space-y-6 mt-4">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-lg font-semibold">Content Guardrails</h2>
              <p className="text-sm text-muted-foreground">
                Configure safety filters, cost controls, and compliance rules for AI traffic
              </p>
            </div>
            {canWrite && (
              <Button size="sm" variant="outline">
                <Shield className="mr-1.5 h-3.5 w-3.5" />
                Add Guardrail
              </Button>
            )}
          </div>

          {/* Summary cards */}
          <div className="grid gap-4 sm:grid-cols-3">
            <Card>
              <CardContent className="pt-0">
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-destructive/10">
                    <Ban className="h-5 w-5 text-destructive" />
                  </div>
                  <div>
                    <p className="text-2xl font-bold">
                      {MOCK_GUARDRAILS.filter((g) => g.action === "block" && g.enabled).length}
                    </p>
                    <p className="text-xs text-muted-foreground">Blocking rules active</p>
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-0">
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-warning/10">
                    <AlertTriangle className="h-5 w-5 text-warning" />
                  </div>
                  <div>
                    <p className="text-2xl font-bold">
                      {MOCK_GUARDRAILS.filter((g) => g.action === "warn" && g.enabled).length}
                    </p>
                    <p className="text-xs text-muted-foreground">Warning rules active</p>
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-0">
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10">
                    <Eye className="h-5 w-5 text-primary" />
                  </div>
                  <div>
                    <p className="text-2xl font-bold">
                      {MOCK_GUARDRAILS.filter((g) => g.action === "redact" && g.enabled).length}
                    </p>
                    <p className="text-xs text-muted-foreground">Redaction rules active</p>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* Guardrails table */}
          <DataTable
            columns={guardrailColumns}
            data={MOCK_GUARDRAILS}
            searchKey="name"
            searchPlaceholder="Search guardrails..."
          />
        </TabsContent>

        {/* ----------------------------------------------------------------- */}
        {/* Tab 3: Prompt Management                                          */}
        {/* ----------------------------------------------------------------- */}
        <TabsContent value="prompts" className="space-y-6 mt-4">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-lg font-semibold">Prompt Templates</h2>
              <p className="text-sm text-muted-foreground">
                Manage versioned system prompts for your AI routes
              </p>
            </div>
            {canWrite && (
              <Button size="sm" variant="outline">
                <FileText className="mr-1.5 h-3.5 w-3.5" />
                New Template
              </Button>
            )}
          </div>

          {/* Summary row */}
          <div className="grid gap-4 sm:grid-cols-4">
            <Card>
              <CardContent className="pt-0">
                <p className="text-sm font-medium text-muted-foreground">Total Templates</p>
                <p className="mt-1 text-2xl font-bold">{MOCK_PROMPT_TEMPLATES.length}</p>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-0">
                <p className="text-sm font-medium text-muted-foreground">Active</p>
                <p className="mt-1 text-2xl font-bold">
                  {MOCK_PROMPT_TEMPLATES.filter((t) => t.status === "active").length}
                </p>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-0">
                <p className="text-sm font-medium text-muted-foreground">Avg Tokens</p>
                <p className="mt-1 text-2xl font-bold">
                  {Math.round(
                    MOCK_PROMPT_TEMPLATES.reduce((s, t) => s + t.tokens, 0) /
                      MOCK_PROMPT_TEMPLATES.length
                  ).toLocaleString()}
                </p>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-0">
                <p className="text-sm font-medium text-muted-foreground">Models Used</p>
                <p className="mt-1 text-2xl font-bold">
                  {new Set(MOCK_PROMPT_TEMPLATES.map((t) => t.model)).size}
                </p>
              </CardContent>
            </Card>
          </div>

          {/* Prompt templates table */}
          <DataTable
            columns={promptColumns}
            data={MOCK_PROMPT_TEMPLATES}
            searchKey="name"
            searchPlaceholder="Search templates..."
          />
        </TabsContent>

        {/* ----------------------------------------------------------------- */}
        {/* Tab 4: Usage & Cost                                               */}
        {/* ----------------------------------------------------------------- */}
        <TabsContent value="usage" className="space-y-6 mt-4">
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
                    href="https://docs.apiloom.io/ai/budgets"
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

          {/* Cost Breakdown (lazy-loaded with Recharts) */}
          <div>
            <h2 className="mb-4 text-lg font-semibold">Cost Breakdown</h2>
            <CostBreakdownSection />
          </div>

          {/* Token Usage Trend (lazy-loaded with Recharts) */}
          <TokenTrendSection />

          {/* Top Consumers */}
          <div>
            <h2 className="mb-4 text-lg font-semibold">Top Consumers by Token Usage</h2>
            <DataTable
              columns={consumerColumns}
              data={MOCK_TOP_CONSUMERS}
              searchKey="name"
              searchPlaceholder="Search consumers..."
            />
          </div>
        </TabsContent>
      </Tabs>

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
