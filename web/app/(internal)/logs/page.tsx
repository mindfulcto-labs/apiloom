"use client"

import * as React from "react"
import { type ColumnDef } from "@tanstack/react-table"
import { RefreshCw, X } from "lucide-react"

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
import { LogDetailSheet, type RequestLog } from "./log-detail-sheet"

// ---------------------------------------------------------------------------
// Mock data generator
// TODO: Replace with real logs endpoint when available
// ---------------------------------------------------------------------------

const ROUTES = [
  "/api/v1/users",
  "/api/v1/users/:id",
  "/api/v1/orders",
  "/api/v1/orders/:id",
  "/api/v1/products",
  "/api/v1/products/search",
  "/api/v1/auth/login",
  "/api/v1/auth/refresh",
  "/api/v1/ai/completions",
  "/api/v1/ai/embeddings",
  "/api/v1/health",
  "/api/v1/webhooks",
]

const ROUTE_NAMES = [
  "user-service",
  "user-detail",
  "order-service",
  "order-detail",
  "product-service",
  "product-search",
  "auth-login",
  "auth-refresh",
  "ai-completions",
  "ai-embeddings",
  "healthcheck",
  "webhooks",
]

const CONSUMERS = ["web-app", "mobile-ios", "mobile-android", "partner-acme", "internal-cron", undefined]
const METHODS = ["GET", "GET", "GET", "POST", "POST", "PUT", "PATCH", "DELETE"]
const USER_AGENTS = [
  "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
  "FlexGateway-SDK/1.2.0",
  "curl/8.4.0",
  "PostmanRuntime/7.36.1",
  undefined,
]

const ERROR_MESSAGES = [
  "upstream timeout after 30000ms",
  "rate limit exceeded: 100 req/min",
  "invalid JWT: token expired",
  "backend returned 502 Bad Gateway",
  "request body too large (max 1MB)",
  "circuit breaker open for user-service",
]

let logCounter = 0

function generateMockLog(baseTime: Date): RequestLog {
  logCounter++
  const routeIdx = Math.floor(Math.random() * ROUTES.length)
  const method = METHODS[Math.floor(Math.random() * METHODS.length)]

  // Bias toward 2xx, but include 4xx and 5xx
  const rand = Math.random()
  let statusCode: number
  if (rand < 0.7) statusCode = 200
  else if (rand < 0.8) statusCode = 201
  else if (rand < 0.85) statusCode = 400
  else if (rand < 0.88) statusCode = 401
  else if (rand < 0.91) statusCode = 403
  else if (rand < 0.94) statusCode = 404
  else if (rand < 0.96) statusCode = 429
  else if (rand < 0.98) statusCode = 500
  else statusCode = 502

  const isError = statusCode >= 400
  const latency = isError && statusCode >= 500
    ? Math.floor(Math.random() * 5000 + 500)
    : Math.floor(Math.random() * 300 + 5)

  const consumer = CONSUMERS[Math.floor(Math.random() * CONSUMERS.length)]

  return {
    id: `log-${logCounter}-${Date.now()}`,
    timestamp: baseTime.toISOString(),
    method,
    path: ROUTES[routeIdx],
    status_code: statusCode,
    latency_ms: latency,
    route_name: ROUTE_NAMES[routeIdx],
    consumer_name: consumer,
    request_id: `req-${crypto.randomUUID().slice(0, 8)}`,
    ip: `10.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}`,
    user_agent: USER_AGENTS[Math.floor(Math.random() * USER_AGENTS.length)],
    request_headers: {
      "Content-Type": "application/json",
      Accept: "application/json",
      "X-Request-ID": `req-${crypto.randomUUID().slice(0, 8)}`,
      ...(consumer ? { "X-Consumer": consumer } : {}),
    },
    request_body: method !== "GET" ? { example: "payload", page: 1 } : undefined,
    response_headers: {
      "Content-Type": "application/json",
      "X-RateLimit-Remaining": String(Math.floor(Math.random() * 100)),
      "X-Response-Time": `${latency}ms`,
    },
    response_body: isError
      ? { error: { code: statusCode, message: "Error occurred" } }
      : { data: { id: "abc-123" }, meta: { page: 1 } },
    error: isError ? ERROR_MESSAGES[Math.floor(Math.random() * ERROR_MESSAGES.length)] : undefined,
  }
}

