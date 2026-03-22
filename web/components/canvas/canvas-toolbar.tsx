"use client"

import { ALL_NODE_TYPES, NODE_TYPE_CONFIG } from "./node-types"
import type { ApiNodeType } from "./node-types"
import { cn } from "@/lib/utils"

type CanvasToolbarProps = {
  onFitView: () => void
  onZoomIn: () => void
  onZoomOut: () => void
}

export function CanvasToolbar({
  onFitView,
  onZoomIn,
  onZoomOut,
}: CanvasToolbarProps) {
  function onDragStart(
    event: React.DragEvent<HTMLDivElement>,
    nodeType: ApiNodeType,
  ) {
    event.dataTransfer.setData("application/reactflow", nodeType)
    event.dataTransfer.effectAllowed = "move"
  }

  return (
    <div className="flex items-center justify-between border-b bg-muted/30 px-4 py-2">
      <div className="flex items-center gap-2">
        <span className="text-xs font-medium text-muted-foreground mr-1">
          Drag to add:
        </span>
        {ALL_NODE_TYPES.map((type) => {
          const config = NODE_TYPE_CONFIG[type]
          const Icon = config.icon
          return (
            <div
              key={type}
              draggable
              onDragStart={(e) => onDragStart(e, type)}
              className={cn(
                "flex items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs font-medium",
                "cursor-grab active:cursor-grabbing",
                "hover:shadow-sm transition-shadow",
                "bg-card",
              )}
            >
              <Icon className={cn("h-3.5 w-3.5", config.color)} />
              {config.label}
            </div>
          )
        })}
      </div>

      <div className="flex items-center gap-1">
        <button
          onClick={onZoomIn}
          className="rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-muted transition-colors"
          title="Zoom in"
        >
          +
        </button>
        <button
          onClick={onZoomOut}
          className="rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-muted transition-colors"
          title="Zoom out"
        >
          -
        </button>
        <button
          onClick={onFitView}
          className="rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-muted transition-colors"
          title="Fit view"
        >
          Fit
        </button>
      </div>
    </div>
  )
}
