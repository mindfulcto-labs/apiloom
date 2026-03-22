"use client"

import { useState } from "react"
import { Workflow, X } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { FlowCanvas } from "@/components/canvas/flow-canvas"
import { NODE_TYPE_CONFIG } from "@/components/canvas/node-types"
import type { ApiNodeData } from "@/components/canvas/api-node"
import { cn } from "@/lib/utils"

export default function CanvasPage() {
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null)
  const [selectedNodeData, setSelectedNodeData] =
    useState<ApiNodeData | null>(null)

  function handleNodeSelect(nodeId: string | null, data: ApiNodeData | null) {
    setSelectedNodeId(nodeId)
    setSelectedNodeData(data)
  }

  const nodeConfig = selectedNodeData
    ? NODE_TYPE_CONFIG[selectedNodeData.nodeType]
    : null

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between border-b px-6 py-4">
        <div className="flex items-center gap-3">
          <Workflow className="h-5 w-5 text-muted-foreground" />
          <h1 className="text-lg font-semibold">API Canvas</h1>
          <Badge variant="secondary" className="text-[10px]">
            Beta
          </Badge>
        </div>
      </div>

      {/* Canvas + Detail Panel */}
      <div className="flex flex-1 overflow-hidden" style={{ height: "calc(100vh - 180px)" }}>
        {/* Canvas */}
        <div className="flex-1 min-w-0">
          <FlowCanvas onNodeSelect={handleNodeSelect} />
        </div>

        {/* Detail Panel */}
        <div
          className={cn(
            "border-l bg-card transition-all duration-200 overflow-hidden",
            selectedNodeId ? "w-[300px]" : "w-0",
          )}
        >
          {selectedNodeData && nodeConfig && (
            <div className="w-[300px] h-full flex flex-col">
              <div className="flex items-center justify-between border-b px-4 py-3">
                <div className="flex items-center gap-2">
                  <nodeConfig.icon
                    className={cn("h-4 w-4", nodeConfig.color)}
                  />
                  <span className="text-sm font-medium">Node Details</span>
                </div>
                <button
                  onClick={() => handleNodeSelect(null, null)}
                  className="text-muted-foreground hover:text-foreground"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>

              <div className="flex-1 overflow-y-auto p-4 space-y-4">
                {/* Name */}
                <div>
                  <label className="text-xs font-medium text-muted-foreground">
                    Name
                  </label>
                  <p className="text-sm mt-0.5">{selectedNodeData.label}</p>
                </div>

                {/* Type */}
                <div>
                  <label className="text-xs font-medium text-muted-foreground">
                    Type
                  </label>
                  <p className="text-sm mt-0.5 capitalize">
                    {nodeConfig.label}
                  </p>
                </div>

                {/* Status */}
                <div>
                  <label className="text-xs font-medium text-muted-foreground">
                    Status
                  </label>
                  <div className="flex items-center gap-1.5 mt-0.5">
                    <div
                      className={cn(
                        "h-2 w-2 rounded-full",
                        selectedNodeData.status === "healthy"
                          ? "bg-emerald-400"
                          : selectedNodeData.status === "degraded"
                            ? "bg-amber-400"
                            : "bg-red-400",
                      )}
                    />
                    <span className="text-sm capitalize">
                      {selectedNodeData.status}
                    </span>
                  </div>
                </div>

                {/* Node ID */}
                <div>
                  <label className="text-xs font-medium text-muted-foreground">
                    Node ID
                  </label>
                  <p className="text-xs font-mono mt-0.5 text-muted-foreground">
                    {selectedNodeId}
                  </p>
                </div>

                {/* Config */}
                <div>
                  <label className="text-xs font-medium text-muted-foreground">
                    Configuration
                  </label>
                  <pre className="mt-1 rounded-md bg-muted p-3 text-xs font-mono overflow-x-auto">
                    {JSON.stringify(selectedNodeData.config, null, 2)}
                  </pre>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
