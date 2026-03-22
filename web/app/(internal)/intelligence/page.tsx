"use client"

import { useCallback, useEffect, useState } from "react"
import { DependencyGraph } from "@/components/intelligence/dependency-graph"
import { ImpactPanel } from "@/components/intelligence/impact-panel"
import {
  GraphControls,
  NODE_TYPES,
} from "@/components/intelligence/graph-controls"
import {
  fetchDependencyGraph,
  type GraphData,
} from "@/lib/api/graph"

// ---------------------------------------------------------------------------
// Root node ID — the org-level entry point for the full graph
// ---------------------------------------------------------------------------

const ROOT_NODE_ID = "org"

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

  return (
    <div className="space-y-3">
      {/* Controls bar */}
      <GraphControls
        enabledTypes={enabledTypes}
        onToggleType={handleToggleType}
        depth={depth}
        onDepthChange={setDepth}
        searchQuery={searchQuery}
        onSearchChange={setSearchQuery}
      />

      {/* Main content: graph + impact panel */}
      <div className="flex gap-3" style={{ height: "calc(100vh - 280px)" }}>
        {/* Graph area */}
        <div
          className={`relative overflow-hidden rounded-lg border border-border bg-card ${
            selectedNodeId ? "w-[70%]" : "w-full"
          } transition-all`}
        >
          {error ? (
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
          ) : (
            <DependencyGraph
              graphData={graphData}
              enabledTypes={enabledTypes}
              searchQuery={searchQuery}
              selectedNodeId={selectedNodeId}
              onNodeSelect={setSelectedNodeId}
              onNodeDoubleClick={handleNodeDoubleClick}
            />
          )}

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

        {/* Impact panel (conditionally rendered) */}
        {selectedNodeId && (
          <div className="w-[30%] min-w-[280px]">
            <ImpactPanel
              selectedNodeId={selectedNodeId}
              graphData={graphData}
              onClose={() => setSelectedNodeId(null)}
            />
          </div>
        )}
      </div>
    </div>
  )
}
