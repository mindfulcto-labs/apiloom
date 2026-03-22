"use client"

import * as React from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { cn } from "@/lib/utils"

// ---------------------------------------------------------------------------
// Types (local until real audit endpoint exists)
// TODO: Connect to real audit log endpoint
// ---------------------------------------------------------------------------

type AuditAction =
  | "created"
  | "updated"
  | "deleted"
  | "enabled"
  | "disabled"
  | "rotated"
  | "revoked"

type ResourceType =
  | "route"
  | "consumer"
  | "api_key"
  | "plugin"
  | "budget"
  | "model"

interface AuditEntry {
  id: string
  timestamp: string
  actor_name: string
  actor_email: string
  action: AuditAction
  resource_type: ResourceType
  resource_name: string
  details?: string
  ip?: string
}

// ---------------------------------------------------------------------------
// Mock data
// ---------------------------------------------------------------------------

const ACTORS = [
  { name: "Alice Chen", email: "alice@flexgateway.io" },
  { name: "Bob Park", email: "bob@flexgateway.io" },
  { name: "Carlos Ruiz", email: "carlos@flexgateway.io" },
  { name: "Dana Kim", email: "dana@flexgateway.io" },
]

const MOCK_EVENTS: Array<{
  action: AuditAction
  resource_type: ResourceType
  resource_name: string
  details?: string
}> = [
  { action: "created", resource_type: "route", resource_name: "user-service" },
  { action: "updated", resource_type: "route", resource_name: "order-service", details: "Changed timeout from 30s to 60s" },
  { action: "deleted", resource_type: "route", resource_name: "legacy-proxy" },
  { action: "created", resource_type: "consumer", resource_name: "mobile-app" },
  { action: "updated", resource_type: "consumer", resource_name: "web-dashboard", details: "Updated rate limit to 1000 req/min" },
  { action: "enabled", resource_type: "plugin", resource_name: "rate-limit" },
  { action: "disabled", resource_type: "plugin", resource_name: "cors" },
  { action: "rotated", resource_type: "api_key", resource_name: "mobile-app/key-001" },
  { action: "revoked", resource_type: "api_key", resource_name: "deprecated-client/key-003" },
  { action: "created", resource_type: "budget", resource_name: "team-ml-monthly" },
  { action: "updated", resource_type: "budget", resource_name: "team-analytics-daily", details: "Increased max_tokens from 100K to 500K" },
  { action: "created", resource_type: "model", resource_name: "gpt-4o" },
  { action: "updated", resource_type: "model", resource_name: "claude-3-opus", details: "Weight changed from 50 to 30" },
  { action: "disabled", resource_type: "model", resource_name: "gpt-3.5-turbo" },
  { action: "created", resource_type: "route", resource_name: "ai-completions" },
  { action: "updated", resource_type: "plugin", resource_name: "auth", details: "Switched from API key to JWT validation" },
  { action: "deleted", resource_type: "consumer", resource_name: "test-client" },
  { action: "enabled", resource_type: "plugin", resource_name: "circuit-breaker" },
  { action: "created", resource_type: "consumer", resource_name: "partner-acme" },
  { action: "rotated", resource_type: "api_key", resource_name: "partner-acme/key-001" },
  { action: "updated", resource_type: "route", resource_name: "product-search", details: "Added caching headers" },
  { action: "created", resource_type: "budget", resource_name: "org-global-monthly" },
  { action: "revoked", resource_type: "api_key", resource_name: "old-internal/key-002" },
  { action: "updated", resource_type: "plugin", resource_name: "transform", details: "Added response header injection" },
  { action: "created", resource_type: "route", resource_name: "webhooks-ingest" },
]

function generateMockAuditEntries(): AuditEntry[] {
  const entries: AuditEntry[] = []
  const now = new Date()

  for (let i = 0; i < MOCK_EVENTS.length; i++) {
    const event = MOCK_EVENTS[i]
    const actor = ACTORS[Math.floor(Math.random() * ACTORS.length)]
    // Spread entries across 3 days
    const hoursAgo = i * 3 + Math.floor(Math.random() * 2)
    const timestamp = new Date(now.getTime() - hoursAgo * 3600000)

    entries.push({
      id: `audit-${i + 1}`,
      timestamp: timestamp.toISOString(),
      actor_name: actor.name,
      actor_email: actor.email,
      action: event.action,
      resource_type: event.resource_type,
      resource_name: event.resource_name,
      details: event.details,
      ip: `10.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}`,
    })
  }

  return entries.sort(
    (a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
  )
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function actionDotColor(action: AuditAction) {
  switch (action) {
    case "created":
      return "bg-emerald-500"
    case "updated":
      return "bg-blue-500"
    case "deleted":
      return "bg-red-500"
    case "enabled":
      return "bg-emerald-500"
    case "disabled":
      return "bg-amber-500"
    case "rotated":
      return "bg-amber-500"
    case "revoked":
      return "bg-red-500"
  }
}

function actionBadgeVariant(action: AuditAction) {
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

function formatActionDescription(entry: AuditEntry) {
  return `${entry.actor_email} ${entry.action} ${entry.resource_type.replace("_", " ")} ${entry.resource_name}`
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
  const [entries, setEntries] = React.useState<AuditEntry[]>([])
  const [isLoading, setIsLoading] = React.useState(true)
  const [timeFilter, setTimeFilter] = React.useState<TimeFilter>("7d")
  const [visibleCount, setVisibleCount] = React.useState(15)

  React.useEffect(() => {
    const timer = setTimeout(() => {
      setEntries(generateMockAuditEntries())
      setIsLoading(false)
    }, 400)
    return () => clearTimeout(timer)
  }, [])

  const filteredEntries = React.useMemo(() => {
    const rangeMs: Record<TimeFilter, number> = {
      "24h": 24 * 60 * 60_000,
      "7d": 7 * 24 * 60 * 60_000,
      "30d": 30 * 24 * 60 * 60_000,
    }
    const cutoff = Date.now() - rangeMs[timeFilter]
    return entries.filter((e) => new Date(e.timestamp).getTime() > cutoff)
  }, [entries, timeFilter])

  const visibleEntries = filteredEntries.slice(0, visibleCount)
  const hasMore = visibleCount < filteredEntries.length
  const grouped = groupByDate(visibleEntries)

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
        <Select value={timeFilter} onValueChange={(v) => setTimeFilter(v as TimeFilter)}>
          <SelectTrigger size="sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="24h">Last 24h</SelectItem>
            <SelectItem value="7d">Last 7 days</SelectItem>
            <SelectItem value="30d">Last 30 days</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Timeline */}
      {isLoading ? (
        <TimelineSkeleton />
      ) : filteredEntries.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <p className="text-lg font-medium text-muted-foreground">
            No audit events found
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Events will appear here as changes are made.
          </p>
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
                          {initials(entry.actor_name)}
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
                Load more ({filteredEntries.length - visibleCount} remaining)
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
