"use client"

import { useCallback, useEffect, useState } from "react"
import { X, ChevronRight } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import {
  fetchNodeDetail,
  fetchImpactAnalysis,
  type NodeDetail,
  type NodeDetailEdge,
  type ImpactResult,
} from "@/lib/api/graph"
import { getNodeColor } from "./graph-controls"

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

interface ObjectDetailPanelProps {
  selectedNodeId: string | null
  onClose: () => void
  onNavigate?: (nodeId: string) => void
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/** Format an action key like "attach_block" -> "Attach block" */
function formatAction(action: string): string {
  return action
    .replace(/_/g, " ")
    .replace(/^./, (c) => c.toUpperCase())
}

/** Destructive actions that should render in danger style */
const DESTRUCTIVE_ACTIONS = new Set(["suspend", "kill", "deprecate", "delete"])

function isDestructive(action: string): boolean {
  return DESTRUCTIVE_ACTIONS.has(action.toLowerCase())
}

// ---------------------------------------------------------------------------
// Skeleton loader
// ---------------------------------------------------------------------------

function PanelSkeleton() {
  return (
    <div className="space-y-3 p-4">
      {Array.from({ length: 3 }).map((_, i) => (
        <div key={i} className="h-4 w-full animate-pulse rounded bg-muted" />
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Properties Tab
// ---------------------------------------------------------------------------

function PropertiesTab({ metadata }: { metadata: Record<string, unknown> }) {
  const entries = Object.entries(metadata).filter(
    ([, v]) => v !== null && v !== undefined && v !== ""
  )

  if (entries.length === 0) {
    return (
      <p className="text-xs text-muted-foreground py-2">No properties available</p>
    )
  }

  return (
    <div className="space-y-1">
      {entries.map(([key, value]) => (
        <div key={key} className="flex gap-2 text-xs">
          <span className="w-1/3 shrink-0 text-muted-foreground truncate">{key}</span>
          <span className="flex-1 font-mono break-all">
            {typeof value === "boolean"
              ? value ? "true" : "false"
              : typeof value === "object"
              ? JSON.stringify(value)
              : String(value)}
          </span>
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Relationships Tab
// ---------------------------------------------------------------------------

function RelationshipsTab({
  edges,
  onNavigate,
}: {
  edges: NodeDetailEdge[]
  onNavigate?: (nodeId: string) => void
}) {
  const outbound = edges.filter((e) => e.direction === "outbound")
  const inbound = edges.filter((e) => e.direction === "inbound")

  function EdgeGroup({
    label,
    items,
  }: {
    label: string
    items: NodeDetailEdge[]
  }) {
    if (items.length === 0) return null
    return (
      <div className="space-y-1.5">
        <p className="text-xs font-medium text-muted-foreground uppercase tracking-wide">
          {label}
        </p>
        {items.map((edge, i) => (
          <div
            key={i}
            className="flex items-center gap-2 rounded-md border border-border p-2 text-xs"
          >
            <span
              className="inline-block h-2.5 w-2.5 shrink-0 rounded-full"
              style={{ backgroundColor: getNodeColor(edge.peer_type) }}
            />
            <div className="min-w-0 flex-1">
              {onNavigate ? (
                <button
                  onClick={() => onNavigate(edge.peer_id)}
                  className="truncate font-medium text-primary hover:underline text-left"
                >
                  {edge.peer_label}
                  <ChevronRight className="ml-0.5 inline h-3 w-3" />
                </button>
              ) : (
                <span className="truncate font-medium">{edge.peer_label}</span>
              )}
              <div className="text-muted-foreground">
                <Badge variant="outline" className="text-[9px] mr-1">
                  {edge.relationship}
                </Badge>
                <span className="text-[10px]">{Math.round(edge.confidence * 100)}%</span>
              </div>
            </div>
          </div>
        ))}
      </div>
    )
  }

  if (edges.length === 0) {
    return (
      <p className="text-xs text-muted-foreground py-2">No relationships found</p>
    )
  }

  return (
    <div className="space-y-4">
      <EdgeGroup label="Outbound" items={outbound} />
      <EdgeGroup label="Inbound" items={inbound} />
    </div>
  )
}

// ---------------------------------------------------------------------------
// Impact Tab (extracted from ImpactPanel)
// ---------------------------------------------------------------------------

function ImpactTab({ nodeId }: { nodeId: string }) {
  const [impacted, setImpacted] = useState<ImpactResult[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchImpactAnalysis(nodeId)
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
  }, [nodeId])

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

  const affectedConsumers = impacted.filter((i) =>
    i.type.toLowerCase() === "consumer"
  ).length
  const affectedServices = impacted.filter((i) =>
    i.type.toLowerCase() === "service"
  ).length

  if (isLoading) return <PanelSkeleton />
  if (error) return <p className="text-xs text-destructive">{error}</p>

  return (
    <div className="space-y-4">
      {/* Summary cards */}
      <div className="flex gap-2">
        <div className="flex-1 rounded-md border border-border p-2 text-center">
          <div className="text-base font-bold">{impacted.length}</div>
          <div className="text-[10px] text-muted-foreground">Total affected</div>
        </div>
        <div className="flex-1 rounded-md border border-border p-2 text-center">
          <div className="text-base font-bold">{affectedServices}</div>
          <div className="text-[10px] text-muted-foreground">Services</div>
        </div>
        <div className="flex-1 rounded-md border border-border p-2 text-center">
          <div className="text-base font-bold">{affectedConsumers}</div>
          <div className="text-[10px] text-muted-foreground">Consumers</div>
        </div>
      </div>

      {/* Impacted node list */}
      {impacted.length === 0 ? (
        <p className="text-center text-xs text-muted-foreground">
          No downstream dependencies found
        </p>
      ) : (
        <div className="space-y-2">
          {impacted.map((item) => (
            <div
              key={item.id}
              className="flex items-center gap-2 rounded-md border border-border p-2"
            >
              <span
                className="inline-block h-2.5 w-2.5 shrink-0 rounded-full"
                style={{ backgroundColor: getNodeColor(item.type) }}
              />
              <div className="min-w-0 flex-1">
                <div className="truncate text-xs font-medium">{item.label}</div>
                <div className="text-[10px] text-muted-foreground">
                  {item.type} — {item.hops} hop{item.hops !== 1 ? "s" : ""}
                </div>
              </div>
              <div className="flex w-14 flex-col items-end gap-0.5">
                <span
                  className="text-[10px] font-medium"
                  style={{ color: getSeverityColor(item.impactScore) }}
                >
                  {getSeverityLabel(item.impactScore)}
                </span>
                <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full"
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
  )
}

// ---------------------------------------------------------------------------
// ObjectDetailPanel
// ---------------------------------------------------------------------------

export function ObjectDetailPanel({
  selectedNodeId,
  onClose,
  onNavigate,
}: ObjectDetailPanelProps) {
  const [detail, setDetail] = useState<NodeDetail | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!selectedNodeId) {
      setDetail(null)
      return
    }

    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchNodeDetail(selectedNodeId)
      .then((d) => {
        if (!cancelled) {
          setDetail(d)
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load node detail")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [selectedNodeId])

  if (!selectedNodeId) {
    return (
      <Card className="h-full">
        <CardContent className="flex h-full items-center justify-center">
          <p className="text-sm text-muted-foreground">
            Click a node to see its details
          </p>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card className="flex h-full flex-col overflow-hidden">
      {/* Header */}
      <CardHeader className="flex-row items-start justify-between space-y-0 pb-3">
        <div className="space-y-1 min-w-0 flex-1">
          {isLoading ? (
            <div className="h-4 w-32 animate-pulse rounded bg-muted" />
          ) : detail ? (
            <>
              <div className="flex items-center gap-2">
                <span
                  className="inline-block h-3 w-3 shrink-0 rounded-full"
                  style={{ backgroundColor: getNodeColor(detail.type) }}
                />
                <span className="truncate text-sm font-semibold">{detail.label}</span>
                <Badge variant="outline" className="text-[10px] shrink-0">
                  {detail.type}
                </Badge>
              </div>
              <p className="text-[10px] text-muted-foreground font-mono truncate">
                {detail.id}
              </p>
            </>
          ) : (
            <span className="text-sm text-muted-foreground">Node detail</span>
          )}
        </div>
        <button
          onClick={onClose}
          className="ml-2 shrink-0 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
        >
          <X className="h-4 w-4" />
        </button>
      </CardHeader>

      {/* Body */}
      <CardContent className="flex-1 overflow-y-auto pb-4">
        {isLoading ? (
          <PanelSkeleton />
        ) : error ? (
          <p className="text-sm text-destructive">{error}</p>
        ) : detail ? (
          <div className="space-y-4">
            <Tabs defaultValue="properties">
              <TabsList className="h-8 text-xs">
                <TabsTrigger value="properties" className="text-xs">Properties</TabsTrigger>
                <TabsTrigger value="relationships" className="text-xs">
                  Relationships
                  {detail.edges.length > 0 && (
                    <span className="ml-1 rounded bg-muted px-1 text-[10px]">
                      {detail.edges.length}
                    </span>
                  )}
                </TabsTrigger>
                <TabsTrigger value="impact" className="text-xs">Impact</TabsTrigger>
              </TabsList>

              <TabsContent value="properties" className="mt-3">
                <PropertiesTab metadata={detail.metadata} />
              </TabsContent>

              <TabsContent value="relationships" className="mt-3">
                <RelationshipsTab
                  edges={detail.edges}
                  onNavigate={onNavigate}
                />
              </TabsContent>

              <TabsContent value="impact" className="mt-3">
                <ImpactTab nodeId={detail.id} />
              </TabsContent>
            </Tabs>

            {/* Action buttons */}
            {detail.actions.length > 0 && (
              <div className="border-t border-border pt-3">
                <p className="mb-2 text-[10px] text-muted-foreground uppercase tracking-wide">
                  Actions
                </p>
                <div className="flex flex-wrap gap-1.5">
                  {detail.actions.map((action) => (
                    <Button
                      key={action}
                      variant={isDestructive(action) ? "destructive" : "outline"}
                      size="sm"
                      className="h-7 text-xs"
                      onClick={() => {
                        // TODO: Wire to control plane API mutations in Phase 5
                        console.log("Action triggered:", action, "on node:", detail.id)
                      }}
                    >
                      {formatAction(action)}
                    </Button>
                  ))}
                </div>
              </div>
            )}
          </div>
        ) : null}
      </CardContent>
    </Card>
  )
}
