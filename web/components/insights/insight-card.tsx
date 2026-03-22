"use client"

import { AlertTriangle, Info, ShieldAlert, ExternalLink, X } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { cn } from "@/lib/utils"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface Insight {
  id: string
  org_id: string
  type: string
  severity: "info" | "warning" | "critical"
  title: string
  description: string
  recommendation: string
  action_url: string
  node_id: string
  node_type: string
  created_at: string
  dismissed_at?: string | null
}

// ---------------------------------------------------------------------------
// Severity config
// ---------------------------------------------------------------------------

const severityConfig = {
  info: {
    icon: Info,
    color: "text-blue-500",
    bg: "bg-blue-50 dark:bg-blue-950/30",
    border: "border-blue-200 dark:border-blue-800",
    badge: "bg-blue-100 text-blue-700 dark:bg-blue-900 dark:text-blue-300",
  },
  warning: {
    icon: AlertTriangle,
    color: "text-amber-500",
    bg: "bg-amber-50 dark:bg-amber-950/30",
    border: "border-amber-200 dark:border-amber-800",
    badge: "bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300",
  },
  critical: {
    icon: ShieldAlert,
    color: "text-red-500",
    bg: "bg-red-50 dark:bg-red-950/30",
    border: "border-red-200 dark:border-red-800",
    badge: "bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300",
  },
} as const

// ---------------------------------------------------------------------------
// InsightCard — Full mode
// ---------------------------------------------------------------------------

interface InsightCardProps {
  insight: Insight
  compact?: boolean
  onDismiss?: (id: string) => void
}

export function InsightCard({ insight, compact = false, onDismiss }: InsightCardProps) {
  const config = severityConfig[insight.severity] ?? severityConfig.info
  const Icon = config.icon

  if (compact) {
    return <CompactInsightCard insight={insight} onDismiss={onDismiss} />
  }

  return (
    <Card className={cn("border", config.border, config.bg)}>
      <CardContent className="flex items-start gap-3 p-4">
        <div className={cn("mt-0.5 shrink-0", config.color)}>
          <Icon className="size-5" />
        </div>
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex items-center gap-2">
            <p className="text-sm font-medium leading-none">{insight.title}</p>
            <span className={cn("rounded-full px-2 py-0.5 text-xs font-medium", config.badge)}>
              {insight.severity}
            </span>
          </div>
          <p className="text-sm text-muted-foreground">{insight.description}</p>
          <p className="text-sm text-muted-foreground italic">{insight.recommendation}</p>
          <div className="flex items-center gap-2 pt-1">
            {insight.action_url && (
              <a
                href={insight.action_url}
                className="inline-flex items-center text-xs text-primary hover:underline"
              >
                Take Action
                <ExternalLink className="ml-1 size-3" />
              </a>
            )}
            {onDismiss && (
              <Button
                variant="ghost"
                size="sm"
                className="h-auto p-0 text-xs text-muted-foreground hover:text-foreground"
                onClick={() => onDismiss(insight.id)}
              >
                Dismiss
              </Button>
            )}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// CompactInsightCard — Dashboard embed mode
// ---------------------------------------------------------------------------

function CompactInsightCard({
  insight,
  onDismiss,
}: {
  insight: Insight
  onDismiss?: (id: string) => void
}) {
  const config = severityConfig[insight.severity] ?? severityConfig.info
  const Icon = config.icon

  return (
    <div className={cn("flex items-center gap-3 rounded-lg border p-3", config.border, config.bg)}>
      <div className={cn("shrink-0", config.color)}>
        <Icon className="size-4" />
      </div>
      <p className="min-w-0 flex-1 truncate text-sm font-medium">{insight.title}</p>
      <div className="flex shrink-0 items-center gap-1">
        {insight.action_url && (
          <a
            href={insight.action_url}
            title="Take action"
            className="inline-flex h-7 w-7 items-center justify-center rounded-md hover:bg-muted"
          >
            <ExternalLink className="size-3.5" />
          </a>
        )}
        {onDismiss && (
          <Button
            variant="ghost"
            size="icon-sm"
            onClick={() => onDismiss(insight.id)}
            title="Dismiss"
          >
            <X className="size-3.5" />
          </Button>
        )}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// InsightSummaryBadge — Notification bell badge
// ---------------------------------------------------------------------------

interface InsightSummaryBadgeProps {
  total: number
  critical?: number
}

export function InsightSummaryBadge({ total, critical = 0 }: InsightSummaryBadgeProps) {
  if (total === 0) return null

  return (
    <span
      className={cn(
        "absolute -right-0.5 -top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full px-1 text-[10px] font-bold text-white",
        critical > 0 ? "bg-red-500" : "bg-amber-500"
      )}
    >
      {total > 99 ? "99+" : total}
    </span>
  )
}
