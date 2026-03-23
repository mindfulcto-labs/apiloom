"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useObsTraces } from "@/lib/api/obs-hooks"

function formatDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

function StatusBadge({ status }: { status: string }) {
  if (status === "ok") {
    return (
      <Badge variant="outline" className="text-green-500 border-green-500 text-xs">
        ok
      </Badge>
    )
  }
  if (status === "error") {
    return <Badge variant="destructive" className="text-xs">error</Badge>
  }
  return <Badge variant="secondary" className="text-xs">{status}</Badge>
}

function SkeletonRows() {
  return (
    <>
      {Array.from({ length: 5 }).map((_, i) => (
        <TableRow key={i}>
          <TableCell><div className="h-4 w-32 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-48 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-14 animate-pulse rounded-full bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-16 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-20 animate-pulse rounded bg-muted" /></TableCell>
        </TableRow>
      ))}
    </>
  )
}

export default function TracesPage() {
  const router = useRouter()
  const [statusFilter, setStatusFilter] = useState("")
  const [search, setSearch] = useState("")

  const { data, isLoading } = useObsTraces({ status: statusFilter || undefined })
  const traces = data?.data ?? []

  const filtered = search
    ? traces.filter((t) =>
        t.root_name.toLowerCase().includes(search.toLowerCase()) ||
        t.trace_id.includes(search)
      )
    : traces

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Traces</h1>
        <p className="text-sm text-muted-foreground mt-1">
          Distributed traces from all gateway requests
        </p>
      </div>

      {/* Filter bar */}
      <div className="flex items-center gap-3">
        <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v ?? "")}>
          <SelectTrigger className="w-[140px]">
            <SelectValue placeholder="All statuses" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All</SelectItem>
            <SelectItem value="ok">OK</SelectItem>
            <SelectItem value="error">Error</SelectItem>
            <SelectItem value="unset">Unset</SelectItem>
          </SelectContent>
        </Select>

        <Input
          placeholder="Search by name or trace ID..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-sm"
        />
      </div>

      {/* Trace table */}
      <div className="rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Timestamp</TableHead>
              <TableHead>Name</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Duration</TableHead>
              <TableHead>Service</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <SkeletonRows />
            ) : filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="py-12 text-center text-sm text-muted-foreground">
                  No traces found. Traces appear as requests flow through the gateway.
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((trace) => (
                <TableRow
                  key={trace.trace_id}
                  className="cursor-pointer hover:bg-muted/50"
                  onClick={() => router.push(`/observability/traces/${trace.trace_id}`)}
                >
                  <TableCell className="text-xs text-muted-foreground whitespace-nowrap">
                    {new Date(trace.start_time).toLocaleString()}
                  </TableCell>
                  <TableCell className="font-mono text-sm max-w-[300px] truncate">
                    {trace.root_name}
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={trace.status} />
                  </TableCell>
                  <TableCell className="text-sm">
                    {formatDuration(trace.duration_ms)}
                  </TableCell>
                  <TableCell className="text-xs text-muted-foreground">
                    {trace.service || "apiloom-gateway"}
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Load more */}
      {data?.has_more && (
        <div className="text-center">
          <Button variant="outline" size="sm">
            Load more
          </Button>
        </div>
      )}
    </div>
  )
}
