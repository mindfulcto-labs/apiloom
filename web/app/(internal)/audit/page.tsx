"use client"

import * as React from "react"
import {
  AlertCircle,
  Bot,
  ChevronDown,
  ChevronRight,
  Clock,
  Copy,
  Globe,
  Monitor,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Server,
  Shield,
  ShieldOff,
  Trash2,
  User,
  X,
  Pencil,
  Key,
  Zap,
} from "lucide-react"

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

function actionIcon(action: string) {
  switch (action) {
    case "created":
      return Plus
    case "updated":
      return Pencil
    case "deleted":
      return Trash2
    case "enabled":
      return Shield
    case "disabled":
      return ShieldOff
    case "rotated":
      return RotateCcw
    case "revoked":
      return Key
    default:
      return Zap
  }
}

function resourceIcon(resourceType: string) {
  switch (resourceType) {
    case "route":
      return Globe
    case "consumer":
      return User
    case "api_key":
      return Key
    case "ai_model":
      return Bot
    case "plugin":
      return Zap
    case "webhook":
      return Monitor
    case "environment":
      return Server
    case "backend":
      return Server
    default:
      return Globe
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

function formatTimestamp(dateStr: string) {
  const d = new Date(dateStr)
  return d.toLocaleString("en-US", {
    weekday: "short",
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  })
}

function guessActorType(entry: AuditEntry): "user" | "agent" | "system" {
  const name = (entry.actor_name || "").toLowerCase()
  const email = (entry.actor_email || "").toLowerCase()
  if (
    name.includes("system") ||
    email.includes("system") ||
    name === "scheduler" ||
    email === ""
  ) {
    return "system"
  }
  if (
    name.includes("agent") ||
    name.includes("bot") ||
    email.includes("agent") ||
    email.includes("bot")
  ) {
    return "agent"
  }
  return "user"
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
  { value: "plugin", label: "Plugin" },
  { value: "webhook", label: "Webhook" },
  { value: "environment", label: "Environment" },
] as const

const ACTOR_TYPE_OPTIONS = [
  { value: "ALL", label: "All Actors" },
  { value: "user", label: "User" },
  { value: "agent", label: "Agent" },
  { value: "system", label: "System" },
] as const

type TimeFilter = "1h" | "6h" | "24h" | "7d" | "30d"

const TIME_OPTIONS: { value: TimeFilter; label: string }[] = [
  { value: "1h", label: "Last 1h" },
  { value: "6h", label: "Last 6h" },
  { value: "24h", label: "Last 24h" },
  { value: "7d", label: "Last 7d" },
  { value: "30d", label: "Last 30d" },
]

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
// Expanded Detail View
// ---------------------------------------------------------------------------

function EntryDetail({ entry }: { entry: AuditEntry }) {
  const [copied, setCopied] = React.useState(false)
  const actorType = guessActorType(entry)

  function copyJson() {
    navigator.clipboard.writeText(JSON.stringify(entry, null, 2))
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  // Attempt to parse details as JSON for pretty display
  let parsedDetails: Record<string, unknown> | null = null
  if (entry.details) {
    try {
      const parsed = JSON.parse(entry.details)
      if (typeof parsed === "object" && parsed !== null) {
        parsedDetails = parsed as Record<string, unknown>
      }
    } catch {
      // Not JSON, render as plain text
    }
  }

  return (
    <div className="mt-2 ml-8 rounded-lg border border-border bg-muted/30 p-4 text-sm space-y-3">
      {/* Top row: metadata grid */}
      <div className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3">
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Timestamp
          </span>
          <p className="mt-0.5 flex items-center gap-1.5 text-sm">
            <Clock className="h-3.5 w-3.5 text-muted-foreground" />
            {formatTimestamp(entry.timestamp)}
          </p>
        </div>
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Actor
          </span>
          <p className="mt-0.5 flex items-center gap-1.5 text-sm">
            {actorType === "system" ? (
              <Server className="h-3.5 w-3.5 text-muted-foreground" />
            ) : actorType === "agent" ? (
              <Bot className="h-3.5 w-3.5 text-muted-foreground" />
            ) : (
              <User className="h-3.5 w-3.5 text-muted-foreground" />
            )}
            <span>{entry.actor_name || entry.actor_email}</span>
            <Badge variant="outline" className="ml-1 text-[10px]">
              {actorType}
            </Badge>
          </p>
        </div>
        {entry.ip && (
          <div>
            <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
              IP Address
            </span>
            <p className="mt-0.5 flex items-center gap-1.5 font-mono text-sm">
              <Globe className="h-3.5 w-3.5 text-muted-foreground" />
              {entry.ip}
            </p>
          </div>
        )}
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Action
          </span>
          <p className="mt-0.5">
            <Badge variant={actionBadgeVariant(entry.action)}>{entry.action}</Badge>
          </p>
        </div>
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Resource
          </span>
          <p className="mt-0.5 text-sm">
            <span className="text-muted-foreground">{entry.resource_type.replace("_", " ")}</span>
            {" / "}
            <span className="font-mono">{entry.resource_name}</span>
          </p>
        </div>
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Event ID
          </span>
          <p className="mt-0.5 font-mono text-xs text-muted-foreground">{entry.id}</p>
        </div>
      </div>

      {/* Details section */}
      {entry.details && (
        <div>
          <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
            Details
          </span>
          {parsedDetails ? (
            <pre className="mt-1 max-h-48 overflow-auto rounded-md bg-background p-3 text-xs font-mono border border-border">
              {JSON.stringify(parsedDetails, null, 2)}
            </pre>
          ) : (
            <p className="mt-1 text-sm text-muted-foreground">{entry.details}</p>
          )}
        </div>
      )}

      {/* Copy JSON */}
      <div className="flex justify-end">
        <Button variant="ghost" size="sm" onClick={copyJson} className="text-xs">
          <Copy className="mr-1.5 h-3 w-3" />
          {copied ? "Copied" : "Copy JSON"}
        </Button>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Filter Pill (for active filter badges)
// ---------------------------------------------------------------------------

function FilterPill({
  label,
  onRemove,
}: {
  label: string
  onRemove: () => void
}) {
  return (
    <span className="inline-flex items-center gap-1 rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-medium text-primary">
      {label}
      <button
        onClick={onRemove}
        className="ml-0.5 rounded-full p-0.5 hover:bg-primary/20 transition-colors"
      >
        <X className="h-2.5 w-2.5" />
      </button>
    </span>
  )
}

// ---------------------------------------------------------------------------
// Audit Page
// ---------------------------------------------------------------------------

export default function AuditPage() {
  // Filters
  const [timeFilter, setTimeFilter] = React.useState<TimeFilter>("7d")
  const [searchQuery, setSearchQuery] = React.useState("")
  const [actionFilter, setActionFilter] = React.useState("ALL")
  const [resourceTypeFilter, setResourceTypeFilter] = React.useState("ALL")
  const [actorTypeFilter, setActorTypeFilter] = React.useState("ALL")
  const [visibleCount, setVisibleCount] = React.useState(20)
  const [expandedIds, setExpandedIds] = React.useState<Set<string>>(new Set())

  // Debounced search
  const [debouncedSearch, setDebouncedSearch] = React.useState("")
  React.useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(searchQuery), 300)
    return () => clearTimeout(timer)
  }, [searchQuery])

  // Reset visible count when filters change
  React.useEffect(() => {
    setVisibleCount(20)
    setExpandedIds(new Set())
  }, [debouncedSearch, actionFilter, resourceTypeFilter, actorTypeFilter, timeFilter])

  const startDate = React.useMemo(() => {
    const rangeMs: Record<TimeFilter, number> = {
      "1h": 60 * 60_000,
      "6h": 6 * 60 * 60_000,
      "24h": 24 * 60 * 60_000,
      "7d": 7 * 24 * 60 * 60_000,
      "30d": 30 * 24 * 60 * 60_000,
    }
    return new Date(Date.now() - rangeMs[timeFilter]).toISOString()
  }, [timeFilter])

  const queryParams = React.useMemo(() => {
    const params: Record<string, string | number | undefined> = {
      limit: 200,
      start_date: startDate,
    }
    if (debouncedSearch) params.search = debouncedSearch
    if (actionFilter !== "ALL") params.action = actionFilter
    if (resourceTypeFilter !== "ALL") params.resource_type = resourceTypeFilter
    return params
  }, [startDate, debouncedSearch, actionFilter, resourceTypeFilter])

  const { data, isLoading, error, refetch } = useAuditLog(queryParams)

  // Client-side actor type filtering (not supported by API)
  const allEntries = data?.data ?? []
  const filteredEntries = React.useMemo(() => {
    if (actorTypeFilter === "ALL") return allEntries
    return allEntries.filter((e) => guessActorType(e) === actorTypeFilter)
  }, [allEntries, actorTypeFilter])

  const visibleEntries = filteredEntries.slice(0, visibleCount)
  const hasMore = visibleCount < filteredEntries.length
  const grouped = groupByDate(visibleEntries)

  const hasActiveFilters =
    searchQuery !== "" ||
    actionFilter !== "ALL" ||
    resourceTypeFilter !== "ALL" ||
    actorTypeFilter !== "ALL"

  const activeFilterCount = [
    searchQuery !== "",
    actionFilter !== "ALL",
    resourceTypeFilter !== "ALL",
    actorTypeFilter !== "ALL",
  ].filter(Boolean).length

  function clearFilters() {
    setSearchQuery("")
    setActionFilter("ALL")
    setResourceTypeFilter("ALL")
    setActorTypeFilter("ALL")
  }

  function toggleExpanded(id: string) {
    setExpandedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
      }
      return next
    })
  }

  return (
    <div className="space-y-5">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Audit Log</h1>
          <p className="text-sm text-muted-foreground">
            Track who changed what and when across your gateway
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => refetch()}>
          <RefreshCw className="mr-2 h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>

      {/* Filter bar */}
      <div className="space-y-3">
        <div className="flex flex-wrap items-center gap-2">
          {/* Search input */}
          <div className="relative flex-1 min-w-[220px] max-w-md">
            <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="Search actor, resource, details..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-8 h-8"
            />
            {searchQuery && (
              <button
                onClick={() => setSearchQuery("")}
                className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            )}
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
          <Select
            value={resourceTypeFilter}
            onValueChange={(v) => setResourceTypeFilter(v ?? "ALL")}
          >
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

          {/* Actor type filter */}
          <Select
            value={actorTypeFilter}
            onValueChange={(v) => setActorTypeFilter(v ?? "ALL")}
          >
            <SelectTrigger size="sm" className="w-[130px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ACTOR_TYPE_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          {/* Time range pills */}
          <div className="flex items-center rounded-md border border-border bg-muted/30 p-0.5">
            {TIME_OPTIONS.map((opt) => (
              <button
                key={opt.value}
                onClick={() => setTimeFilter(opt.value)}
                className={cn(
                  "rounded px-2.5 py-1 text-xs font-medium transition-colors",
                  timeFilter === opt.value
                    ? "bg-background text-foreground shadow-sm"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        {/* Active filter badges and count */}
        <div className="flex items-center gap-2 flex-wrap">
          {hasActiveFilters && (
            <>
              {searchQuery && (
                <FilterPill
                  label={`Search: "${searchQuery}"`}
                  onRemove={() => setSearchQuery("")}
                />
              )}
              {actionFilter !== "ALL" && (
                <FilterPill
                  label={`Action: ${actionFilter}`}
                  onRemove={() => setActionFilter("ALL")}
                />
              )}
              {resourceTypeFilter !== "ALL" && (
                <FilterPill
                  label={`Resource: ${resourceTypeFilter.replace("_", " ")}`}
                  onRemove={() => setResourceTypeFilter("ALL")}
                />
              )}
              {actorTypeFilter !== "ALL" && (
                <FilterPill
                  label={`Actor: ${actorTypeFilter}`}
                  onRemove={() => setActorTypeFilter("ALL")}
                />
              )}
              <Button variant="ghost" size="sm" onClick={clearFilters} className="h-6 text-xs">
                <X className="mr-1 h-3 w-3" />
                Clear all ({activeFilterCount})
              </Button>
            </>
          )}
          <span className="ml-auto text-xs text-muted-foreground">
            {filteredEntries.length} {filteredEntries.length === 1 ? "event" : "events"}
            {filteredEntries.length !== allEntries.length && (
              <span className="ml-1">of {allEntries.length} total</span>
            )}
          </span>
        </div>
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
      ) : filteredEntries.length === 0 ? (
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
              <div className="sticky top-0 z-10 mb-3 flex items-center gap-3 bg-background/95 backdrop-blur-sm py-1">
                <span className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {dateLabel}
                </span>
                <span className="text-xs text-muted-foreground">
                  ({groupEntries.length})
                </span>
                <div className="h-px flex-1 bg-border" />
              </div>

              {/* Entries */}
              <div className="relative ml-4 space-y-0">
                {/* Vertical line */}
                <div className="absolute left-[15px] top-2 bottom-2 w-px bg-border" />

                {groupEntries.map((entry) => {
                  const isExpanded = expandedIds.has(entry.id)
                  const ActionIcon = actionIcon(entry.action)
                  const ResourceIcon = resourceIcon(entry.resource_type)

                  return (
                    <div key={entry.id} className="relative pb-1">
                      {/* Clickable row */}
                      <button
                        onClick={() => toggleExpanded(entry.id)}
                        className={cn(
                          "relative flex w-full items-start gap-3 rounded-lg px-1 py-2.5 text-left transition-colors",
                          "hover:bg-muted/50",
                          isExpanded && "bg-muted/30"
                        )}
                      >
                        {/* Action icon dot */}
                        <div className="relative z-10 flex h-8 w-8 shrink-0 items-center justify-center">
                          <div
                            className={cn(
                              "flex h-7 w-7 items-center justify-center rounded-full ring-2 ring-background",
                              actionDotColor(entry.action)
                            )}
                          >
                            <ActionIcon className="h-3.5 w-3.5 text-white" />
                          </div>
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
                              <span className="font-medium">
                                {entry.actor_name || entry.actor_email}
                              </span>{" "}
                              <Badge
                                variant={actionBadgeVariant(entry.action)}
                                className="mx-0.5"
                              >
                                {entry.action}
                              </Badge>{" "}
                              <span className="inline-flex items-center gap-1 text-muted-foreground">
                                <ResourceIcon className="inline h-3 w-3" />
                                {entry.resource_type.replace("_", " ")}
                              </span>{" "}
                              <span className="font-mono text-xs">
                                {entry.resource_name}
                              </span>
                            </p>

                            {/* Timestamp + expand chevron */}
                            <div className="flex items-center gap-1.5 shrink-0">
                              <span className="text-xs text-muted-foreground">
                                {formatRelativeTime(entry.timestamp)}
                              </span>
                              {isExpanded ? (
                                <ChevronDown className="h-3.5 w-3.5 text-muted-foreground" />
                              ) : (
                                <ChevronRight className="h-3.5 w-3.5 text-muted-foreground" />
                              )}
                            </div>
                          </div>

                          {/* Inline detail preview (collapsed) */}
                          {!isExpanded && entry.details && (
                            <p className="mt-0.5 truncate text-xs text-muted-foreground pl-8">
                              {entry.details}
                            </p>
                          )}
                        </div>
                      </button>

                      {/* Expanded detail view */}
                      {isExpanded && <EntryDetail entry={entry} />}
                    </div>
                  )
                })}
              </div>
            </div>
          ))}

          {/* Load more */}
          {hasMore && (
            <div className="flex justify-center pt-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setVisibleCount((c) => c + 20)}
              >
                Load more ({filteredEntries.length - visibleCount} remaining)
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
