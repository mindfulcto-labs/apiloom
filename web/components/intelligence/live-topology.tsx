"use client"

import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import dynamic from "next/dynamic"
import type { ForceGraphMethods } from "react-force-graph-2d"
import type { GraphData as APIGraphData } from "@/lib/api/graph"
import { fetchLiveMetrics, type LiveMetrics } from "@/lib/api/graph"
import { getNodeColor } from "./graph-controls"
import { paintTopologyNode, buildTooltipContent } from "./topology-node"

// react-force-graph-2d uses canvas and window — must be client-only
const ForceGraph2D = dynamic(() => import("react-force-graph-2d"), {
  ssr: false,
})

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type AnyNode = Record<string, any>
// eslint-disable-next-line @typescript-eslint/no-explicit-any
type AnyLink = Record<string, any>

interface FGGraphData {
  nodes: AnyNode[]
  links: AnyLink[]
}

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

interface LiveTopologyProps {
  graphData: APIGraphData | null
  enabledTypes: Set<string>
  searchQuery: string
  selectedNodeId: string | null
  onNodeSelect: (nodeId: string | null) => void
  onNodeDoubleClick: (nodeId: string) => void
}

// ---------------------------------------------------------------------------
// Live Topology Component
// ---------------------------------------------------------------------------

export function LiveTopology({
  graphData,
  enabledTypes,
  searchQuery,
  selectedNodeId,
  onNodeSelect,
  onNodeDoubleClick,
}: LiveTopologyProps) {
  const fgRef = useRef<ForceGraphMethods | undefined>(undefined)
  const containerRef = useRef<HTMLDivElement>(null)
  const [dimensions, setDimensions] = useState({ width: 800, height: 500 })
  const [metrics, setMetrics] = useState<Record<string, LiveMetrics>>({})
  const [lastUpdated, setLastUpdated] = useState<Date>(new Date())
  const animFrameRef = useRef<number>(0)
  const metricsRef = useRef<Record<string, LiveMetrics>>(metrics)

  // Keep metricsRef in sync
  useEffect(() => {
    metricsRef.current = metrics
  }, [metrics])

  // Track container size
  useEffect(() => {
    const el = containerRef.current
    if (!el) return

    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const { width, height } = entry.contentRect
        setDimensions({ width: Math.floor(width), height: Math.floor(height) })
      }
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  // Convert API graph data to force-graph format with filtering
  const filteredData: FGGraphData = useMemo(() => {
    if (!graphData) return { nodes: [], links: [] }

    const lowerQuery = searchQuery.toLowerCase()

    const visibleNodes = graphData.nodes.filter((n) => {
      if (!enabledTypes.has(n.type)) return false
      if (lowerQuery && !n.label.toLowerCase().includes(lowerQuery)) return false
      return true
    })

    const visibleIds = new Set(visibleNodes.map((n) => n.id))

    const visibleLinks = graphData.edges
      .filter((e) => visibleIds.has(e.source) && visibleIds.has(e.target))
      .map((e) => ({
        source: e.source,
        target: e.target,
        relationship: e.relationship,
        confidence: e.confidence,
      }))

    return {
      nodes: visibleNodes.map((n) => ({
        id: n.id,
        type: n.type,
        label: n.label,
        metadata: n.metadata,
      })),
      links: visibleLinks,
    }
  }, [graphData, enabledTypes, searchQuery])

  // Poll live metrics every 5 seconds
  useEffect(() => {
    if (!graphData || graphData.nodes.length === 0) return

    const nodeIds = graphData.nodes.map((n) => n.id)

    const pollMetrics = () => {
      fetchLiveMetrics(nodeIds)
        .then((data) => {
          setMetrics(data)
          setLastUpdated(new Date())
        })
        .catch(() => {
          // Silently ignore — keep stale metrics
        })
    }

    // Initial fetch
    pollMetrics()

    const interval = setInterval(pollMetrics, 5000)
    return () => clearInterval(interval)
  }, [graphData])

  // Animation loop for pulsing — re-render canvas at ~30fps
  useEffect(() => {
    let running = true

    const tick = () => {
      if (!running) return
      // Force re-render of the canvas by tickling the graph
      fgRef.current?.d3ReheatSimulation?.()
      animFrameRef.current = requestAnimationFrame(tick)
    }

    // Start a throttled animation loop (~30fps)
    const startAnim = () => {
      if (!running) return
      fgRef.current?.d3ReheatSimulation?.()
      animFrameRef.current = window.setTimeout(startAnim, 33) as unknown as number
    }

    startAnim()

    return () => {
      running = false
      clearTimeout(animFrameRef.current)
      cancelAnimationFrame(animFrameRef.current)
    }
  }, [])

  // Zoom to fit when data changes
  useEffect(() => {
    const timer = setTimeout(() => {
      fgRef.current?.zoomToFit(400, 40)
    }, 300)
    return () => clearTimeout(timer)
  }, [filteredData])

  const handleNodeClick = useCallback(
    (node: AnyNode) => {
      const id = node.id as string
      onNodeSelect(id === selectedNodeId ? null : id)
    },
    [onNodeSelect, selectedNodeId]
  )

  const handleNodeDblClick = useCallback(
    (node: AnyNode) => {
      onNodeDoubleClick(node.id as string)
    },
    [onNodeDoubleClick]
  )

  const handleBackgroundClick = useCallback(() => {
    onNodeSelect(null)
  }, [onNodeSelect])

  // Custom painting with pulsing topology nodes
  const paintNode = useCallback(
    (node: AnyNode, ctx: CanvasRenderingContext2D, globalScale: number) => {
      paintTopologyNode(node, ctx, globalScale, selectedNodeId, metricsRef.current, Date.now())
    },
    [selectedNodeId]
  )

  const paintNodePointerArea = useCallback(
    (node: AnyNode, color: string, ctx: CanvasRenderingContext2D) => {
      const m = metricsRef.current[node.id as string]
      const radius = m ? 8 + (Math.min(m.rps, 500) / 500) * 16 + 4 : 12
      ctx.beginPath()
      ctx.arc(node.x ?? 0, node.y ?? 0, radius, 0, 2 * Math.PI)
      ctx.fillStyle = color
      ctx.fill()
    },
    []
  )

  const nodeLabel = useCallback(
    (node: AnyNode) => buildTooltipContent(node, metricsRef.current),
    []
  )

  // "Last updated" relative time
  const secondsAgo = Math.round((Date.now() - lastUpdated.getTime()) / 1000)

  if (!graphData) {
    return (
      <div
        ref={containerRef}
        className="flex h-full w-full items-center justify-center text-muted-foreground"
      >
        Loading graph...
      </div>
    )
  }

  if (filteredData.nodes.length === 0) {
    return (
      <div
        ref={containerRef}
        className="flex h-full w-full items-center justify-center text-muted-foreground"
      >
        No nodes match the current filters
      </div>
    )
  }

  return (
    <div ref={containerRef} className="relative h-full w-full">
      {/* Live indicator */}
      <div className="absolute right-3 top-3 z-10 flex items-center gap-2 rounded-md border border-border bg-card/80 px-2.5 py-1.5 backdrop-blur">
        <span className="relative flex h-2.5 w-2.5">
          <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75" />
          <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-emerald-500" />
        </span>
        <span className="text-xs font-medium text-foreground">Live</span>
        <span className="text-[10px] text-muted-foreground">
          {secondsAgo < 2 ? "just now" : `${secondsAgo}s ago`}
        </span>
      </div>

      <ForceGraph2D
        ref={fgRef}
        graphData={filteredData}
        width={dimensions.width}
        height={dimensions.height}
        backgroundColor="transparent"
        nodeCanvasObject={paintNode}
        nodeCanvasObjectMode={() => "replace"}
        nodePointerAreaPaint={paintNodePointerArea}
        nodeLabel={nodeLabel}
        linkColor={() => "rgba(255,255,255,0.15)"}
        linkWidth={(link: AnyLink) => Math.max(1, (link.confidence as number) * 3)}
        linkDirectionalArrowLength={4}
        linkDirectionalArrowRelPos={1}
        onNodeClick={handleNodeClick}
        onNodeRightClick={handleNodeDblClick}
        onBackgroundClick={handleBackgroundClick}
        enableZoomInteraction={true}
        enablePanInteraction={true}
        cooldownTicks={100}
        d3AlphaDecay={0.02}
        d3VelocityDecay={0.3}
      />
    </div>
  )
}
