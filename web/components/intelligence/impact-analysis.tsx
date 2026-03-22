"use client"

import { useEffect, useState } from "react"
import { AlertTriangle, DollarSign, TrendingUp, Users } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  fetchImpactAnalysis,
  type ImpactAnalysisResult,
} from "@/lib/api/intelligence"

// ---------------------------------------------------------------------------
// Effort badge
// ---------------------------------------------------------------------------

function EffortBadge({ effort }: { effort: string }) {
  const variants: Record<string, string> = {
    none: "bg-green-500/10 text-green-600 border-green-500/20",
    low: "bg-blue-500/10 text-blue-600 border-blue-500/20",
    medium: "bg-yellow-500/10 text-yellow-600 border-yellow-500/20",
    high: "bg-red-500/10 text-red-600 border-red-500/20",
  }
  const cls = variants[effort] ?? variants.low
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium capitalize ${cls}`}
    >
      {effort} effort
    </span>
  )
}

// ---------------------------------------------------------------------------
// Node type dot
// ---------------------------------------------------------------------------

const NODE_COLORS: Record<string, string> = {
  route: "#6366f1",
  consumer: "#f59e0b",
  service: "#10b981",
  backend: "#3b82f6",
  agent: "#8b5cf6",
  model: "#ec4899",
  team: "#14b8a6",
}

function typeDot(type: string) {
  const color = NODE_COLORS[type.toLowerCase()] ?? "#94a3b8"
  return (
    <span
      className="inline-block h-2.5 w-2.5 shrink-0 rounded-full"
      style={{ backgroundColor: color }}
    />
  )
}

// ---------------------------------------------------------------------------
// Empty / prompt state
// ---------------------------------------------------------------------------

function EmptyState() {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-3 py-12 text-center">
      <TrendingUp className="h-8 w-8 text-muted-foreground/40" />
      <div>
        <p className="text-sm font-medium text-muted-foreground">No node selected</p>
        <p className="mt-1 text-xs text-muted-foreground/70">
          Enter a node ID to analyse its downstream impact
        </p>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Skeleton loader
// ---------------------------------------------------------------------------

function Skeleton() {
  return (
    <div className="space-y-3 p-4">
      {Array.from({ length: 5 }).map((_, i) => (
        <div key={i} className="flex items-center gap-3 rounded-md border border-border p-3">
          <div className="h-2.5 w-2.5 animate-pulse rounded-full bg-muted" />
          <div className="flex-1 space-y-1.5">
            <div className="h-3 w-32 animate-pulse rounded bg-muted" />
            <div className="h-2 w-20 animate-pulse rounded bg-muted" />
          </div>
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// ImpactAnalysisPanel
// ---------------------------------------------------------------------------

interface Props {
  nodeId: string | null
  onNodeIdChange: (id: string) => void
}

export function ImpactAnalysisPanel({ nodeId, onNodeIdChange }: Props) {
  const [inputValue, setInputValue] = useState(nodeId ?? "")
  const [result, setResult] = useState<ImpactAnalysisResult | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Sync controlled value
  useEffect(() => {
    if (nodeId !== null) setInputValue(nodeId)
  }, [nodeId])

  // Fetch when nodeId changes
  useEffect(() => {
    if (!nodeId) {
      setResult(null)
      return
    }

    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchImpactAnalysis(nodeId)
      .then((data) => {
        if (!cancelled) {
          setResult(data)
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load impact analysis")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [nodeId])

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    const trimmed = inputValue.trim()
    if (trimmed) onNodeIdChange(trimmed)
  }

  return (
    <div className="flex h-full flex-col gap-4">
      {/* Node ID input */}
      <form onSubmit={handleSubmit} className="flex gap-2">
        <input
          value={inputValue}
          onChange={(e) => setInputValue(e.target.value)}
          placeholder="Enter node ID (UUID or name)..."
          className="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/50"
        />
        <button
          type="submit"
          className="rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
        >
          Analyse
        </button>
      </form>

      {/* Content area */}
      {!nodeId ? (
        <EmptyState />
      ) : isLoading ? (
        <Skeleton />
      ) : error ? (
        <div className="flex items-center gap-2 rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
          <AlertTriangle className="h-4 w-4 shrink-0" />
          {error}
        </div>
      ) : result ? (
        <div className="flex flex-1 flex-col gap-4 overflow-y-auto">
          {/* Summary cards */}
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Card className="p-3">
              <div className="flex items-center gap-2 text-muted-foreground">
                <Users className="h-4 w-4" />
                <span className="text-xs">Consumers</span>
              </div>
              <p className="mt-1 text-2xl font-bold">{result.consumer_count}</p>
            </Card>
            <Card className="p-3">
              <div className="flex items-center gap-2 text-muted-foreground">
                <DollarSign className="h-4 w-4" />
                <span className="text-xs">Revenue at risk</span>
              </div>
              <p className="mt-1 text-2xl font-bold">
                ${result.revenue_at_risk_usd.toLocaleString("en-US", { maximumFractionDigits: 0 })}
              </p>
            </Card>
            <Card className="p-3">
              <div className="flex items-center gap-2 text-muted-foreground">
                <TrendingUp className="h-4 w-4" />
                <span className="text-xs">Affected nodes</span>
              </div>
              <p className="mt-1 text-2xl font-bold">{result.affected_nodes.length}</p>
            </Card>
            <Card className="p-3">
              <div className="flex items-center gap-2 text-muted-foreground">
                <AlertTriangle className="h-4 w-4" />
                <span className="text-xs">Migration effort</span>
              </div>
              <div className="mt-1">
                <EffortBadge effort={result.migration_effort} />
              </div>
            </Card>
          </div>

          {/* Recommendations */}
          {result.recommendations.length > 0 && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">Recommendations</CardTitle>
              </CardHeader>
              <CardContent>
                <ul className="space-y-1.5">
                  {result.recommendations.map((rec, i) => (
                    <li key={i} className="flex items-start gap-2 text-sm">
                      <span className="mt-0.5 text-muted-foreground">-</span>
                      <span>{rec}</span>
                    </li>
                  ))}
                </ul>
              </CardContent>
            </Card>
          )}

          {/* Affected nodes list */}
          {result.affected_nodes.length > 0 && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">Affected Nodes</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                {result.affected_nodes.map((node, i) => (
                  <div
                    key={i}
                    className="flex items-center gap-3 rounded-md border border-border p-2.5"
                  >
                    {typeDot(node.node_type)}
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-sm font-medium">{node.node_label}</div>
                      <div className="flex items-center gap-1.5 text-[10px] text-muted-foreground">
                        <span>{node.node_type}</span>
                        <span>-</span>
                        <span>{node.hops} hop{node.hops !== 1 ? "s" : ""}</span>
                        <span>-</span>
                        <span className="capitalize">{node.relationship}</span>
                      </div>
                    </div>
                    <Badge variant="outline" className="text-[10px]">
                      {node.node_type}
                    </Badge>
                  </div>
                ))}
              </CardContent>
            </Card>
          )}

          {result.affected_nodes.length === 0 && (
            <p className="text-center text-sm text-muted-foreground">
              No downstream dependencies found for this node.
            </p>
          )}
        </div>
      ) : null}
    </div>
  )
}
