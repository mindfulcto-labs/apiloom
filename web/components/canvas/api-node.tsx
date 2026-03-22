"use client"

import { memo } from "react"
import { Handle, Position } from "@xyflow/react"
import type { NodeProps, Node } from "@xyflow/react"
import { NODE_TYPE_CONFIG } from "./node-types"
import type { ApiNodeType } from "./node-types"
import { cn } from "@/lib/utils"

export type ApiNodeData = {
  label: string
  nodeType: ApiNodeType
  status: "healthy" | "degraded" | "down"
  config: Record<string, unknown>
}

type ApiNode = Node<ApiNodeData, "apiNode">

function ApiNodeComponent({ data, selected }: NodeProps<ApiNode>) {
  const config = NODE_TYPE_CONFIG[data.nodeType]
  if (!config) return null

  const Icon = config.icon

  const statusColor =
    data.status === "healthy"
      ? "bg-emerald-400"
      : data.status === "degraded"
        ? "bg-amber-400"
        : "bg-red-400"

  return (
    <div
      className={cn(
        "relative rounded-lg border-l-4 bg-card shadow-md transition-all",
        "min-w-[140px] max-w-[180px]",
        config.borderColor,
        selected && "ring-2 ring-primary shadow-lg",
      )}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!w-3 !h-3 !bg-slate-400 !border-2 !border-white dark:!border-slate-900"
      />

      <div className={cn("px-3 py-2.5", config.bgColor)}>
        <div className="flex items-center gap-2">
          <Icon className={cn("h-4 w-4 shrink-0", config.color)} />
          <span className="text-xs font-medium truncate">{data.label}</span>
        </div>
        <div className="flex items-center gap-1.5 mt-1.5">
          <div className={cn("h-1.5 w-1.5 rounded-full", statusColor)} />
          <span className="text-[10px] text-muted-foreground capitalize">
            {config.label}
          </span>
        </div>
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!w-3 !h-3 !bg-slate-400 !border-2 !border-white dark:!border-slate-900"
      />
    </div>
  )
}

export const ApiNode = memo(ApiNodeComponent)
