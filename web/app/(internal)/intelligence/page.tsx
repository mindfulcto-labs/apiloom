"use client"

import { useCallback, useEffect, useState } from "react"
import { Activity, GitBranch, Maximize2, Minimize2 } from "lucide-react"
import { DependencyGraph } from "@/components/intelligence/dependency-graph"
import { LiveTopology } from "@/components/intelligence/live-topology"
import { ObjectDetailPanel } from "@/components/intelligence/object-detail-panel"
import {
  GraphControls,
  NODE_TYPES,
  type TimeRange,
} from "@/components/intelligence/graph-controls"
import {
  fetchDependencyGraph,
  type GraphData,
} from "@/lib/api/graph"

// ---------------------------------------------------------------------------
// Root node ID — the org-level entry point for the full graph
// ---------------------------------------------------------------------------

const ROOT_NODE_ID = "org"

type ViewMode = "live" | "graph"

// ---------------------------------------------------------------------------
// Intelligence Graph Page
// ---------------------------------------------------------------------------

export default function IntelligencePage() {
  const [graphData, setGraphData] = useState<GraphData | null>(null)
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null)
  const [depth, setDepth] = useState(3)
  const [searchQuery, setSearchQuery] = useState("")
  const [enabledTypes, setEnabledTypes] = useState<Set<string>>(
    () => new Set(NODE_TYPES.map((nt) => nt.key))
  )
  const [focusNodeId, setFocusNodeId] = useState(ROOT_NODE_ID)
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [viewMode, setViewMode] = useState<ViewMode>("live")
  const [isFullscreen, setIsFullscreen] = useState(false)
  const [confidenceMin, setConfidenceMin] = useState(0)
  const [timeRange, setTimeRange] = useState<TimeRange>("all")

  // Fetch graph data when focus node or depth changes
  useEffect(() => {
    let cancelled = false
    setIsLoading(true)
    setError(null)

    fetchDependencyGraph(focusNodeId, depth)
      .then((data) => {
        if (!cancelled) {
          setGraphData(data)
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load graph")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [focusNodeId, depth])

  // Exit fullscreen on Escape
  useEffect(() => {
    if (!isFullscreen) return

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setIsFullscreen(false)
      }
    }
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [isFullscreen])

  const handleToggleType = useCallback((type: string) => {
    setEnabledTypes((prev) => {
      const next = new Set(prev)
      if (next.has(type)) {
        next.delete(type)
      } else {
        next.add(type)
      }
      return next
    })
  }, [])

  const handleNodeDoubleClick = useCallback((nodeId: string) => {
    setFocusNodeId(nodeId)
    setSelectedNodeId(null)
  }, [])

  // Shared graph content
  const graphContent = error ? (
    <div className="flex h-full items-center justify-center text-destructive">
      {error}
    </div>
  ) : isLoading ? (
    <div className="flex h-full items-center justify-center text-muted-foreground">
      <div className="flex flex-col items-center gap-2">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-muted border-t-primary" />
        <span className="text-sm">Loading dependency graph...</span>
      </div>
    </div>
  ) : viewMode === "live" ? (
    <LiveTopology
      graphData={graphData}
      enabledTypes={enabledTypes}
      searchQuery={searchQuery}
      selectedNodeId={selectedNodeId}
      onNodeSelect={setSelectedNodeId}
      onNodeDoubleClick={handleNodeDoubleClick}
    />
  ) : (
    <DependencyGraph
      graphData={graphData}
      enabledTypes={enabledTypes}
      searchQuery={searchQuery}
      selectedNodeId={selectedNodeId}
      onNodeSelect={setSelectedNodeId}
      onNodeDoubleClick={handleNodeDoubleClick}
      confidenceMin={confidenceMin}
      timeRange={timeRange}
    />
  )

  // Fullscreen overlay
  if (isFullscreen) {
    return (
      <div className="fixed inset-0 z-50 flex flex-col bg-background">
        {/* Fullscreen header */}
        <div className="flex items-center justify-between border-b border-border px-4 py-2">
          <div className="flex items-center gap-3">
            {/* View toggle */}
            <ViewToggle viewMode={viewMode} onChange={setViewMode} />
            <span className="text-sm text-muted-foreground">Intelligence Graph</span>
          </div>
          <button
            onClick={() => setIsFullscreen(false)}
            className="rounded-md border border-border p-1.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            title="Exit fullscreen (Esc)"
          >
            <Minimize2 className="h-4 w-4" />
          </button>
        </div>

        {/* Graph area */}
        <div className="flex flex-1 overflow-hidden">
          <div className={`relative flex-1 ${selectedNodeId ? "" : ""}`}>
            {graphContent}

            {/* Focus breadcrumb */}
            {focusNodeId !== ROOT_NODE_ID && (
              <button
                onClick={() => {
                  setFocusNodeId(ROOT_NODE_ID)
                  setSelectedNodeId(null)
                }}
                className="absolute left-3 top-3 z-10 rounded-md border border-border bg-card/80 px-2 py-1 text-xs text-muted-foreground backdrop-blur hover:text-foreground"
              >
                Back to full graph
              </button>
            )}
          </div>

          {/* Object detail panel in fullscreen */}
          {selectedNodeId && (
            <div className="w-[320px] border-l border-border">
              <ObjectDetailPanel
                selectedNodeId={selectedNodeId}
                onClose={() => setSelectedNodeId(null)}
                onNavigate={handleNodeDoubleClick}
              />
            </div>
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-3">
      {/* Controls bar */}
      <div className="flex items-center gap-3">
        {/* View toggle */}
        <ViewToggle viewMode={viewMode} onChange={setViewMode} />

        {/* Graph controls — hide depth in live mode */}
        <div className="flex-1">
          <GraphControls
            enabledTypes={enabledTypes}
            onToggleType={handleToggleType}
            depth={depth}
            onDepthChange={setDepth}
            searchQuery={searchQuery}
            onSearchChange={setSearchQuery}
            hideDepth={viewMode === "live"}
            confidenceMin={confidenceMin}
            onConfidenceChange={setConfidenceMin}
            timeRange={timeRange}
            onTimeRangeChange={setTimeRange}
          />
        </div>

        {/* Fullscreen toggle */}
        <button
          onClick={() => setIsFullscreen(true)}
          className="rounded-md border border-border bg-card p-2 text-muted-foreground hover:bg-muted hover:text-foreground"
          title="Fullscreen"
        >
          <Maximize2 className="h-4 w-4" />
        </button>
      </div>

      {/* Main content: graph + detail panel */}
      <div className="flex gap-3" style={{ height: "calc(100vh - 280px)" }}>
        {/* Graph area */}
        <div
          className={`relative overflow-hidden rounded-lg border border-border bg-card ${
            selectedNodeId ? "w-[70%]" : "w-full"
          } transition-all`}
        >
          {graphContent}

          {/* Focus breadcrumb */}
          {focusNodeId !== ROOT_NODE_ID && (
            <button
              onClick={() => {
                setFocusNodeId(ROOT_NODE_ID)
                setSelectedNodeId(null)
              }}
              className="absolute left-3 top-3 rounded-md border border-border bg-card/80 px-2 py-1 text-xs text-muted-foreground backdrop-blur hover:text-foreground"
            >
              Back to full graph
            </button>
          )}
        </div>

        {/* Object detail panel (conditionally rendered) */}
        {selectedNodeId && (
          <div className="w-[30%] min-w-[280px]">
            <ObjectDetailPanel
              selectedNodeId={selectedNodeId}
              onClose={() => setSelectedNodeId(null)}
              onNavigate={handleNodeDoubleClick}
            />
          </div>
        )}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// View Toggle (segmented control)
// ---------------------------------------------------------------------------

function ViewToggle({
  viewMode,
  onChange,
}: {
  viewMode: ViewMode
  onChange: (mode: ViewMode) => void
}) {
  return (
    <div className="inline-flex rounded-lg border border-border bg-muted p-0.5">
      <button
        onClick={() => onChange("live")}
        className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1 text-xs font-medium transition-all ${
          viewMode === "live"
            ? "bg-background text-foreground shadow-sm"
            : "text-muted-foreground hover:text-foreground"
        }`}
      >
        <Activity className="h-3 w-3" />
        Live
      </button>
      <button
        onClick={() => onChange("graph")}
        className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1 text-xs font-medium transition-all ${
          viewMode === "graph"
            ? "bg-background text-foreground shadow-sm"
            : "text-muted-foreground hover:text-foreground"
        }`}
      >
        <GitBranch className="h-3 w-3" />
        Graph
      </button>
    </div>
  )
}
