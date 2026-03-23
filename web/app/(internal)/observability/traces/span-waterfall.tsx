"use client"

import { useMemo } from "react"
import { Badge } from "@/components/ui/badge"
import type { Span, Trace } from "@/lib/api/obs-types"

interface SpanWaterfallProps {
  trace: Trace
  onSpanSelect: (span: Span) => void
  selectedSpanId: string | null
}

interface SpanWithDepth {
  span: Span
  depth: number
}

// Flatten the span tree into a depth-ordered list via DFS
function flattenSpans(spans: Span[]): SpanWithDepth[] {
  const spanMap = new Map<string, Span>()
  for (const sp of spans) {
    spanMap.set(sp.span_id, sp)
  }

  // Find root spans (empty parent_id)
  const roots = spans.filter((sp) => !sp.parent_id)

  const result: SpanWithDepth[] = []

  function dfs(span: Span, depth: number) {
    if (depth > 10) return // truncate very deep trees
    result.push({ span, depth })
    const children = span.children ?? spans.filter((s) => s.parent_id === span.span_id)
    for (const child of children) {
      dfs(child, depth + 1)
    }
  }

  for (const root of roots) {
    dfs(root, 0)
  }

  // If no roots found (data issue), show all spans at depth 0
  if (result.length === 0) {
    for (const sp of spans) {
      result.push({ span: sp, depth: 0 })
    }
  }

  return result
}

function statusColor(status: string): string {
  switch (status) {
    case "ok":
      return "hsl(var(--primary))"
    case "error":
      return "hsl(var(--destructive))"
    default:
      return "hsl(var(--muted-foreground))"
  }
}

function formatDuration(ms: number): string {
  if (ms < 1) return "<1ms"
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

export default function SpanWaterfall({ trace, onSpanSelect, selectedSpanId }: SpanWaterfallProps) {
  const flatSpans = useMemo(() => flattenSpans(trace.spans), [trace.spans])
  const totalDurationMs = trace.duration_ms || 1 // avoid division by zero

  // Find root span start time for offset calculation
  const rootStartMs = useMemo(() => {
    const root = trace.spans.find((s) => !s.parent_id)
    return root ? new Date(root.start_time).getTime() : new Date(trace.start_time).getTime()
  }, [trace])

  if (flatSpans.length === 0) {
    return (
      <div className="flex h-48 items-center justify-center text-sm text-muted-foreground">
        No spans available for this trace
      </div>
    )
  }

  return (
    <div className="space-y-0.5 font-mono text-xs">
      {/* Header row */}
      <div className="flex items-center gap-2 border-b pb-2 mb-2 text-muted-foreground">
        <div className="w-48 shrink-0">Span</div>
        <div className="flex-1">Timeline</div>
        <div className="w-16 text-right">Duration</div>
      </div>

      {flatSpans.map(({ span, depth }) => {
        const spanStartMs = new Date(span.start_time).getTime()
        const offsetMs = spanStartMs - rootStartMs
        const leftPct = Math.max(0, (offsetMs / totalDurationMs) * 100)
        const widthPct = Math.max(0.2, (span.duration_ms / totalDurationMs) * 100)
        const isSelected = span.span_id === selectedSpanId
        const color = statusColor(span.status)

        return (
          <div
            key={span.span_id}
            className={`flex cursor-pointer items-center gap-2 rounded py-1 hover:bg-muted/50 transition-colors ${
              isSelected ? "ring-1 ring-primary bg-muted/30" : ""
            }`}
            onClick={() => onSpanSelect(span)}
          >
            {/* Span name with depth indent */}
            <div
              className="w-48 shrink-0 truncate"
              style={{ paddingLeft: `${depth * 16}px` }}
              title={span.name}
            >
              <span className="text-[10px] text-muted-foreground mr-1">{span.kind}</span>
              {span.name}
            </div>

            {/* Timing bar */}
            <div className="flex-1 relative h-5 bg-muted/20 rounded overflow-hidden">
              <div
                className="absolute top-1 h-3 rounded-sm"
                style={{
                  left: `${Math.min(leftPct, 99)}%`,
                  width: `max(2px, ${Math.min(widthPct, 100 - leftPct)}%)`,
                  background: color,
                  opacity: 0.85,
                }}
              />
            </div>

            {/* Duration */}
            <div className="w-16 text-right text-muted-foreground">
              {formatDuration(span.duration_ms)}
            </div>
          </div>
        )
      })}
    </div>
  )
}
