"use client"

import * as React from "react"
import { type ColumnDef } from "@tanstack/react-table"
import { AlertCircle, RefreshCw, Search, X } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { DataTable, DataTableColumnHeader } from "@/components/ui/data-table"
import { cn } from "@/lib/utils"
import { useRequestLogs, useRoutes, useConsumers } from "@/lib/api/hooks"
import type { RequestLog } from "@/lib/api/types"
import { LogDetailSheet } from "./log-detail-sheet"

// ---------------------------------------------------------------------------
// Column definitions
// ---------------------------------------------------------------------------

function statusVariant(code: number) {
  if (code >= 200 && code < 300) return "success" as const
  if (code >= 400 && code < 500) return "warning" as const
  return "error" as const
}

function latencyColor(ms: number) {
  if (ms < 100) return "text-emerald-400"
  if (ms < 500) return "text-amber-400"
  return "text-red-400"
}

function methodColor(method: string) {
  const colors: Record<string, string> = {
    GET: "text-emerald-400",
    POST: "text-blue-400",
    PUT: "text-amber-400",
    PATCH: "text-orange-400",
    DELETE: "text-red-400",
  }
  return colors[method.toUpperCase()] ?? "text-muted-foreground"
}

const columns: ColumnDef<RequestLog>[] = [
  {
    accessorKey: "timestamp",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Time" />,
    cell: ({ row }) => {
      const d = new Date(row.original.timestamp)
      return (
        <span className="text-xs text-muted-foreground whitespace-nowrap">
          {d.toLocaleTimeString()}
        </span>
      )
    },
  },
  {
    accessorKey: "method",
    header: "Method",
    cell: ({ row }) => (
      <span className={cn("font-mono text-xs font-bold", methodColor(row.original.method))}>
        {row.original.method}
      </span>
    ),
  },
  {
    accessorKey: "path",
    header: "Path",
    cell: ({ row }) => (
      <span className="font-mono text-xs truncate max-w-[200px] block">
        {row.original.path}
      </span>
    ),
  },
  {
    accessorKey: "status",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Status" />,
    cell: ({ row }) => (
      <Badge variant={statusVariant(row.original.status)}>
        {row.original.status}
      </Badge>
    ),
  },
  {
    accessorKey: "latency_ms",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Latency" />,
    cell: ({ row }) => (
      <span className={cn("font-mono text-xs", latencyColor(row.original.latency_ms))}>
        {row.original.latency_ms}ms
      </span>
    ),
  },
  {
    accessorKey: "route_name",
    header: "Route",
    cell: ({ row }) => (
      <span className="text-xs">{row.original.route_name ?? "-"}</span>
    ),
  },
  {
    accessorKey: "consumer_name",
    header: "Consumer",
    cell: ({ row }) => (
      <span className="text-xs text-muted-foreground">
        {row.original.consumer_name ?? "-"}
      </span>
    ),
  },
]

// ---------------------------------------------------------------------------
// Filter types
// ---------------------------------------------------------------------------

type StatusFilter = "ALL" | "2xx" | "3xx" | "4xx" | "5xx"
type LatencyFilter = "ALL" | "fast" | "normal" | "slow" | "very-slow"
type TimeRange = "ALL" | "15m" | "1h" | "6h" | "24h" | "7d"

const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"] as const

