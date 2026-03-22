"use client"

import * as React from "react"
import { CheckCircle2, XCircle, AlertTriangle, ChevronDown } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { cn } from "@/lib/utils"

export type ControlStatus = "pass" | "fail" | "partial" | "not_applicable"

export interface Evidence {
  timestamp: string
  source: string
  description: string
  automated: boolean
}

export interface ControlData {
  id: string
  category: string
  name: string
  status: ControlStatus
  evidence?: Evidence[]
}

interface ControlCardProps {
  control: ControlData
}

const STATUS_CONFIG: Record<
  ControlStatus,
  { icon: React.ElementType; color: string; label: string }
> = {
  pass: {
    icon: CheckCircle2,
    color: "text-emerald-500",
    label: "Pass",
  },
  fail: {
    icon: XCircle,
    color: "text-red-500",
    label: "Fail",
  },
  partial: {
    icon: AlertTriangle,
    color: "text-amber-500",
    label: "Partial",
  },
  not_applicable: {
    icon: AlertTriangle,
    color: "text-muted-foreground",
    label: "N/A",
  },
}

const CATEGORY_LABELS: Record<string, string> = {
  CC6: "Logical Access",
  CC7: "System Operations",
  CC8: "Change Management",
  GDPR: "GDPR",
}

function categoryVariant(category: string) {
  switch (category) {
    case "CC6":
      return "info" as const
    case "CC7":
      return "warning" as const
    case "CC8":
      return "success" as const
    case "GDPR":
      return "error" as const
    default:
      return "info" as const
  }
}

function formatTimestamp(ts: string): string {
  const date = new Date(ts)
  const now = Date.now()
  const diffMs = now - date.getTime()
  const mins = Math.floor(diffMs / 60000)
  if (mins < 1) return "just now"
  if (mins < 60) return `${mins}m ago`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h ago`
  return date.toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  })
}

export function ControlCard({ control }: ControlCardProps) {
  const [expanded, setExpanded] = React.useState(false)
  const config = STATUS_CONFIG[control.status]
  const Icon = config.icon
  const hasEvidence = control.evidence && control.evidence.length > 0
  const lastEvidence = hasEvidence
    ? control.evidence![control.evidence!.length - 1]
    : null

  return (
    <Card className="transition-shadow hover:shadow-md">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <Icon className={cn("h-5 w-5 shrink-0", config.color)} />
            <CardTitle className="text-sm font-medium leading-tight truncate">
              {control.name}
            </CardTitle>
          </div>
          <Badge variant={categoryVariant(control.category)}>
            {CATEGORY_LABELS[control.category] ?? control.category}
          </Badge>
        </div>
      </CardHeader>
      <CardContent className="space-y-2 pt-0">
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span className="font-mono">{control.id}</span>
          {lastEvidence && (
            <span>{formatTimestamp(lastEvidence.timestamp)}</span>
          )}
        </div>

        {/* Expandable evidence */}
        {hasEvidence && (
          <div>
            <button
              type="button"
              onClick={() => setExpanded(!expanded)}
              className="flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground transition-colors"
            >
              <ChevronDown
                className={cn(
                  "h-3 w-3 transition-transform",
                  expanded && "rotate-180"
                )}
              />
              {control.evidence!.length} evidence item
              {control.evidence!.length !== 1 ? "s" : ""}
            </button>
            {expanded && (
              <div className="mt-2 space-y-1.5 border-l-2 border-muted pl-3">
                {control.evidence!.map((ev, i) => (
                  <div key={i} className="text-xs">
                    <p className="text-muted-foreground">
                      {ev.description}
                    </p>
                    <div className="flex items-center gap-2 mt-0.5 text-muted-foreground/70">
                      <span>{ev.source}</span>
                      <span>{formatTimestamp(ev.timestamp)}</span>
                      {ev.automated && (
                        <Badge
                          variant="info"
                          className="text-[10px] px-1 py-0"
                        >
                          auto
                        </Badge>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  )
}
