"use client"

import * as React from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { AgentBehaviorProfile } from "@/lib/types/governance"

interface BehaviorChartProps {
  profile: AgentBehaviorProfile
}

function formatRelative(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime()
  const min = Math.floor(diff / 60_000)
  if (min < 2) return "just now"
  if (min < 60) return `${min} min ago`
  return `${Math.floor(min / 60)}h ago`
}

export function BehaviorChart({ profile }: BehaviorChartProps) {
  const maxCount = Math.max(...profile.top_tools.map((t) => t.call_count), 1)

  return (
    <div className="space-y-4">
      <p className="text-xs text-muted-foreground">
        Profile as of {formatRelative(profile.computed_at)}
      </p>

      {/* Horizontal bar chart of top tools */}
      <div className="space-y-2">
        <p className="text-sm font-medium">Top Tools</p>
        {profile.top_tools.length === 0 ? (
          <p className="text-xs text-muted-foreground">No tool calls recorded</p>
        ) : (
          profile.top_tools.map((tool) => (
            <div key={tool.tool_name} className="space-y-1">
              <div className="flex justify-between text-xs">
                <span className="font-mono">{tool.tool_name}</span>
                <span className="text-muted-foreground">{tool.call_count} calls</span>
              </div>
              <div className="h-2 rounded-full bg-muted overflow-hidden">
                <div
                  className="h-full rounded-full bg-primary"
                  style={{ width: `${(tool.call_count / maxCount) * 100}%` }}
                />
              </div>
            </div>
          ))
        )}
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-2 gap-3">
        <Card className="p-3">
          <p className="text-xs text-muted-foreground">Call Frequency</p>
          <p className="text-lg font-semibold">
            {profile.call_frequency_per_hour.toFixed(1)}/hr
          </p>
        </Card>
        <Card className="p-3">
          <p className="text-xs text-muted-foreground">Avg Cost/call</p>
          <p className="text-lg font-semibold">
            ${profile.avg_cost_usd.toFixed(4)}
          </p>
        </Card>
        <Card className="p-3">
          <p className="text-xs text-muted-foreground">Error Rate</p>
          <p className="text-lg font-semibold">
            {(profile.error_rate * 100).toFixed(1)}%
          </p>
        </Card>
        <Card className="p-3">
          <p className="text-xs text-muted-foreground">Avg Call Depth</p>
          <p className="text-lg font-semibold">
            {profile.avg_call_depth.toFixed(1)}
          </p>
        </Card>
      </div>
    </div>
  )
}
