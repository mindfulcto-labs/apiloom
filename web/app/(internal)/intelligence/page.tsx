"use client"

import { useCallback, useEffect, useState, Suspense } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
  Activity,
  GitBranch,
  Maximize2,
  Minimize2,
  TrendingUp,
  Zap,
  DollarSign,
  BarChart2,
} from "lucide-react"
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
import { ImpactAnalysisPanel } from "@/components/intelligence/impact-analysis"
import { RootCausePanel } from "@/components/intelligence/root-cause-panel"
import { CostAttributionPanel } from "@/components/intelligence/cost-attribution"
import { BaselinesTable } from "@/components/intelligence/baselines-table"

// ---------------------------------------------------------------------------
// Tab definitions
// ---------------------------------------------------------------------------

type Tab = "graph" | "impact" | "rootcause" | "cost" | "baselines"

const TABS: { key: Tab; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
  { key: "graph", label: "Graph", icon: GitBranch },
  { key: "impact", label: "Impact", icon: TrendingUp },
  { key: "rootcause", label: "Root Cause", icon: Zap },
  { key: "cost", label: "Cost", icon: DollarSign },
  { key: "baselines", label: "Baselines", icon: BarChart2 },
]

const ROOT_NODE_ID = "org"

type ViewMode = "live" | "graph"

// ---------------------------------------------------------------------------
// Intelligence Page
// ---------------------------------------------------------------------------

