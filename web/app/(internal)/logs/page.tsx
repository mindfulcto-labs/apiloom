"use client"

import * as React from "react"
import { type ColumnDef } from "@tanstack/react-table"
import { AlertCircle, RefreshCw, X } from "lucide-react"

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
import { useRequestLogs } from "@/lib/api/hooks"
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
// Filter helpers
// ---------------------------------------------------------------------------

type StatusFilter = "ALL" | "2xx" | "4xx" | "5xx"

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
// Logs Page
// ---------------------------------------------------------------------------

export default function LogsPage() {
  // Filters
  const [statusFilter, setStatusFilter] = React.useState<StatusFilter>("ALL")
  const [routeFilter, setRouteFilter] = React.useState("")

  // Detail sheet
  const [selectedLog, setSelectedLog] = React.useState<RequestLog | null>(null)

  // Build query params
  const queryParams = React.useMemo(() => {
    const params: Record<string, string | number | undefined> = {
      limit: 50,
    }
    if (statusFilter === "2xx") params.status = "2xx"
    else if (statusFilter === "4xx") params.status = "4xx"
    else if (statusFilter === "5xx") params.status = "5xx"
    if (routeFilter) params.route_id = routeFilter
    return params
  }, [statusFilter, routeFilter])

  const { data, isLoading, error, refetch } = useRequestLogs(queryParams)

  const logs = data?.data ?? []

  const hasActiveFilters = statusFilter !== "ALL" || routeFilter !== ""

  function clearFilters() {
    setStatusFilter("ALL")
    setRouteFilter("")
  }

  // Custom row click handler -- we wrap the DataTable and intercept clicks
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
    <div className="space-y-6">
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
      <div className="flex flex-wrap items-center gap-2">
        <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v as StatusFilter)}>
          <SelectTrigger size="sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="ALL">All Statuses</SelectItem>
            <SelectItem value="2xx">2xx Success</SelectItem>
            <SelectItem value="4xx">4xx Client Error</SelectItem>
            <SelectItem value="5xx">5xx Server Error</SelectItem>
          </SelectContent>
        </Select>

        <Input
          placeholder="Filter by route..."
          value={routeFilter}
          onChange={(e) => setRouteFilter(e.target.value)}
          className="h-7 w-48"
        />

        {hasActiveFilters && (
          <Button variant="ghost" size="sm" onClick={clearFilters}>
            <X className="mr-1 h-3 w-3" />
            Clear Filters
          </Button>
        )}

        <span className="ml-auto text-xs text-muted-foreground">
          {logs.length} entries
        </span>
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
      ) : logs.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <p className="text-lg font-medium text-muted-foreground">
            No request logs yet
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Logs appear when traffic flows through your routes.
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
          data={logs}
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