function timeRangeToDate(range: TimeRange): Date | null {
  if (range === "ALL") return null
  const now = new Date()
  const offsets: Record<string, number> = {
    "15m": 15 * 60 * 1000,
    "1h": 60 * 60 * 1000,
    "6h": 6 * 60 * 60 * 1000,
    "24h": 24 * 60 * 60 * 1000,
    "7d": 7 * 24 * 60 * 60 * 1000,
  }
  return new Date(now.getTime() - (offsets[range] ?? 0))
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function TableSkeleton() {
  return (
    <div className="space-y-3">
      {Array.from({ length: 8 }).map((_, i) => (
        <div
          key={i}
          className="flex items-center gap-4 rounded-lg border border-border p-3"
        >
          <div className="h-4 w-16 animate-pulse rounded bg-muted" />
          <div className="h-4 w-10 animate-pulse rounded bg-muted" />
          <div className="h-4 w-36 animate-pulse rounded bg-muted" />
          <div className="h-4 w-10 animate-pulse rounded bg-muted" />
          <div className="h-4 w-12 animate-pulse rounded bg-muted" />
          <div className="h-4 w-20 animate-pulse rounded bg-muted" />
          <div className="ml-auto h-4 w-16 animate-pulse rounded bg-muted" />
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Toggle pill component for method filters
// ---------------------------------------------------------------------------

function MethodPill({
  method,
  active,
  onClick,
}: {
  method: string
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "rounded-md px-2.5 py-1 text-xs font-mono font-bold transition-colors",
        active
          ? cn("bg-muted ring-1 ring-ring/30", methodColor(method))
          : "text-muted-foreground hover:text-foreground hover:bg-muted/50"
      )}
    >
      {method}
    </button>
  )
}

// ---------------------------------------------------------------------------
// Logs Page
// ---------------------------------------------------------------------------

export default function LogsPage() {
  // Filters
  const [searchQuery, setSearchQuery] = React.useState("")
  const [methodFilters, setMethodFilters] = React.useState<Set<string>>(new Set())
  const [statusFilter, setStatusFilter] = React.useState<StatusFilter>("ALL")
  const [latencyFilter, setLatencyFilter] = React.useState<LatencyFilter>("ALL")
  const [timeRange, setTimeRange] = React.useState<TimeRange>("ALL")
  const [routeFilter, setRouteFilter] = React.useState("")
  const [consumerFilter, setConsumerFilter] = React.useState("")

  // Detail sheet
  const [selectedLog, setSelectedLog] = React.useState<RequestLog | null>(null)

  // Fetch routes and consumers for filter dropdowns
  const { data: routesData } = useRoutes({ limit: 100 })
  const { data: consumersData } = useConsumers({ limit: 100 })

  const routes = routesData?.data ?? []
  const consumers = consumersData?.data ?? []

  // Build server-side query params (status, route_id, consumer_id, date range)
  const queryParams = React.useMemo(() => {
    const params: Record<string, string | number | undefined> = {
      limit: 200,
    }
    if (statusFilter !== "ALL") params.status = statusFilter
    if (routeFilter) params.route_id = routeFilter
    if (consumerFilter) params.consumer_id = consumerFilter

    const rangeStart = timeRangeToDate(timeRange)
    if (rangeStart) params.start_date = rangeStart.toISOString()

    return params
  }, [statusFilter, routeFilter, consumerFilter, timeRange])

  const { data, isLoading, error, refetch } = useRequestLogs(queryParams)

  // Client-side filtering on top of server results
  const filteredLogs = React.useMemo(() => {
    let logs = data?.data ?? []

    // Search filter: path, request_id, consumer_name, ip
    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase()
      logs = logs.filter((log) => {
        return (
          log.path.toLowerCase().includes(q) ||
          (log.request_id?.toLowerCase().includes(q) ?? false) ||
          (log.consumer_name?.toLowerCase().includes(q) ?? false) ||
          (log.ip?.toLowerCase().includes(q) ?? false)
        )
      })
    }

    // Method filter
    if (methodFilters.size > 0) {
      logs = logs.filter((log) => methodFilters.has(log.method.toUpperCase()))
    }

    // Status filter (client-side reinforcement in case server doesn't filter)
    if (statusFilter !== "ALL") {
      const base = parseInt(statusFilter.charAt(0), 10) * 100
      logs = logs.filter((log) => log.status >= base && log.status < base + 100)
    }

    // Latency filter
    if (latencyFilter !== "ALL") {
      logs = logs.filter((log) => {
        const ms = log.latency_ms
        switch (latencyFilter) {
          case "fast":
            return ms < 50
          case "normal":
            return ms >= 50 && ms < 200
          case "slow":
            return ms >= 200 && ms < 1000
          case "very-slow":
            return ms >= 1000
          default:
            return true
        }
      })
    }

    return logs
  }, [data, searchQuery, methodFilters, statusFilter, latencyFilter])

  // Check if any filter is active
  const hasActiveFilters =
    searchQuery !== "" ||
    methodFilters.size > 0 ||
    statusFilter !== "ALL" ||
    latencyFilter !== "ALL" ||
    timeRange !== "ALL" ||
    routeFilter !== "" ||
    consumerFilter !== ""

  const activeFilterCount = [
    searchQuery !== "",
    methodFilters.size > 0,
    statusFilter !== "ALL",
    latencyFilter !== "ALL",
    timeRange !== "ALL",
    routeFilter !== "",
    consumerFilter !== "",
  ].filter(Boolean).length

  function clearFilters() {
    setSearchQuery("")
    setMethodFilters(new Set())
    setStatusFilter("ALL")
    setLatencyFilter("ALL")
    setTimeRange("ALL")
    setRouteFilter("")
    setConsumerFilter("")
  }

  function toggleMethod(method: string) {
    setMethodFilters((prev) => {
      const next = new Set(prev)
      if (next.has(method)) {
        next.delete(method)
      } else {
        next.add(method)
      }
      return next
    })
  }

  // Custom row click handler
  const columnsWithClick = React.useMemo(() => {
    return columns.map((col) => ({
      ...col,
      cell: (info: Parameters<Extract<ColumnDef<RequestLog>["cell"], (...args: never[]) => unknown>>[0]) => {
        const original = typeof col.cell === "function" ? col.cell(info) : null
        return (
          <div
            className="cursor-pointer"
            onClick={() => setSelectedLog(info.row.original)}
          >
            {original}
          </div>
        )
      },
    })) as ColumnDef<RequestLog>[]
  }, [])

  return (
    <div className="space-y-4">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Request Logs</h1>
          <p className="text-muted-foreground">
            Debug and inspect API requests
          </p>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => refetch()}
        >
          <RefreshCw className="mr-2 h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>

      {/* Filter bar */}
      <div className="space-y-3 rounded-lg border border-border bg-card p-3">
        {/* Row 1: Search + Time range + Clear */}
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative flex-1 min-w-[200px] max-w-sm">
            <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="Search path, request ID, consumer, IP..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="h-8 pl-8 text-sm"
            />
          </div>

          <Select value={timeRange} onValueChange={(v) => setTimeRange(v as TimeRange)}>
            <SelectTrigger size="sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">All Time</SelectItem>
              <SelectItem value="15m">Last 15 min</SelectItem>
              <SelectItem value="1h">Last 1 hour</SelectItem>
              <SelectItem value="6h">Last 6 hours</SelectItem>
              <SelectItem value="24h">Last 24 hours</SelectItem>
              <SelectItem value="7d">Last 7 days</SelectItem>
            </SelectContent>
          </Select>

          {hasActiveFilters && (
            <Button variant="ghost" size="sm" onClick={clearFilters} className="h-7 gap-1">
              <X className="h-3 w-3" />
              Clear all
              {activeFilterCount > 1 && (
                <Badge variant="secondary" className="ml-0.5 h-4 px-1 text-[10px]">
                  {activeFilterCount}
                </Badge>
              )}
            </Button>
          )}

          <span className="ml-auto text-xs text-muted-foreground tabular-nums">
            {filteredLogs.length} {filteredLogs.length === 1 ? "entry" : "entries"}
            {hasActiveFilters && (data?.data?.length ?? 0) !== filteredLogs.length && (
              <span className="text-muted-foreground/60">
                {" "}of {data?.data?.length ?? 0}
              </span>
            )}
          </span>
        </div>

        {/* Row 2: Method pills + Status + Latency */}
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground mr-1">Method</span>
          <div className="flex items-center gap-1">
            {HTTP_METHODS.map((method) => (
              <MethodPill
                key={method}
                method={method}
                active={methodFilters.has(method)}
                onClick={() => toggleMethod(method)}
              />
            ))}
          </div>

          <div className="mx-2 h-5 w-px bg-border" />

          <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v as StatusFilter)}>
            <SelectTrigger size="sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">All Statuses</SelectItem>
              <SelectItem value="2xx">2xx Success</SelectItem>
              <SelectItem value="3xx">3xx Redirect</SelectItem>
              <SelectItem value="4xx">4xx Client Error</SelectItem>
              <SelectItem value="5xx">5xx Server Error</SelectItem>
            </SelectContent>
          </Select>

          <Select value={latencyFilter} onValueChange={(v) => setLatencyFilter(v as LatencyFilter)}>
            <SelectTrigger size="sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">All Latency</SelectItem>
              <SelectItem value="fast">Fast (&lt;50ms)</SelectItem>
              <SelectItem value="normal">Normal (50-200ms)</SelectItem>
              <SelectItem value="slow">Slow (200ms-1s)</SelectItem>
              <SelectItem value="very-slow">Very Slow (&gt;1s)</SelectItem>
            </SelectContent>
          </Select>
        </div>

        {/* Row 3: Route + Consumer filters (only show if data available) */}
        {(routes.length > 0 || consumers.length > 0) && (
          <div className="flex flex-wrap items-center gap-2">
            {routes.length > 0 && (
              <Select value={routeFilter || "ALL"} onValueChange={(v) => setRouteFilter(v === "ALL" || !v ? "" : v)}>
                <SelectTrigger size="sm">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">All Routes</SelectItem>
                  {routes.map((route) => (
                    <SelectItem key={route.id} value={route.id}>
                      {route.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}

            {consumers.length > 0 && (
              <Select value={consumerFilter || "ALL"} onValueChange={(v) => setConsumerFilter(v === "ALL" || !v ? "" : v)}>
                <SelectTrigger size="sm">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">All Consumers</SelectItem>
                  {consumers.map((consumer) => (
                    <SelectItem key={consumer.id} value={consumer.id}>
                      {consumer.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          </div>
        )}
      </div>

      {/* Table */}
      {isLoading ? (
        <TableSkeleton />
      ) : error ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <AlertCircle className="mb-2 h-8 w-8 text-destructive" />
          <p className="text-lg font-medium text-muted-foreground">
            Failed to load request logs
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            {error.detail || "An unexpected error occurred."}
          </p>
          <Button variant="outline" size="sm" className="mt-4" onClick={() => refetch()}>
            <RefreshCw className="mr-2 h-3.5 w-3.5" />
            Retry
          </Button>
        </div>
      ) : filteredLogs.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <p className="text-lg font-medium text-muted-foreground">
            {hasActiveFilters ? "No logs match your filters" : "No request logs yet"}
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            {hasActiveFilters
              ? "Try adjusting your search or filter criteria."
              : "Logs appear when traffic flows through your routes."}
          </p>
          {hasActiveFilters && (
            <Button variant="outline" size="sm" className="mt-4" onClick={clearFilters}>
              Clear Filters
            </Button>
          )}
        </div>
      ) : (
        <DataTable
          columns={columnsWithClick}
          data={filteredLogs}
          pageSize={20}
        />
      )}

      {/* Detail sheet */}
      <LogDetailSheet
        log={selectedLog}
        open={selectedLog !== null}
        onOpenChange={(open) => {
          if (!open) setSelectedLog(null)
        }}
      />
    </div>
  )
}
