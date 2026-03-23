"use client"

import { useState, use } from "react"
import Link from "next/link"
import { ChevronLeft } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import SpanWaterfall from "../../traces/span-waterfall"
import { useRequestContext } from "@/lib/api/obs-hooks"
import type { Span } from "@/lib/api/obs-types"

function methodBadgeClass(method: string): string {
  const colors: Record<string, string> = {
    GET: "bg-blue-500/10 text-blue-500 border-blue-500/30",
    POST: "bg-green-500/10 text-green-500 border-green-500/30",
    PUT: "bg-amber-500/10 text-amber-500 border-amber-500/30",
    PATCH: "bg-purple-500/10 text-purple-500 border-purple-500/30",
    DELETE: "bg-destructive/10 text-destructive border-destructive/30",
  }
  return colors[method] ?? "bg-muted text-muted-foreground"
}

function SectionSkeleton({ height = "h-24" }: { height?: string }) {
  return <div className={`${height} animate-pulse rounded-xl bg-muted`} />
}

export default function RequestContextPage({
  params,
}: {
  params: Promise<{ request_id: string }>
}) {
  const { request_id } = use(params)
  const [selectedSpan, setSelectedSpan] = useState<Span | null>(null)
  const { data: ctx, isLoading, isError } = useRequestContext(request_id)

  return (
    <div className="space-y-6">
      {/* Back link */}
      <Link
        href="/logs"
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ChevronLeft className="h-4 w-4" />
        Back to Logs
      </Link>

      {isLoading ? (
        <div className="space-y-4">
          <SectionSkeleton height="h-16" />
          <SectionSkeleton height="h-20" />
          <SectionSkeleton height="h-64" />
        </div>
      ) : isError || !ctx ? (
        <div className="text-center py-12">
          <p className="text-sm text-muted-foreground">
            Request context not found. Logs may have expired.
          </p>
          <Link href="/logs" className="text-sm text-primary hover:underline mt-2 inline-block">
            Back to logs
          </Link>
        </div>
      ) : (
        <>
          {/* Section 1: Request Summary */}
          <div className="flex flex-wrap items-center gap-3 rounded-xl border bg-card p-4">
            {ctx.log_entry ? (
              <>
                <Badge
                  variant="outline"
                  className={`font-mono font-bold ${methodBadgeClass(ctx.log_entry.method)}`}
                >
                  {ctx.log_entry.method}
                </Badge>
                <span className="font-mono text-sm">{ctx.log_entry.path}</span>
                <Badge
                  variant={ctx.log_entry.status < 400 ? "outline" : "destructive"}
                  className={ctx.log_entry.status < 400 ? "text-green-500 border-green-500" : ""}
                >
                  {ctx.log_entry.status}
                </Badge>
                <span className="text-sm text-muted-foreground">{ctx.log_entry.latency_ms}ms</span>
                <span className="text-xs text-muted-foreground">
                  {new Date(ctx.log_entry.timestamp).toLocaleString()}
                </span>
              </>
            ) : (
              <span className="text-sm text-muted-foreground">Request summary not available</span>
            )}
          </div>

          {/* Section 2: Metrics Snapshot */}
          <div className="rounded-xl border bg-card p-4">
            <h2 className="text-sm font-semibold mb-3">Metrics at time of request</h2>
            {ctx.metrics ? (
              <div className="grid grid-cols-3 gap-4 sm:grid-cols-5">
                {[
                  { label: "RPS", value: `${ctx.metrics.rps.toFixed(1)}` },
                  { label: "Error Rate", value: `${(ctx.metrics.error_rate * 100).toFixed(1)}%` },
                  { label: "P50", value: `${ctx.metrics.p50_ms}ms` },
                  { label: "P95", value: `${ctx.metrics.p95_ms}ms` },
                  { label: "P99", value: `${ctx.metrics.p99_ms}ms` },
                ].map((m) => (
                  <div key={m.label} className="text-center">
                    <div className="text-lg font-bold">{m.value}</div>
                    <div className="text-xs text-muted-foreground">{m.label}</div>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-muted-foreground">
                Metrics not available for this time window
              </p>
            )}
          </div>

          {/* Section 3: Two-column trace + log entry */}
          <div className="grid gap-4 lg:grid-cols-5">
            {/* Left 60%: Trace */}
            <div className="lg:col-span-3 rounded-xl border bg-card p-4 space-y-3">
              <h2 className="text-sm font-semibold">Distributed Trace</h2>
              {ctx.trace ? (
                <>
                  <SpanWaterfall
                    trace={ctx.trace}
                    onSpanSelect={setSelectedSpan}
                    selectedSpanId={selectedSpan?.span_id ?? null}
                  />
                  {selectedSpan && (
                    <div className="mt-3 rounded-lg border p-3 text-xs space-y-1">
                      <div className="font-medium">{selectedSpan.name}</div>
                      <div className="text-muted-foreground">{selectedSpan.duration_ms}ms · {selectedSpan.kind}</div>
                      {Object.entries(selectedSpan.attributes ?? {}).slice(0, 5).map(([k, v]) => (
                        <div key={k} className="font-mono">
                          <span className="text-muted-foreground">{k}:</span> {String(v)}
                        </div>
                      ))}
                    </div>
                  )}
                </>
              ) : (
                <p className="text-sm text-muted-foreground">
                  No trace found for this request. Ensure OTel tracing is configured.
                </p>
              )}
            </div>

            {/* Right 40%: Log entry */}
            <div className="lg:col-span-2 rounded-xl border bg-card p-4 space-y-3">
              <h2 className="text-sm font-semibold">Log Entry</h2>
              {ctx.log_entry ? (
                <dl className="space-y-2 text-sm">
                  {[
                    { label: "Method", value: ctx.log_entry.method },
                    { label: "Path", value: ctx.log_entry.path },
                    { label: "Status", value: String(ctx.log_entry.status) },
                    { label: "Latency", value: `${ctx.log_entry.latency_ms}ms` },
                    { label: "Route", value: ctx.log_entry.route_name || "—" },
                    { label: "Consumer", value: ctx.log_entry.consumer_name || "—" },
                    { label: "Request ID", value: ctx.request_id },
                    ...(ctx.log_entry.error ? [{ label: "Error", value: ctx.log_entry.error }] : []),
                  ].map(({ label, value }) => (
                    <div key={label} className="flex gap-2">
                      <dt className="w-24 shrink-0 text-muted-foreground">{label}</dt>
                      <dd className="font-mono text-xs truncate">{value}</dd>
                    </div>
                  ))}
                </dl>
              ) : (
                <p className="text-sm text-muted-foreground">Log entry not found.</p>
              )}
            </div>
          </div>
        </>
      )}
    </div>
  )
}
