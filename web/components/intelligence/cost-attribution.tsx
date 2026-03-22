"use client"

import { useEffect, useState } from "react"
import { BarChart2, DollarSign, RefreshCw } from "lucide-react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  fetchCostPerRequest,
  type CostPerRequestResult,
  type CostPerRequestItem,
} from "@/lib/api/intelligence"

// ---------------------------------------------------------------------------
// Group-by selector
// ---------------------------------------------------------------------------

type GroupBy = "consumer" | "model" | "service"

const GROUP_OPTIONS: { value: GroupBy; label: string }[] = [
  { value: "model", label: "By Model" },
  { value: "consumer", label: "By Consumer" },
  { value: "service", label: "By Service" },
]

// ---------------------------------------------------------------------------
// Skeleton loader
// ---------------------------------------------------------------------------

function Skeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 6 }).map((_, i) => (
        <div key={i} className="flex items-center gap-3 rounded-md border border-border p-3">
          <div className="h-3 w-3 animate-pulse rounded-full bg-muted" />
          <div className="flex-1 space-y-1.5">
            <div className="h-3 w-28 animate-pulse rounded bg-muted" />
            <div className="h-2 w-full animate-pulse rounded bg-muted" />
          </div>
          <div className="h-4 w-16 animate-pulse rounded bg-muted" />
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Bar row
// ---------------------------------------------------------------------------

function CostRow({
  item,
  maxAvg,
}: {
  item: CostPerRequestItem
  maxAvg: number
}) {
  const pct = maxAvg > 0 ? (item.avg_cost_per_request_usd / maxAvg) * 100 : 0
  const formatted = new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 4,
    maximumFractionDigits: 4,
  }).format(item.avg_cost_per_request_usd)
  const total = new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(item.total_cost_usd)

  return (
    <div className="flex items-center gap-3 rounded-md border border-border p-3">
      <div className="min-w-0 flex-1">
        <div className="flex items-center justify-between">
          <span className="truncate text-sm font-medium">{item.group_value}</span>
          <span className="ml-2 shrink-0 font-mono text-sm text-primary">{formatted}</span>
        </div>
        <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-muted">
          <div
            className="h-full rounded-full bg-primary/70 transition-all"
            style={{ width: `${pct}%` }}
          />
        </div>
        <div className="mt-1 flex justify-between text-[10px] text-muted-foreground">
          <span>{item.request_count.toLocaleString()} requests</span>
          <span>Total: {total}</span>
        </div>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// CostAttributionPanel
// ---------------------------------------------------------------------------

export function CostAttributionPanel() {
  const [groupBy, setGroupBy] = useState<GroupBy>("model")
  const [result, setResult] = useState<CostPerRequestResult | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function load(gBy: GroupBy) {
    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchCostPerRequest(gBy)
      .then((data) => {
        if (!cancelled) {
          setResult(data)
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load cost data")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }

  useEffect(() => {
    return load(groupBy)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [groupBy])

  const items: CostPerRequestItem[] = result?.items ?? []
  const maxAvg = items.reduce((m, i) => Math.max(m, i.avg_cost_per_request_usd), 0)
  const grandTotal = items.reduce((s, i) => s + i.total_cost_usd, 0)
  const totalRequests = items.reduce((s, i) => s + i.request_count, 0)

  return (
    <div className="flex h-full flex-col gap-4">
      {/* Controls */}
      <div className="flex items-center justify-between">
        <div className="inline-flex rounded-lg border border-border bg-muted p-0.5">
          {GROUP_OPTIONS.map((opt) => (
            <button
              key={opt.value}
              onClick={() => setGroupBy(opt.value)}
              className={`rounded-md px-3 py-1 text-xs font-medium transition-all ${
                groupBy === opt.value
                  ? "bg-background text-foreground shadow-sm"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>

        <button
          onClick={() => load(groupBy)}
          disabled={isLoading}
          className="flex items-center gap-1.5 rounded-md border border-border px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
        >
          <RefreshCw className={`h-3 w-3 ${isLoading ? "animate-spin" : ""}`} />
          Refresh
        </button>
      </div>

      {/* Summary row */}
      {!isLoading && !error && items.length > 0 && (
        <div className="grid grid-cols-3 gap-3">
          <Card className="p-3">
            <div className="flex items-center gap-2 text-muted-foreground">
              <BarChart2 className="h-4 w-4" />
              <span className="text-xs">Groups</span>
            </div>
            <p className="mt-1 text-xl font-bold">{items.length}</p>
          </Card>
          <Card className="p-3">
            <div className="flex items-center gap-2 text-muted-foreground">
              <DollarSign className="h-4 w-4" />
              <span className="text-xs">Total spend</span>
            </div>
            <p className="mt-1 text-xl font-bold">
              {new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 2 }).format(grandTotal)}
            </p>
          </Card>
          <Card className="p-3">
            <div className="flex items-center gap-2 text-muted-foreground">
              <BarChart2 className="h-4 w-4" />
              <span className="text-xs">Requests</span>
            </div>
            <p className="mt-1 text-xl font-bold">{totalRequests.toLocaleString()}</p>
          </Card>
        </div>
      )}

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        {isLoading ? (
          <Skeleton />
        ) : error ? (
          <div className="rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
            {error}
          </div>
        ) : items.length === 0 ? (
          <Card>
            <CardContent className="flex flex-col items-center justify-center py-12 gap-3">
              <DollarSign className="h-8 w-8 text-muted-foreground/40" />
              <p className="text-sm text-muted-foreground">No cost data available</p>
            </CardContent>
          </Card>
        ) : (
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-sm">
                Cost per request — grouped by {groupBy}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-2">
              {items.map((item, i) => (
                <CostRow key={i} item={item} maxAvg={maxAvg} />
              ))}
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
