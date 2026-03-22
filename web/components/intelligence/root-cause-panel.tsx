"use client"

import { useEffect, useState } from "react"
import { AlertTriangle, ChevronRight, GitCommit, Zap } from "lucide-react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import {
  fetchRootCause,
  fetchCorrelations,
  type RootCauseResponse,
  type CorrelationResult,
} from "@/lib/api/intelligence"

// ---------------------------------------------------------------------------
// Severity badge
// ---------------------------------------------------------------------------

function SeverityBadge({ severity }: { severity: string }) {
  const cls: Record<string, string> = {
    critical: "bg-red-500/10 text-red-600 border-red-500/20",
    high: "bg-orange-500/10 text-orange-600 border-orange-500/20",
    medium: "bg-yellow-500/10 text-yellow-600 border-yellow-500/20",
    low: "bg-green-500/10 text-green-600 border-green-500/20",
    info: "bg-blue-500/10 text-blue-600 border-blue-500/20",
  }
  const c = cls[severity.toLowerCase()] ?? cls.info
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium capitalize ${c}`}
    >
      {severity}
    </span>
  )
}

// ---------------------------------------------------------------------------
// Confidence bar
// ---------------------------------------------------------------------------

function ConfidenceBar({ value }: { value: number }) {
  const pct = Math.round(value * 100)
  const color = value >= 0.8 ? "#ef4444" : value >= 0.5 ? "#f59e0b" : "#6366f1"
  return (
    <div className="flex items-center gap-2">
      <div className="h-1.5 w-20 overflow-hidden rounded-full bg-muted">
        <div
          className="h-full rounded-full transition-all"
          style={{ width: `${pct}%`, backgroundColor: color }}
        />
      </div>
      <span className="text-[10px] text-muted-foreground">{pct}%</span>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Empty state
// ---------------------------------------------------------------------------

function EmptyState() {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-3 py-12 text-center">
      <Zap className="h-8 w-8 text-muted-foreground/40" />
      <div>
        <p className="text-sm font-medium text-muted-foreground">No anomaly selected</p>
        <p className="mt-1 text-xs text-muted-foreground/70">
          Enter an anomaly ID to trace the root cause
        </p>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Skeleton loader
// ---------------------------------------------------------------------------

function Skeleton() {
  return (
    <div className="space-y-4 p-1">
      <div className="h-16 animate-pulse rounded-lg border border-border bg-muted" />
      <div className="space-y-2">
        {Array.from({ length: 3 }).map((_, i) => (
          <div key={i} className="h-12 animate-pulse rounded-md border border-border bg-muted" />
        ))}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// RootCausePanel
// ---------------------------------------------------------------------------

interface Props {
  anomalyId: string | null
  onAnomalyIdChange: (id: string) => void
}

export function RootCausePanel({ anomalyId, onAnomalyIdChange }: Props) {
  const [inputValue, setInputValue] = useState(anomalyId ?? "")
  const [result, setResult] = useState<RootCauseResponse | null>(null)
  const [correlations, setCorrelations] = useState<CorrelationResult[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (anomalyId !== null) setInputValue(anomalyId)
  }, [anomalyId])

  useEffect(() => {
    if (!anomalyId) {
      setResult(null)
      setCorrelations([])
      return
    }

    let cancelled = false
    setIsLoading(true)
    setError(null)

    Promise.all([fetchRootCause(anomalyId), fetchCorrelations(anomalyId)])
      .then(([rc, corr]) => {
        if (!cancelled) {
          setResult(rc)
          setCorrelations(corr ?? [])
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load root cause analysis")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [anomalyId])

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    const trimmed = inputValue.trim()
    if (trimmed) onAnomalyIdChange(trimmed)
  }

  return (
    <div className="flex h-full flex-col gap-4">
      {/* Anomaly ID input */}
      <form onSubmit={handleSubmit} className="flex gap-2">
        <input
          value={inputValue}
          onChange={(e) => setInputValue(e.target.value)}
          placeholder="Enter anomaly ID (UUID)..."
          className="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/50"
        />
        <button
          type="submit"
          className="rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
        >
          Trace
        </button>
      </form>

      {/* Content */}
      {!anomalyId ? (
        <EmptyState />
      ) : isLoading ? (
        <Skeleton />
      ) : error ? (
        <div className="flex items-center gap-2 rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
          <AlertTriangle className="h-4 w-4 shrink-0" />
          {error}
        </div>
      ) : result ? (
        <div className="flex flex-1 flex-col gap-4 overflow-y-auto">
          {/* Summary */}
          <Card>
            <CardContent className="pt-4">
              <div className="flex items-start justify-between gap-2">
                <div>
                  <p className="text-base font-semibold">{result.node_label}</p>
                  <p className="mt-0.5 text-xs text-muted-foreground capitalize">
                    {result.anomaly_type.replace(/_/g, " ")}
                  </p>
                </div>
                <SeverityBadge severity={result.severity} />
              </div>

              {result.explanation && (
                <p className="mt-3 rounded-md bg-muted/50 p-3 text-sm text-muted-foreground">
                  {result.explanation}
                </p>
              )}
            </CardContent>
          </Card>

          {/* Causal chain */}
          {result.chain && result.chain.length > 0 && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">Causal Chain</CardTitle>
              </CardHeader>
              <CardContent className="space-y-1">
                {result.chain.map((entry, i) => (
                  <div key={i} className="flex items-center gap-2">
                    <div className="flex items-center gap-2 flex-1 rounded-md border border-border p-2.5">
                      <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-primary/10 text-[10px] font-bold text-primary">
                        {i + 1}
                      </span>
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-medium">{entry.node_label}</p>
                        <p className="text-[10px] text-muted-foreground">
                          {entry.metric.replace(/_/g, " ")} — z-score {entry.z_score.toFixed(2)}
                        </p>
                      </div>
                      <Badge variant="outline" className="text-[10px] capitalize">
                        {entry.node_type}
                      </Badge>
                    </div>
                    {i < result.chain.length - 1 && (
                      <ChevronRight className="h-3 w-3 shrink-0 text-muted-foreground" />
                    )}
                  </div>
                ))}
              </CardContent>
            </Card>
          )}

          {/* Config correlation */}
          {result.config_correlation && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm flex items-center gap-2">
                  <GitCommit className="h-4 w-4" />
                  Config Correlation
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-1.5 text-sm">
                  <div className="flex items-center justify-between">
                    <span className="text-muted-foreground">Version</span>
                    <span className="font-mono text-xs">{result.config_correlation.config_version}</span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-muted-foreground">Author</span>
                    <span>{result.config_correlation.author}</span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-muted-foreground">Changed at</span>
                    <span className="text-xs">
                      {new Date(result.config_correlation.changed_at).toLocaleString()}
                    </span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-muted-foreground">Confidence</span>
                    <ConfidenceBar value={result.config_correlation.confidence} />
                  </div>
                </div>
              </CardContent>
            </Card>
          )}

          {/* Config change correlations */}
          {correlations.length > 0 && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">Correlated Config Changes</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                {correlations.map((corr, i) => (
                  <div key={i} className="rounded-md border border-border p-3 space-y-2">
                    <div className="flex items-center justify-between">
                      <span className="font-mono text-xs text-muted-foreground">
                        v{corr.config_version}
                      </span>
                      <ConfidenceBar value={corr.confidence} />
                    </div>
                    <p className="text-xs text-muted-foreground">{corr.evidence}</p>
                    <div className="flex items-center justify-between text-[10px] text-muted-foreground">
                      <span>by {corr.author}</span>
                      <span>{new Date(corr.changed_at).toLocaleString()}</span>
                    </div>
                  </div>
                ))}
              </CardContent>
            </Card>
          )}
        </div>
      ) : null}
    </div>
  )
}
