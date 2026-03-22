"use client"

import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Checkbox } from "@/components/ui/checkbox"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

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
  { key: "ShadowAPI", color: "#f59e0b", label: "Shadow APIs" },
] as const

export type NodeTypeKey = (typeof NODE_TYPES)[number]["key"]

export type TimeRange = "all" | "24h" | "7d" | "30d"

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
  // New filtering props — all optional with defaults to avoid breaking existing usages
  confidenceMin?: number
  onConfidenceChange?: (v: number) => void
  timeRange?: TimeRange
  onTimeRangeChange?: (v: TimeRange) => void
}

export function GraphControls({
  enabledTypes,
  onToggleType,
  depth,
  onDepthChange,
  searchQuery,
  onSearchChange,
  hideDepth = false,
  confidenceMin = 0,
  onConfidenceChange = () => {},
  timeRange = "all",
  onTimeRangeChange = () => {},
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

      {/* Confidence filter */}
      <div className="flex items-center gap-2">
        <Label className="text-xs text-muted-foreground whitespace-nowrap">
          Confidence: {Math.round(confidenceMin * 100)}%
        </Label>
        <input
          type="range"
          min={0}
          max={100}
          value={Math.round(confidenceMin * 100)}
          onChange={(e) => onConfidenceChange(Number(e.target.value) / 100)}
          className="h-1.5 w-24 cursor-pointer accent-primary"
        />
      </div>

      {/* Time range filter */}
      <Select
        value={timeRange}
        onValueChange={(v) => {
          if (v === "all" || v === "24h" || v === "7d" || v === "30d") {
            onTimeRangeChange(v)
          }
        }}
      >
        <SelectTrigger className="h-8 w-[90px] text-xs">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All time</SelectItem>
          <SelectItem value="24h">24 hours</SelectItem>
          <SelectItem value="7d">7 days</SelectItem>
          <SelectItem value="30d">30 days</SelectItem>
        </SelectContent>
      </Select>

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
