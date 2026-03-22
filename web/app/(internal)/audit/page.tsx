"use client"

import * as React from "react"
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
import { cn } from "@/lib/utils"
import { useAuditLog } from "@/lib/api/hooks"
import type { AuditEntry } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function actionDotColor(action: string) {
  switch (action) {
    case "created":
    case "enabled":
      return "bg-emerald-500"
    case "updated":
      return "bg-blue-500"
    case "deleted":
    case "revoked":
      return "bg-red-500"
    case "disabled":
    case "rotated":
      return "bg-amber-500"
    default:
      return "bg-muted-foreground"
  }
}

function actionBadgeVariant(action: string) {
  switch (action) {
    case "created":
    case "enabled":
      return "success" as const
    case "updated":
      return "info" as const
    case "deleted":
    case "revoked":
      return "error" as const
    case "disabled":
    case "rotated":
      return "warning" as const
    default:
      return "secondary" as const
  }
}

function initials(name: string) {
  return name
    .split(" ")
    .map((n) => n[0])
    .join("")
    .toUpperCase()
    .slice(0, 2)
}

function getDateLabel(date: Date) {
  const now = new Date()
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const yesterday = new Date(today.getTime() - 86400000)
  const entryDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())

  if (entryDate.getTime() === today.getTime()) return "Today"
  if (entryDate.getTime() === yesterday.getTime()) return "Yesterday"
  return date.toLocaleDateString("en-US", {
    month: "long",
    day: "numeric",
    year: "numeric",
  })
}

