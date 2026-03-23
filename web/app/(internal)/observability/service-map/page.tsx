"use client"

import { useState, useMemo, useCallback, useRef } from "react"
import dynamic from "next/dynamic"
import { X, ExternalLink } from "lucide-react"
import { useServiceMap } from "@/lib/api/obs-hooks"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import type { ServiceMapNode, ServiceMapData } from "@/lib/api/obs-types"
import Link from "next/link"

// Lazy-load ForceGraph2D (canvas-based, SSR incompatible)
const ForceGraph2D = dynamic(
  () => import("react-force-graph-2d").then((m) => m.default),
  { ssr: false, loading: () => <GraphSkeleton /> }
)

// ---------------------------------------------------------------------------
// Health helpers
// ---------------------------------------------------------------------------

function healthColor(score: number): string {
  if (score >= 95) return "hsl(142, 70%, 45%)" // green
  if (score >= 85) return "hsl(38, 92%, 50%)"  // amber
  return "hsl(0, 72%, 51%)"                     // red
}

function healthLabel(score: number): string {
  if (score >= 95) return "Healthy"
  if (score >= 85) return "Degraded"
  return "Unhealthy"
}

function healthVariant(score: number): "success" | "warning" | "error" {
  if (score >= 95) return "success"
  if (score >= 85) return "warning"
  return "error"
}

// ---------------------------------------------------------------------------
// Convert ServiceMapData to ForceGraph data
// ---------------------------------------------------------------------------

interface GraphNode {
  id: string
  label: string
  type: string
  health_score: number
  rps: number
  error_rate: number
  // ForceGraph adds x, y, vx, vy after layout
  x?: number
  y?: number
}

interface GraphLink {
  source: string
  target: string
  throughput_rps: number
  avg_latency_ms: number
  error_rate: number
}

interface GraphData {
  nodes: GraphNode[]
  links: GraphLink[]
}

function toGraphData(data: ServiceMapData): GraphData {
  return {
    nodes: data.nodes.map((n) => ({
      id: n.id,
      label: n.label,
      type: n.type,
      health_score: n.health_score,
      rps: n.rps,
      error_rate: n.error_rate,
    })),
    links: data.edges.map((e) => ({
      source: e.source,
      target: e.target,
      throughput_rps: e.throughput_rps,
      avg_latency_ms: e.avg_latency_ms,
      error_rate: e.error_rate,
    })),
  }
}

// ---------------------------------------------------------------------------
// Skeletons
// ---------------------------------------------------------------------------

