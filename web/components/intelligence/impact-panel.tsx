"use client"

import { useCallback, useEffect, useState } from "react"
import { X } from "lucide-react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import {
  fetchImpactAnalysis,
  type GraphData,
  type ImpactResult,
} from "@/lib/api/graph"
import { getNodeColor } from "./graph-controls"

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

interface ImpactPanelProps {
  selectedNodeId: string | null
  graphData: GraphData | null
  onClose: () => void
}

// ---------------------------------------------------------------------------
// Impact Panel
// ---------------------------------------------------------------------------

export function ImpactPanel({
  selectedNodeId,
  graphData,
  onClose,
}: ImpactPanelProps) {
  const [impacted, setImpacted] = useState<ImpactResult[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Find selected node metadata from graph data
  const selectedNode = graphData?.nodes.find((n) => n.id === selectedNodeId)

  useEffect(() => {
    if (!selectedNodeId) {
      setImpacted([])
      return
    }

    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchImpactAnalysis(selectedNodeId)
      .then((results) => {
        if (!cancelled) {
          setImpacted(results.sort((a, b) => b.impactScore - a.impactScore))
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load impact analysis")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [selectedNodeId])

  // Severity color based on impact score
  const getSeverityColor = useCallback((score: number): string => {
    if (score > 0.7) return "#ef4444"
    if (score > 0.3) return "#eab308"
    return "#22c55e"
  }, [])

  const getSeverityLabel = useCallback((score: number): string => {
    if (score > 0.7) return "High"
    if (score > 0.3) return "Medium"
    return "Low"
  }, [])

  // Summary counts
  const affectedConsumers = impacted.filter(
    (i) => i.type.toLowerCase() === "consumer"
  ).length
  const affectedServices = impacted.filter(
    (i) => i.type.toLowerCase() === "service"
  ).length

  if (!selectedNodeId) {
    return (
      <Card className="h-full">
        <CardContent className="flex h-full items-center justify-center">
          <p className="text-sm text-muted-foreground">
            Select a node in the graph to see impact analysis
          </p>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card className="flex h-full flex-col overflow-hidden">
      <CardHeader className="flex-row items-start justify-between space-y-0 pb-3">
        <div className="space-y-1">
          <CardTitle className="text-sm font-medium text-muted-foreground">
            What if I change this?
          </CardTitle>
          {selectedNode && (
            <div className="flex items-center gap-2">
              <span
                className="inline-block h-3 w-3 rounded-full"
                style={{ backgroundColor: getNodeColor(selectedNode.type) }}
              />
              <span className="text-base font-semibold">
                {selectedNode.label}
              </span>
              <Badge variant="outline" className="text-[10px]">
                {selectedNode.type}
              </Badge>
            </div>
          )}
        </div>
        <button
          onClick={onClose}
          className="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
        >
          <X className="h-4 w-4" />
        </button>
      </CardHeader>

      <CardContent className="flex-1 overflow-y-auto pb-4">
        {isLoading ? (
          <div className="space-y-3">
            {Array.from({ length: 4 }).map((_, i) => (
              <div
                key={i}
                className="flex items-center gap-3 rounded-md border border-border p-3"
              >
                <div className="h-3 w-3 animate-pulse rounded-full bg-muted" />
                <div className="flex-1 space-y-1.5">
                  <div className="h-3 w-24 animate-pulse rounded bg-muted" />
                  <div className="h-2 w-full animate-pulse rounded bg-muted" />
                </div>
              </div>
            ))}
          </div>
        ) : error ? (
          <p className="text-sm text-destructive">{error}</p>
        ) : (
          <div className="space-y-4">
            {/* Summary */}
            <div className="flex gap-3">
              <div className="flex-1 rounded-md border border-border p-2 text-center">
                <div className="text-lg font-bold">{impacted.length}</div>
                <div className="text-[10px] text-muted-foreground">Total affected</div>
              </div>
              <div className="flex-1 rounded-md border border-border p-2 text-center">
                <div className="text-lg font-bold">{affectedServices}</div>
                <div className="text-[10px] text-muted-foreground">Services</div>
              </div>
              <div className="flex-1 rounded-md border border-border p-2 text-center">
                <div className="text-lg font-bold">{affectedConsumers}</div>
                <div className="text-[10px] text-muted-foreground">Consumers</div>
              </div>
            </div>

            {/* Impacted nodes list */}
            {impacted.length === 0 ? (
              <p className="text-center text-sm text-muted-foreground">
                No downstream dependencies found
              </p>
            ) : (
              <div className="space-y-2">
                {impacted.map((item) => (
                  <div
                    key={item.id}
                    className="flex items-center gap-3 rounded-md border border-border p-2.5"
                  >
                    {/* Type indicator */}
                    <span
                      className="inline-block h-2.5 w-2.5 shrink-0 rounded-full"
                      style={{ backgroundColor: getNodeColor(item.type) }}
                    />

                    {/* Label and type */}
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-sm font-medium">
                        {item.label}
                      </div>
                      <div className="flex items-center gap-1.5 text-[10px] text-muted-foreground">
                        <span>{item.type}</span>
                        <span>-</span>
                        <span>{item.hops} hop{item.hops !== 1 ? "s" : ""}</span>
                      </div>
                    </div>

                    {/* Impact score bar */}
                    <div className="flex w-16 flex-col items-end gap-0.5">
                      <span
                        className="text-[10px] font-medium"
                        style={{ color: getSeverityColor(item.impactScore) }}
                      >
                        {getSeverityLabel(item.impactScore)}
                      </span>
                      <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                        <div
                          className="h-full rounded-full transition-all"
                          style={{
                            width: `${Math.round(item.impactScore * 100)}%`,
                            backgroundColor: getSeverityColor(item.impactScore),
                          }}
                        />
                      </div>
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