function generateInitialLogs(count: number): RequestLog[] {
  const logs: RequestLog[] = []
  const now = Date.now()
  for (let i = 0; i < count; i++) {
    const offset = Math.floor(Math.random() * 3600000) // within last hour
    logs.push(generateMockLog(new Date(now - offset)))
  }
  return logs.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
}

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
    accessorKey: "status_code",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Status" />,
    cell: ({ row }) => (
      <Badge variant={statusVariant(row.original.status_code)}>
        {row.original.status_code}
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
      <span className="text-xs">{row.original.route_name}</span>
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

type MethodFilter = "ALL" | "GET" | "POST" | "PUT" | "PATCH" | "DELETE"
type StatusFilter = "ALL" | "2xx" | "4xx" | "5xx"
type TimeRange = "15m" | "1h" | "24h" | "7d"

function filterLogs(
  logs: RequestLog[],
  method: MethodFilter,
  status: StatusFilter,
  route: string,
  timeRange: TimeRange,
): RequestLog[] {
  const now = Date.now()
  const rangeMs: Record<TimeRange, number> = {
    "15m": 15 * 60_000,
    "1h": 60 * 60_000,
    "24h": 24 * 60 * 60_000,
    "7d": 7 * 24 * 60 * 60_000,
  }

  return logs.filter((log) => {
    if (method !== "ALL" && log.method !== method) return false
    if (status === "2xx" && (log.status_code < 200 || log.status_code >= 300)) return false
    if (status === "4xx" && (log.status_code < 400 || log.status_code >= 500)) return false
    if (status === "5xx" && log.status_code < 500) return false
    if (route && !log.path.toLowerCase().includes(route.toLowerCase()) && !log.route_name.toLowerCase().includes(route.toLowerCase())) return false
    const logTime = new Date(log.timestamp).getTime()
    if (now - logTime > rangeMs[timeRange]) return false
    return true
  })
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
// Logs Page
// ---------------------------------------------------------------------------

export default function LogsPage() {
  const [logs, setLogs] = React.useState<RequestLog[]>([])
  const [isLoading, setIsLoading] = React.useState(true)
  const [autoRefresh, setAutoRefresh] = React.useState(false)

  // Filters
  const [methodFilter, setMethodFilter] = React.useState<MethodFilter>("ALL")
  const [statusFilter, setStatusFilter] = React.useState<StatusFilter>("ALL")
  const [routeFilter, setRouteFilter] = React.useState("")
  const [timeRange, setTimeRange] = React.useState<TimeRange>("1h")

  // Detail sheet
  const [selectedLog, setSelectedLog] = React.useState<RequestLog | null>(null)

  // Initial load
  React.useEffect(() => {
    const timer = setTimeout(() => {
      setLogs(generateInitialLogs(40))
      setIsLoading(false)
    }, 600)
    return () => clearTimeout(timer)
  }, [])

  // Auto-refresh
  React.useEffect(() => {
    if (!autoRefresh) return
    const interval = setInterval(() => {
      setLogs((prev) => [generateMockLog(new Date()), ...prev])
    }, 3000)
    return () => clearInterval(interval)
  }, [autoRefresh])

  const filteredLogs = React.useMemo(
    () => filterLogs(logs, methodFilter, statusFilter, routeFilter, timeRange),
    [logs, methodFilter, statusFilter, routeFilter, timeRange]
  )

  const hasActiveFilters =
    methodFilter !== "ALL" || statusFilter !== "ALL" || routeFilter !== "" || timeRange !== "1h"

  function clearFilters() {
    setMethodFilter("ALL")
    setStatusFilter("ALL")
    setRouteFilter("")
    setTimeRange("1h")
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
          variant={autoRefresh ? "default" : "outline"}
          size="sm"
          onClick={() => setAutoRefresh(!autoRefresh)}
        >
          <RefreshCw className={cn("mr-2 h-3.5 w-3.5", autoRefresh && "animate-spin")} />
          {autoRefresh ? "Live" : "Auto-refresh"}
        </Button>
      </div>

      {/* Filter bar */}
      <div className="flex flex-wrap items-center gap-2">
        <Select value={methodFilter} onValueChange={(v) => setMethodFilter(v as MethodFilter)}>
          <SelectTrigger size="sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="ALL">All Methods</SelectItem>
            <SelectItem value="GET">GET</SelectItem>
            <SelectItem value="POST">POST</SelectItem>
            <SelectItem value="PUT">PUT</SelectItem>
            <SelectItem value="PATCH">PATCH</SelectItem>
            <SelectItem value="DELETE">DELETE</SelectItem>
          </SelectContent>
        </Select>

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

        <Select value={timeRange} onValueChange={(v) => setTimeRange(v as TimeRange)}>
          <SelectTrigger size="sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="15m">Last 15m</SelectItem>
            <SelectItem value="1h">Last 1h</SelectItem>
            <SelectItem value="24h">Last 24h</SelectItem>
            <SelectItem value="7d">Last 7d</SelectItem>
          </SelectContent>
        </Select>

        {hasActiveFilters && (
          <Button variant="ghost" size="sm" onClick={clearFilters}>
            <X className="mr-1 h-3 w-3" />
            Clear Filters
          </Button>
        )}

        <span className="ml-auto text-xs text-muted-foreground">
          {filteredLogs.length} entries
        </span>
      </div>

      {/* Table */}
      {isLoading ? (
        <TableSkeleton />
      ) : filteredLogs.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <p className="text-lg font-medium text-muted-foreground">
            No logs match your filters
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Try adjusting the time range or clearing filters.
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
