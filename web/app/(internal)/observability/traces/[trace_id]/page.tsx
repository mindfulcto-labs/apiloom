"use client"

import { useState } from "react"
import { use } from "react"
import Link from "next/link"
import { ChevronLeft } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import SpanWaterfall from "../span-waterfall"
import { useObsTrace } from "@/lib/api/obs-hooks"
import type { Span } from "@/lib/api/obs-types"

function formatDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

function StatusBadge({ status }: { status: string }) {
  if (status === "ok") {
    return <Badge variant="outline" className="text-green-500 border-green-500">ok</Badge>
  }
  if (status === "error") {
    return <Badge variant="destructive">error</Badge>
  }
  return <Badge variant="secondary">{status}</Badge>
}

function WaterfallSkeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 8 }).map((_, i) => (
        <div key={i} className="flex items-center gap-2">
          <div
            className="h-4 animate-pulse rounded bg-muted"
            style={{ width: `${Math.random() * 60 + 20}%` }}
          />
        </div>
      ))}
    </div>
  )
}

function SpanDetailPanel({ span }: { span: Span }) {
  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2">
        <span className="font-medium text-sm">{span.name}</span>
        <StatusBadge status={span.status} />
        <span className="text-xs text-muted-foreground">{formatDuration(span.duration_ms)}</span>
      </div>

      <Tabs defaultValue="attributes">
        <TabsList>
          <TabsTrigger value="attributes">Attributes</TabsTrigger>
          <TabsTrigger value="events">Events ({span.events?.length ?? 0})</TabsTrigger>
        </TabsList>

        <TabsContent value="attributes" className="mt-3">
          {Object.keys(span.attributes ?? {}).length === 0 ? (
            <p className="text-xs text-muted-foreground">No attributes</p>
          ) : (
            <div className="rounded-lg border divide-y text-xs font-mono">
              {Object.entries(span.attributes ?? {}).map(([k, v]) => (
                <div key={k} className="flex gap-4 px-3 py-2">
                  <span className="text-muted-foreground w-1/3 shrink-0 truncate">{k}</span>
                  <span className="flex-1 truncate">{String(v)}</span>
                </div>
              ))}
            </div>
          )}
        </TabsContent>

        <TabsContent value="events" className="mt-3">
          {!span.events || span.events.length === 0 ? (
            <p className="text-xs text-muted-foreground">No events</p>
          ) : (
            <div className="space-y-2">
              {span.events.map((ev, i) => (
                <div key={i} className="rounded-lg border p-3 text-xs">
                  <div className="font-medium">{ev.name}</div>
                  <div className="text-muted-foreground">{new Date(ev.timestamp).toLocaleTimeString()}</div>
                  {Object.keys(ev.attributes ?? {}).length > 0 && (
                    <div className="mt-1 font-mono text-[10px] space-y-0.5">
                      {Object.entries(ev.attributes ?? {}).map(([k, v]) => (
                        <div key={k}><span className="text-muted-foreground">{k}:</span> {String(v)}</div>
                      ))}
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </TabsContent>
      </Tabs>
    </div>
  )
}

export default function TraceDetailPage({ params }: { params: Promise<{ trace_id: string }> }) {
  const { trace_id } = use(params)
  const [selectedSpan, setSelectedSpan] = useState<Span | null>(null)
  const { data: trace, isLoading, isError } = useObsTrace(trace_id)

  return (
    <div className="space-y-4">
      {/* Back link */}
      <Link
        href="/observability/traces"
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ChevronLeft className="h-4 w-4" />
        Back to Traces
      </Link>

      {isLoading ? (
        <div className="space-y-6">
          <div className="h-8 w-48 animate-pulse rounded bg-muted" />
          <WaterfallSkeleton />
        </div>
      ) : isError || !trace ? (
        <div className="text-center py-12">
          <p className="text-sm text-muted-foreground">Trace not found.</p>
          <Link href="/observability/traces" className="text-sm text-primary hover:underline mt-2 inline-block">
            Back to trace list
          </Link>
        </div>
      ) : (
        <>
          {/* Trace header */}
          <div className="flex items-center gap-3">
            <h1 className="text-xl font-bold font-mono">{trace.root_name}</h1>
            <StatusBadge status={trace.status} />
            <span className="text-sm text-muted-foreground">{formatDuration(trace.duration_ms)}</span>
          </div>
          <p className="text-xs text-muted-foreground font-mono">{trace.trace_id}</p>

          {/* Main layout: waterfall + detail panel */}
          <div className="grid gap-4 lg:grid-cols-3">
            {/* Waterfall — 2/3 width */}
            <div className="lg:col-span-2 rounded-xl border bg-card p-4 overflow-x-auto">
              <h2 className="text-sm font-semibold mb-3">Span Timeline</h2>
              <SpanWaterfall
                trace={trace}
                onSpanSelect={setSelectedSpan}
                selectedSpanId={selectedSpan?.span_id ?? null}
              />
            </div>

            {/* Detail panel — 1/3 width */}
            <div className="rounded-xl border bg-card p-4">
              {selectedSpan ? (
                <SpanDetailPanel span={selectedSpan} />
              ) : (
                <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                  Click a span to see details
                </div>
              )}
            </div>
          </div>
        </>
      )}
    </div>
  )
}
