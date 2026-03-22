"use client"

import { Lightbulb } from "lucide-react"
import { useInsights, useDismissInsight } from "@/lib/api/hooks"
import { InsightCard } from "@/components/insights/insight-card"
import type { Insight as InsightCardType } from "@/components/insights/insight-card"

export default function InsightsPage() {
  const { data: insightsData, isLoading } = useInsights({ limit: 50 })
  const dismissInsight = useDismissInsight()

  const insights: InsightCardType[] = (insightsData ?? []).map((i) => ({
    id: i.id,
    org_id: i.org_id,
    type: i.type,
    severity: i.severity,
    title: i.title,
    description: i.description,
    recommendation: i.recommendation,
    action_url: i.action_url ?? "",
    node_id: i.node_id ?? "",
    node_type: i.node_type ?? "",
    created_at: i.created_at,
  }))

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Insights</h1>
        <p className="text-muted-foreground">
          Proactive recommendations to improve your API platform
        </p>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="h-24 animate-pulse rounded-xl bg-muted" />
          ))}
        </div>
      ) : insights.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-16 text-center">
          <Lightbulb className="mb-3 h-10 w-10 text-muted-foreground/50" />
          <h3 className="text-lg font-medium">All clear</h3>
          <p className="mt-1 text-sm text-muted-foreground">
            No active insights detected. Your platform is running smoothly.
          </p>
        </div>
      ) : (
        <div className="space-y-3">
          {insights.map((insight) => (
            <InsightCard
              key={insight.id}
              insight={insight}
              onDismiss={(id) => dismissInsight.mutate(id)}
            />
          ))}
        </div>
      )}
    </div>
  )
}