function formatRelativeTime(dateStr: string) {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return "just now"
  if (mins < 60) return `${mins}m ago`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h ago`
  const days = Math.floor(hrs / 24)
  return `${days}d ago`
}

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const ACTION_OPTIONS = [
  { value: "ALL", label: "All Actions" },
  { value: "created", label: "Created" },
  { value: "updated", label: "Updated" },
  { value: "deleted", label: "Deleted" },
  { value: "enabled", label: "Enabled" },
  { value: "disabled", label: "Disabled" },
  { value: "rotated", label: "Rotated" },
  { value: "revoked", label: "Revoked" },
] as const

const RESOURCE_TYPE_OPTIONS = [
  { value: "ALL", label: "All Resources" },
  { value: "route", label: "Route" },
  { value: "backend", label: "Backend" },
  { value: "consumer", label: "Consumer" },
  { value: "api_key", label: "API Key" },
  { value: "ai_model", label: "AI Model" },
  { value: "token_budget", label: "Token Budget" },
  { value: "webhook", label: "Webhook" },
  { value: "environment", label: "Environment" },
] as const

// ---------------------------------------------------------------------------
// Group entries by date
// ---------------------------------------------------------------------------

function groupByDate(entries: AuditEntry[]): Map<string, AuditEntry[]> {
  const groups = new Map<string, AuditEntry[]>()
  for (const entry of entries) {
    const label = getDateLabel(new Date(entry.timestamp))
    const existing = groups.get(label) ?? []
    existing.push(entry)
    groups.set(label, existing)
  }
  return groups
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function TimelineSkeleton() {
  return (
    <div className="space-y-4">
      {Array.from({ length: 6 }).map((_, i) => (
        <div key={i} className="flex items-start gap-3">
          <div className="h-8 w-8 animate-pulse rounded-full bg-muted" />
          <div className="flex-1 space-y-2">
            <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
            <div className="h-3 w-1/3 animate-pulse rounded bg-muted" />
          </div>
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Audit Page
// ---------------------------------------------------------------------------

type TimeFilter = "24h" | "7d" | "30d"

export default function AuditPage() {
  // Filters
  const [timeFilter, setTimeFilter] = React.useState<TimeFilter>("7d")
  const [searchQuery, setSearchQuery] = React.useState("")
  const [actionFilter, setActionFilter] = React.useState("ALL")
  const [resourceTypeFilter, setResourceTypeFilter] = React.useState("ALL")
  const [visibleCount, setVisibleCount] = React.useState(15)

  // Debounced search to avoid hammering API on every keystroke
  const [debouncedSearch, setDebouncedSearch] = React.useState("")
  React.useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(searchQuery), 300)
    return () => clearTimeout(timer)
  }, [searchQuery])

  // Reset visible count when filters change
  React.useEffect(() => {
    setVisibleCount(15)
  }, [debouncedSearch, actionFilter, resourceTypeFilter, timeFilter])

  const startDate = React.useMemo(() => {
    const rangeMs: Record<TimeFilter, number> = {
      "24h": 24 * 60 * 60_000,
      "7d": 7 * 24 * 60 * 60_000,
      "30d": 30 * 24 * 60 * 60_000,
    }
    return new Date(Date.now() - rangeMs[timeFilter]).toISOString()
  }, [timeFilter])

  const queryParams = React.useMemo(() => {
    const params: Record<string, string | number | undefined> = {
      limit: 50,
      start_date: startDate,
    }
    if (debouncedSearch) params.search = debouncedSearch
    if (actionFilter !== "ALL") params.action = actionFilter
    if (resourceTypeFilter !== "ALL") params.resource_type = resourceTypeFilter
    return params
  }, [startDate, debouncedSearch, actionFilter, resourceTypeFilter])

  const { data, isLoading, error, refetch } = useAuditLog(queryParams)

  const entries = data?.data ?? []
  const visibleEntries = entries.slice(0, visibleCount)
  const hasMore = visibleCount < entries.length
  const grouped = groupByDate(visibleEntries)

  const hasActiveFilters =
    searchQuery !== "" || actionFilter !== "ALL" || resourceTypeFilter !== "ALL"

  function clearFilters() {
    setSearchQuery("")
    setActionFilter("ALL")
    setResourceTypeFilter("ALL")
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Audit Log</h1>
          <p className="text-muted-foreground">
            Track who changed what and when
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => refetch()}
          >
            <RefreshCw className="mr-2 h-3.5 w-3.5" />
            Refresh
          </Button>
        </div>
      </div>

      {/* Search and filter bar */}
      <div className="flex flex-wrap items-center gap-2">
        {/* Search input */}
        <div className="relative flex-1 min-w-[200px] max-w-sm">
          <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search by actor, resource, details..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-8 h-8"
          />
        </div>

        {/* Action filter */}
        <Select value={actionFilter} onValueChange={(v) => setActionFilter(v ?? "ALL")}>
          <SelectTrigger size="sm" className="w-[140px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {ACTION_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Resource type filter */}
        <Select value={resourceTypeFilter} onValueChange={(v) => setResourceTypeFilter(v ?? "ALL")}>
          <SelectTrigger size="sm" className="w-[150px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {RESOURCE_TYPE_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Time filter */}
        <Select value={timeFilter} onValueChange={(v) => setTimeFilter(v as TimeFilter)}>
          <SelectTrigger size="sm" className="w-[120px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="24h">Last 24h</SelectItem>
            <SelectItem value="7d">Last 7 days</SelectItem>
            <SelectItem value="30d">Last 30 days</SelectItem>
          </SelectContent>
        </Select>

        {/* Clear filters */}
        {hasActiveFilters && (
          <Button variant="ghost" size="sm" onClick={clearFilters}>
            <X className="mr-1 h-3 w-3" />
            Clear
          </Button>
        )}

        {/* Entry count */}
        <span className="ml-auto text-xs text-muted-foreground">
          {entries.length} {entries.length === 1 ? "event" : "events"}
        </span>
      </div>

      {/* Timeline */}
      {isLoading ? (
        <TimelineSkeleton />
      ) : error ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <AlertCircle className="mb-2 h-8 w-8 text-destructive" />
          <p className="text-lg font-medium text-muted-foreground">
            Failed to load audit events
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            {error.detail || "An unexpected error occurred."}
          </p>
          <Button variant="outline" size="sm" className="mt-4" onClick={() => refetch()}>
            <RefreshCw className="mr-2 h-3.5 w-3.5" />
            Retry
          </Button>
        </div>
      ) : entries.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          {hasActiveFilters ? (
            <>
              <Search className="mb-2 h-8 w-8 text-muted-foreground" />
              <p className="text-lg font-medium text-muted-foreground">
                No matching events
              </p>
              <p className="mt-1 text-sm text-muted-foreground">
                Try adjusting your search or filters.
              </p>
              <Button variant="outline" size="sm" className="mt-4" onClick={clearFilters}>
                Clear Filters
              </Button>
            </>
          ) : (
            <>
              <p className="text-lg font-medium text-muted-foreground">
                No audit events yet
              </p>
              <p className="mt-1 text-sm text-muted-foreground">
                Events appear as changes are made to your gateway configuration.
              </p>
            </>
          )}
        </div>
      ) : (
        <div className="space-y-6">
          {Array.from(grouped.entries()).map(([dateLabel, groupEntries]) => (
            <div key={dateLabel}>
              {/* Date separator */}
              <div className="sticky top-0 z-10 mb-3 flex items-center gap-3">
                <span className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {dateLabel}
                </span>
                <div className="h-px flex-1 bg-border" />
              </div>

              {/* Entries */}
              <div className="relative ml-4 space-y-0">
                {/* Vertical line */}
                <div className="absolute left-[15px] top-2 bottom-2 w-px bg-border" />

                {groupEntries.map((entry) => (
                  <div key={entry.id} className="relative flex items-start gap-3 pb-4">
                    {/* Colored dot */}
                    <div className="relative z-10 flex h-8 w-8 shrink-0 items-center justify-center">
                      <div
                        className={cn(
                          "h-3 w-3 rounded-full ring-4 ring-background",
                          actionDotColor(entry.action)
                        )}
                      />
                    </div>

                    {/* Content */}
                    <div className="flex-1 min-w-0 pt-0.5">
                      <div className="flex items-start gap-2 flex-wrap">
                        {/* Avatar */}
                        <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-muted text-[10px] font-medium">
                          {initials(entry.actor_name || entry.actor_email || "?")}
                        </div>

                        {/* Description */}
                        <p className="text-sm flex-1 min-w-0">
                          <span className="font-medium">{entry.actor_email}</span>{" "}
                          <Badge variant={actionBadgeVariant(entry.action)} className="mx-0.5">
                            {entry.action}
                          </Badge>{" "}
                          <span className="text-muted-foreground">
                            {entry.resource_type.replace("_", " ")}
                          </span>{" "}
                          <span className="font-mono text-xs">{entry.resource_name}</span>
                        </p>

                        {/* Timestamp */}
                        <span className="shrink-0 text-xs text-muted-foreground">
                          {formatRelativeTime(entry.timestamp)}
                        </span>
                      </div>

                      {/* Details */}
                      {entry.details && (
                        <p className="mt-1 text-xs text-muted-foreground pl-8">
                          {entry.details}
                        </p>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ))}

          {/* Load more */}
          {hasMore && (
            <div className="flex justify-center pt-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setVisibleCount((c) => c + 15)}
              >
                Load more ({entries.length - visibleCount} remaining)
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