function GraphSkeleton() {
  return (
    <div className="flex h-full w-full items-center justify-center rounded-xl bg-muted/20">
      <div className="text-center space-y-2">
        <div className="h-4 w-40 animate-pulse rounded bg-muted mx-auto" />
        <p className="text-xs text-muted-foreground">Building service map...</p>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Node detail panel
// ---------------------------------------------------------------------------

function NodeDetailPanel({
  node,
  onClose,
}: {
  node: ServiceMapNode
  onClose: () => void
}) {
  const linkHref =
    node.type === "route"
      ? `/routes`
      : node.type === "consumer"
      ? `/consumers`
      : null

  return (
    <div className="absolute top-4 right-4 z-10 w-64 rounded-xl border bg-card p-4 shadow-lg space-y-3">
      <div className="flex items-start justify-between">
        <div className="space-y-1 flex-1 min-w-0">
          <div className="font-medium text-sm truncate">{node.label}</div>
          <Badge variant="secondary" className="text-[10px]">
            {node.type}
          </Badge>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 shrink-0"
          onClick={onClose}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      </div>

      <div className="space-y-1.5 text-xs">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Health</span>
          <Badge variant={healthVariant(node.health_score) as "success" | "warning" | "error"}>
            {healthLabel(node.health_score)} ({Math.round(node.health_score)}%)
          </Badge>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">RPS</span>
          <span className="font-mono">{node.rps.toFixed(1)}</span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Error rate</span>
          <span className="font-mono">{(node.error_rate * 100).toFixed(1)}%</span>
        </div>
      </div>

      {linkHref && (
        <Link
          href={linkHref}
          className="inline-flex items-center gap-1.5 text-xs text-primary hover:underline"
        >
          <ExternalLink className="h-3 w-3" />
          View in {node.type === "route" ? "Routes" : "Consumers"}
        </Link>
      )}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function ServiceMapPage() {
  const { data, isLoading } = useServiceMap()
  const [selectedNode, setSelectedNode] = useState<ServiceMapNode | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)

  const graphData = useMemo<GraphData>(
    () => (data ? toGraphData(data) : { nodes: [], links: [] }),
    [data]
  )

  const paintNode = useCallback((node: GraphNode, ctx: CanvasRenderingContext2D) => {
    const radius = 20
    const x = node.x ?? 0
    const y = node.y ?? 0

    // Node background circle
    ctx.beginPath()
    ctx.arc(x, y, radius, 0, 2 * Math.PI)
    ctx.fillStyle = healthColor(node.health_score)
    ctx.globalAlpha = 0.9
    ctx.fill()
    ctx.globalAlpha = 1

    // Border
    ctx.strokeStyle = "hsl(var(--border))"
    ctx.lineWidth = 1.5
    ctx.stroke()

    // Label below
    ctx.fillStyle = "hsl(var(--foreground))"
    ctx.font = "11px system-ui, sans-serif"
    ctx.textAlign = "center"
    ctx.textBaseline = "top"
    const label = node.label.length > 15 ? node.label.slice(0, 13) + "…" : node.label
    ctx.fillText(label, x, y + radius + 3)
  }, [])

  const handleNodeClick = useCallback(
    (node: GraphNode) => {
      const found = data?.nodes.find((n) => n.id === node.id) ?? null
      setSelectedNode(found)
    },
    [data]
  )

  return (
    <div className="space-y-4">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Service Map</h1>
        <p className="text-sm text-muted-foreground mt-1">
          Real-time topology with health signals from the last hour of traffic
        </p>
      </div>

      {/* Legend */}
      <div className="flex flex-wrap items-center gap-4 text-xs text-muted-foreground">
        {[
          { color: "hsl(142, 70%, 45%)", label: "Healthy (≥95%)" },
          { color: "hsl(38, 92%, 50%)", label: "Degraded (85-95%)" },
          { color: "hsl(0, 72%, 51%)", label: "Unhealthy (<85%)" },
        ].map(({ color, label }) => (
          <span key={label} className="flex items-center gap-1.5">
            <span
              className="inline-block h-3 w-3 rounded-full"
              style={{ background: color }}
            />
            {label}
          </span>
        ))}
        <span className="text-muted-foreground/60">Click a node for details</span>
      </div>

      {/* Graph canvas */}
      <div
        ref={containerRef}
        className="relative h-[calc(100vh-12rem)] w-full rounded-xl border bg-card overflow-hidden"
      >
        {isLoading ? (
          <GraphSkeleton />
        ) : !data || data.nodes.length === 0 ? (
          <div className="flex h-full items-center justify-center">
            <p className="text-sm text-muted-foreground">
              No traffic data yet. The service map builds from request traffic in the last hour.
            </p>
          </div>
        ) : (
          <ForceGraph2D
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            graphData={graphData as any}
            nodeId="id"
            nodeLabel="label"
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            nodeCanvasObject={paintNode as any}
            nodeCanvasObjectMode={() => "replace"}
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            linkLabel={(link: any) =>
              `${Math.round((link as GraphLink).throughput_rps)} rps | ${Math.round((link as GraphLink).avg_latency_ms)}ms`
            }
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            linkColor={(link: any) =>
              (link as GraphLink).error_rate > 0.1 ? "hsl(0,72%,51%)" : "hsl(var(--muted-foreground))"
            }
            linkDirectionalArrowLength={6}
            linkDirectionalArrowRelPos={1}
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            linkDirectionalParticles={(link: any) =>
              (link as GraphLink).error_rate > 0.05 ? 2 : 0
            }
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            onNodeClick={(node: any) => handleNodeClick(node as GraphNode)}
            backgroundColor="transparent"
            width={containerRef.current?.clientWidth ?? 800}
            height={containerRef.current?.clientHeight ?? 600}
          />
        )}

        {/* Node detail panel */}
        {selectedNode && (
          <NodeDetailPanel node={selectedNode} onClose={() => setSelectedNode(null)} />
        )}
      </div>
    </div>
  )
}
