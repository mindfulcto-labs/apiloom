"use client"

import Link from "next/link"
import { X } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useObsTraces } from "@/lib/api/obs-hooks"
import type { GroupBy, TimeWindow } from "@/lib/api/obs-types"

interface DrillDownPanelProps {
  target: string | null
  groupBy: GroupBy
  window: TimeWindow
  onClose: () => void
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function SkeletonRows() {
  return (
    <>
      {Array.from({ length: 3 }).map((_, i) => (
        <TableRow key={i}>
          <TableCell><div className="h-4 w-32 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-48 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-12 animate-pulse rounded-full bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-16 animate-pulse rounded bg-muted" /></TableCell>
        </TableRow>
      ))}
    </>
  )
}

export default function DrillDownPanel({ target, groupBy, window, onClose }: DrillDownPanelProps) {
  const routeId = groupBy === "route" ? target ?? undefined : undefined
  const { data, isLoading } = useObsTraces({ routeId, window })
  const traces = data?.data ?? []

  const groupByLabel = groupBy === "status_code"
    ? "Status Code"
    : groupBy.charAt(0).toUpperCase() + groupBy.slice(1)

  if (!target) return null

  return (
    <div className="fixed inset-y-0 right-0 z-50 flex w-full max-w-xl flex-col border-l bg-card shadow-xl">
      {/* Header */}
      <div className="flex items-start justify-between border-b p-4">
        <div>
          <h2 className="text-sm font-semibold">{target}</h2>
          <p className="text-xs text-muted-foreground">{groupByLabel} breakdown</p>
        </div>
        <Button variant="ghost" size="icon" onClick={onClose}>
          <X className="h-4 w-4" />
        </Button>
      </div>

      {/* Trace table */}
      <div className="flex-1 overflow-y-auto p-4">
        <p className="mb-3 text-xs text-muted-foreground">
          Recent traces for this {groupBy.replace("_", " ")} in the last {window}
        </p>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="text-xs">Time</TableHead>
              <TableHead className="text-xs">Name</TableHead>
              <TableHead className="text-xs">Status</TableHead>
              <TableHead className="text-xs">Duration</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <SkeletonRows />
            ) : traces.length === 0 ? (
              <TableRow>
                <TableCell colSpan={4} className="text-center text-xs text-muted-foreground py-8">
                  No traces found for this {groupBy.replace("_", " ")} in the last {window}
                </TableCell>
              </TableRow>
            ) : (
              traces.map((trace) => (
                <TableRow key={trace.trace_id}>
                  <TableCell className="text-xs text-muted-foreground">
                    {new Date(trace.start_time).toLocaleTimeString()}
                  </TableCell>
                  <TableCell className="max-w-[180px] truncate text-xs font-mono">
                    {trace.root_name}
                  </TableCell>
                  <TableCell>
                    <Badge
                      variant={trace.status === "ok" ? "outline" : "destructive"}
                      className={trace.status === "ok" ? "text-green-500 border-green-500" : ""}
                    >
                      {trace.status}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-xs">
                    <div className="flex items-center gap-2">
                      <span>{formatDuration(trace.duration_ms)}</span>
                      <Link
                        href={`/observability/traces/${trace.trace_id}`}
                        className="text-primary hover:underline"
                      >
                        View
                      </Link>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
