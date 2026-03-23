"use client"

import * as React from "react"
import Link from "next/link"
import { Copy, Check, ExternalLink } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet"
import { cn } from "@/lib/utils"
import type { RequestLog } from "@/lib/api/types"

// Re-export so existing imports from other files still work
export type { RequestLog }

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function statusVariant(code: number) {
  if (code >= 200 && code < 300) return "success" as const
  if (code >= 400 && code < 500) return "warning" as const
  return "error" as const
}

function methodColor(method: string) {
  const colors: Record<string, string> = {
    GET: "text-emerald-400",
    POST: "text-blue-400",
    PUT: "text-amber-400",
    PATCH: "text-orange-400",
    DELETE: "text-red-400",
  }
  return colors[method.toUpperCase()] ?? "text-muted-foreground"
}

function CopyButton({ value }: { value: string }) {
  const [copied, setCopied] = React.useState(false)

  function handleCopy() {
    navigator.clipboard.writeText(value)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <Button variant="ghost" size="icon-sm" onClick={handleCopy}>
      {copied ? (
        <Check className="h-3 w-3 text-emerald-400" />
      ) : (
        <Copy className="h-3 w-3" />
      )}
    </Button>
  )
}

function KeyValueTable({ data }: { data: Record<string, string> }) {
  const entries = Object.entries(data)
  if (entries.length === 0) return <p className="text-xs text-muted-foreground">None</p>

  return (
    <div className="rounded-md border border-border overflow-hidden">
      <table className="w-full text-xs">
        <tbody>
          {entries.map(([key, val]) => (
            <tr key={key} className="border-b border-border last:border-0">
              <td className="px-2 py-1.5 font-mono font-medium text-muted-foreground bg-muted/50 w-1/3 align-top">
                {key}
              </td>
              <td className="px-2 py-1.5 font-mono break-all">{val}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function JsonBlock({ data }: { data: unknown }) {
  if (data == null) return <p className="text-xs text-muted-foreground">No body</p>

  return (
    <pre className="font-mono text-xs bg-muted p-3 rounded-md overflow-auto max-h-[300px]">
      {typeof data === "string" ? data : JSON.stringify(data, null, 2)}
    </pre>
  )
}

// ---------------------------------------------------------------------------
// LogDetailSheet
// ---------------------------------------------------------------------------

interface LogDetailSheetProps {
  log: RequestLog | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function LogDetailSheet({ log, open, onOpenChange }: LogDetailSheetProps) {
  if (!log) return null

  const statusCode = log.status

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="sm:max-w-xl w-full overflow-y-auto">
        <SheetHeader>
          <SheetTitle>Request Detail</SheetTitle>
          <SheetDescription>
            {log.method} {log.path}
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-6 px-4 pb-6">
          {/* Summary row */}
          <div className="flex flex-wrap items-center gap-2">
            <span className={cn("font-mono font-bold text-sm", methodColor(log.method))}>
              {log.method}
            </span>
            <span className="font-mono text-sm truncate max-w-[200px]">{log.path}</span>
            <Badge variant={statusVariant(statusCode)}>{statusCode}</Badge>
            <span className="text-xs text-muted-foreground">{log.latency_ms}ms</span>
            <span className="text-xs text-muted-foreground ml-auto">
              {new Date(log.timestamp).toLocaleString()}
            </span>
          </div>

          {/* Metadata */}
          <div className="space-y-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Metadata
            </h3>
            <div className="grid grid-cols-2 gap-2 text-xs">
              {log.request_id && (
                <div>
                  <span className="text-muted-foreground">Request ID</span>
                  <div className="flex items-center gap-1 font-mono">
                    <span className="truncate">{log.request_id}</span>
                    <CopyButton value={log.request_id} />
                  </div>
                </div>
              )}
              {log.route_name && (
                <div>
                  <span className="text-muted-foreground">Route</span>
                  <p className="font-mono">{log.route_name}</p>
                </div>
              )}
              {log.consumer_name && (
                <div>
                  <span className="text-muted-foreground">Consumer</span>
                  <p className="font-mono">{log.consumer_name}</p>
                </div>
              )}
              {log.ip && (
                <div>
                  <span className="text-muted-foreground">IP</span>
                  <p className="font-mono">{log.ip}</p>
                </div>
              )}
              {log.user_agent && (
                <div className="col-span-2">
                  <span className="text-muted-foreground">User Agent</span>
                  <p className="font-mono text-[11px] break-all">{log.user_agent}</p>
                </div>
              )}
            </div>
          </div>

          {/* Error section */}
          {log.error && (
            <div className="rounded-md bg-destructive/10 border border-destructive/20 p-3">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-destructive mb-1">
                Error
              </h3>
              <p className="font-mono text-xs text-destructive">{log.error}</p>
            </div>
          )}

          {/* Request section */}
          <div className="space-y-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Request Headers
            </h3>
            {log.request_headers ? (
              <KeyValueTable data={log.request_headers} />
            ) : (
              <p className="text-xs text-muted-foreground">None</p>
            )}
          </div>

          <div className="space-y-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Request Body
            </h3>
            <JsonBlock data={log.request_body} />
          </div>

          {/* Response section */}
          <div className="space-y-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Response Headers
            </h3>
            {log.response_headers ? (
              <KeyValueTable data={log.response_headers} />
            ) : (
              <p className="text-xs text-muted-foreground">None</p>
            )}
          </div>

          <div className="space-y-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Response Body
            </h3>
            <JsonBlock data={log.response_body} />
          </div>

          {/* Deep-link to trace & metrics context */}
          {log.request_id && (
            <div className="pt-2 border-t border-border">
              <Link
                href={`/observability/requests/${log.request_id}`}
                className="inline-flex w-full items-center justify-center gap-2 rounded-md border border-input bg-background px-3 py-2 text-sm font-medium shadow-sm hover:bg-accent hover:text-accent-foreground transition-colors"
              >
                <ExternalLink className="h-3.5 w-3.5" />
                View Trace &amp; Metrics
              </Link>
            </div>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}