function IntelligencePageInner() {
  const router = useRouter()
  const searchParams = useSearchParams()

  // Derive active tab from URL, default to "graph"
  const tabParam = searchParams.get("tab") as Tab | null
  const activeTab: Tab = TABS.some((t) => t.key === tabParam) ? tabParam! : "graph"

  function setTab(tab: Tab) {
    const params = new URLSearchParams(searchParams.toString())
    params.set("tab", tab)
    router.replace(`?${params.toString()}`)
  }

  // Graph tab state
  const [graphData, setGraphData] = useState<GraphData | null>(null)
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null)
  const [depth, setDepth] = useState(3)
  const [searchQuery, setSearchQuery] = useState("")
  const [enabledTypes, setEnabledTypes] = useState<Set<string>>(
    () => new Set(NODE_TYPES.map((nt) => nt.key))
  )
  const [focusNodeId, setFocusNodeId] = useState(ROOT_NODE_ID)
  const [isLoading, setIsLoading] = useState(true)
  const [graphError, setGraphError] = useState<string | null>(null)
  const [viewMode, setViewMode] = useState<ViewMode>("live")
  const [isFullscreen, setIsFullscreen] = useState(false)
  const [confidenceMin, setConfidenceMin] = useState(0)
  const [timeRange, setTimeRange] = useState<TimeRange>("all")

  // Impact / root cause drill-down state (shared across tabs when navigating from graph)
  const [impactNodeId, setImpactNodeId] = useState<string | null>(null)
  const [rootCauseAnomalyId, setRootCauseAnomalyId] = useState<string | null>(null)

  // Fetch graph data
  useEffect(() => {
    let cancelled = false
    setIsLoading(true)
    setGraphError(null)

    fetchDependencyGraph(focusNodeId, depth)
      .then((data) => {
        if (!cancelled) {
          setGraphData(data)
          setIsLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setGraphError(err instanceof Error ? err.message : "Failed to load graph")
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [focusNodeId, depth])

  // Fullscreen Escape key
  useEffect(() => {
    if (!isFullscreen) return
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") setIsFullscreen(false)
    }
    window.addEventListener("keydown", handler)
    return () => window.removeEventListener("keydown", handler)
  }, [isFullscreen])

  const handleToggleType = useCallback((type: string) => {
    setEnabledTypes((prev) => {
      const next = new Set(prev)
      if (next.has(type)) next.delete(type)
      else next.add(type)
      return next
    })
  }, [])

  const handleNodeDoubleClick = useCallback((nodeId: string) => {
    setFocusNodeId(nodeId)
    setSelectedNodeId(null)
  }, [])

  // Navigate to Impact tab with a pre-filled node
  const handleViewImpact = useCallback(
    (nodeId: string) => {
      setImpactNodeId(nodeId)
      setTab("impact")
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    []
  )

  // ---------------------------------------------------------------------------
  // Graph content
  // ---------------------------------------------------------------------------

  const graphContent = graphError ? (
    <div className="flex h-full items-center justify-center text-destructive">
      {graphError}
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

  // ---------------------------------------------------------------------------
  // Fullscreen graph overlay (graph tab only)
  // ---------------------------------------------------------------------------

  if (isFullscreen && activeTab === "graph") {
    return (
      <div className="fixed inset-0 z-50 flex flex-col bg-background">
        <div className="flex items-center justify-between border-b border-border px-4 py-2">
          <div className="flex items-center gap-3">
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

        <div className="flex flex-1 overflow-hidden">
          <div className="relative flex-1">
            {graphContent}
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

  // ---------------------------------------------------------------------------
  // Main layout
  // ---------------------------------------------------------------------------

  return (
    <div className="space-y-3">
      {/* Tab bar */}
      <div className="flex items-center gap-1 border-b border-border pb-0">
        {TABS.map(({ key, label, icon: Icon }) => (
          <button
            key={key}
            onClick={() => setTab(key)}
            className={`inline-flex items-center gap-1.5 border-b-2 px-4 py-2 text-sm font-medium transition-colors ${
              activeTab === key
                ? "border-primary text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground"
            }`}
          >
            <Icon className="h-3.5 w-3.5" />
            {label}
          </button>
        ))}
      </div>

      {/* Tab panels */}
      {activeTab === "graph" && (
        <div className="space-y-3">
          {/* Controls bar */}
          <div className="flex items-center gap-3">
            <ViewToggle viewMode={viewMode} onChange={setViewMode} />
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
            <button
              onClick={() => setIsFullscreen(true)}
              className="rounded-md border border-border bg-card p-2 text-muted-foreground hover:bg-muted hover:text-foreground"
              title="Fullscreen"
            >
              <Maximize2 className="h-4 w-4" />
            </button>
          </div>

          <div className="flex gap-3" style={{ height: "calc(100vh - 320px)" }}>
            <div
              className={`relative overflow-hidden rounded-lg border border-border bg-card ${
                selectedNodeId ? "w-[70%]" : "w-full"
              } transition-all`}
            >
              {graphContent}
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

            {selectedNodeId && (
              <div className="flex w-[30%] min-w-[280px] flex-col gap-2">
                <ObjectDetailPanel
                  selectedNodeId={selectedNodeId}
                  onClose={() => setSelectedNodeId(null)}
                  onNavigate={handleNodeDoubleClick}
                />
                <button
                  onClick={() => handleViewImpact(selectedNodeId)}
                  className="rounded-md border border-border bg-card px-3 py-2 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  View impact analysis for this node
                </button>
              </div>
            )}
          </div>
        </div>
      )}

      {activeTab === "impact" && (
        <div style={{ height: "calc(100vh - 280px)" }} className="overflow-y-auto">
          <ImpactAnalysisPanel
            nodeId={impactNodeId}
            onNodeIdChange={setImpactNodeId}
          />
        </div>
      )}

      {activeTab === "rootcause" && (
        <div style={{ height: "calc(100vh - 280px)" }} className="overflow-y-auto">
          <RootCausePanel
            anomalyId={rootCauseAnomalyId}
            onAnomalyIdChange={setRootCauseAnomalyId}
          />
        </div>
      )}

      {activeTab === "cost" && (
        <div style={{ height: "calc(100vh - 280px)" }}>
          <CostAttributionPanel />
        </div>
      )}

      {activeTab === "baselines" && (
        <div style={{ height: "calc(100vh - 280px)" }}>
          <BaselinesTable />
        </div>
      )}
    </div>
  )
}

export default function IntelligencePage() {
  return (
    <Suspense>
      <IntelligencePageInner />
    </Suspense>
  )
}

// ---------------------------------------------------------------------------
// View Toggle (segmented control — graph sub-view only)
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
