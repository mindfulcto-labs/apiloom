"use client"

import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Checkbox } from "@/components/ui/checkbox"

// ---------------------------------------------------------------------------
// Node type definitions with colors
// ---------------------------------------------------------------------------

export const NODE_TYPES = [
  { key: "Service", color: "#3b82f6", label: "Services" },
  { key: "Route", color: "#22c55e", label: "Routes" },
  { key: "Consumer", color: "#f97316", label: "Consumers" },
  { key: "Agent", color: "#a855f7", label: "Agents" },
  { key: "Backend", color: "#06b6d4", label: "Backends" },
  { key: "Plugin", color: "#ec4899", label: "Plugins" },
] as const

export type NodeTypeKey = (typeof NODE_TYPES)[number]["key"]

export function getNodeColor(type: string): string {
  const found = NODE_TYPES.find(
    (nt) => nt.key.toLowerCase() === type.toLowerCase()
  )
  return found?.color ?? "#6b7280"
}

// ---------------------------------------------------------------------------
// Graph Controls
// ---------------------------------------------------------------------------

interface GraphControlsProps {
  enabledTypes: Set<string>
  onToggleType: (type: string) => void
  depth: number
  onDepthChange: (depth: number) => void
  searchQuery: string
  onSearchChange: (query: string) => void
  hideDepth?: boolean
}

export function GraphControls({
  enabledTypes,
  onToggleType,
  depth,
  onDepthChange,
  searchQuery,
  onSearchChange,
  hideDepth = false,
}: GraphControlsProps) {
  return (
    <div className="flex flex-wrap items-center gap-4 rounded-lg border border-border bg-card p-3">
      {/* Search */}
      <div className="relative min-w-[180px] flex-1">
        <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          placeholder="Search nodes..."
          value={searchQuery}
          onChange={(e) => onSearchChange(e.target.value)}
          className="h-8 pl-8 text-sm"
        />
      </div>

      {/* Depth slider (hidden in live topology mode) */}
      {!hideDepth && (
        <div className="flex items-center gap-2">
          <Label htmlFor="depth-slider" className="text-xs text-muted-foreground whitespace-nowrap">
            Depth: {depth}
          </Label>
          <input
            id="depth-slider"
            type="range"
            min={1}
            max={5}
            value={depth}
            onChange={(e) => onDepthChange(Number(e.target.value))}
            className="h-1.5 w-20 cursor-pointer accent-primary"
          />
        </div>
      )}

      {/* Node type filters */}
      <div className="flex flex-wrap items-center gap-3">
        {NODE_TYPES.map((nt) => (
          <label
            key={nt.key}
            className="flex cursor-pointer items-center gap-1.5 text-xs"
          >
            <Checkbox
              checked={enabledTypes.has(nt.key)}
              onCheckedChange={() => onToggleType(nt.key)}
              className="h-3.5 w-3.5"
            />
            <span
              className="inline-block h-2.5 w-2.5 rounded-full"
              style={{ backgroundColor: nt.color }}
            />
            <span className="text-muted-foreground">{nt.label}</span>
          </label>
        ))}
      </div>
    </div>
  )
}
