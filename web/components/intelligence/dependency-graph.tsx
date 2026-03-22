"use client"

import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import dynamic from "next/dynamic"
import type { ForceGraphMethods } from "react-force-graph-2d"
import type { GraphData as APIGraphData } from "@/lib/api/graph"
import { getNodeColor } from "./graph-controls"

// react-force-graph-2d uses canvas and window — must be client-only
const ForceGraph2D = dynamic(() => import("react-force-graph-2d"), {
  ssr: false,
})

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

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

interface DependencyGraphProps {
  graphData: APIGraphData | null
  enabledTypes: Set<string>
  searchQuery: string
  selectedNodeId: string | null
  onNodeSelect: (nodeId: string | null) => void
  onNodeDoubleClick: (nodeId: string) => void
  confidenceMin?: number
  timeRange?: "all" | "24h" | "7d" | "30d"
}

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

export function DependencyGraph({
  graphData,
  enabledTypes,
  searchQuery,
  selectedNodeId,
  onNodeSelect,
  onNodeDoubleClick,
  confidenceMin = 0,
  timeRange = "all",
}: DependencyGraphProps) {
  const fgRef = useRef<ForceGraphMethods | undefined>(undefined)
  const containerRef = useRef<HTMLDivElement>(null)
  const [dimensions, setDimensions] = useState({ width: 800, height: 500 })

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

  // Custom node rendering for labels
  const paintNode = useCallback(
    (node: AnyNode, ctx: CanvasRenderingContext2D, globalScale: number) => {
      const label = (node.label as string) ?? (node.id as string) ?? ""
      const fontSize = 12 / globalScale
      const nodeType = (node.type as string) ?? ""
      const color = getNodeColor(nodeType)
      const isSelected = node.id === selectedNodeId
      const radius = isSelected ? 7 : 5

      // Node circle
      ctx.beginPath()
      ctx.arc(node.x ?? 0, node.y ?? 0, radius, 0, 2 * Math.PI)
      ctx.fillStyle = color
      ctx.fill()

      if (isSelected) {
        ctx.strokeStyle = document.documentElement.classList.contains("dark") ? "#ffffff" : "#000000"
        ctx.lineWidth = 2 / globalScale
        ctx.stroke()
      }

      // Label
      ctx.font = `${fontSize}px Inter, sans-serif`
      ctx.textAlign = "center"
      ctx.textBaseline = "top"
      const isDark = document.documentElement.classList.contains("dark")
      ctx.fillStyle = isSelected
        ? (isDark ? "#ffffff" : "#000000")
        : (isDark ? "rgba(255,255,255,0.8)" : "rgba(0,0,0,0.7)")
      ctx.fillText(label, node.x ?? 0, (node.y ?? 0) + radius + 2)
    },
    [selectedNodeId]
  )

  const paintNodePointerArea = useCallback(
    (node: AnyNode, color: string, ctx: CanvasRenderingContext2D) => {
      const radius = 8
      ctx.beginPath()
      ctx.arc(node.x ?? 0, node.y ?? 0, radius, 0, 2 * Math.PI)
      ctx.fillStyle = color
      ctx.fill()
    },
    []
  )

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
    <div ref={containerRef} className="h-full w-full">
      <ForceGraph2D
        ref={fgRef}
        graphData={filteredData}
        width={dimensions.width}
        height={dimensions.height}
        backgroundColor="transparent"
        nodeCanvasObject={paintNode}
        nodeCanvasObjectMode={() => "replace"}
        nodePointerAreaPaint={paintNodePointerArea}
        linkLabel={(link: AnyLink) =>
          `${link.relationship} (${Math.round(link.confidence * 100)}%)`
        }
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
