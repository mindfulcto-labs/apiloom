"use client"

import * as React from "react"
import { RefreshCw } from "lucide-react"

import { Button } from "@/components/ui/button"
import { ReadinessGauge } from "@/components/compliance/readiness-gauge"
import {
  ControlCard,
  type ControlData,
} from "@/components/compliance/control-card"

// ---------------------------------------------------------------------------
// Types matching the compliance API response
// ---------------------------------------------------------------------------

interface ComplianceStatusResponse {
  readiness_score: number
  controls: ControlData[]
  evaluated_at: string
}

// ---------------------------------------------------------------------------
// Category grouping
// ---------------------------------------------------------------------------

const CATEGORY_ORDER = ["CC6", "CC7", "CC8", "GDPR"]

const CATEGORY_TITLES: Record<string, string> = {
  CC6: "CC6: Logical Access",
  CC7: "CC7: System Operations",
  CC8: "CC8: Change Management",
  GDPR: "GDPR Compliance",
}

function groupByCategory(
  controls: ControlData[]
): Map<string, ControlData[]> {
  const groups = new Map<string, ControlData[]>()
  for (const c of controls) {
    const existing = groups.get(c.category) ?? []
    existing.push(c)
    groups.set(c.category, existing)
  }
  return groups
}

// ---------------------------------------------------------------------------
// Skeleton
// ---------------------------------------------------------------------------

function ComplianceSkeleton() {
  return (
    <div className="space-y-8">
      {/* Gauge skeleton */}
      <div className="flex justify-center">
        <div className="h-[220px] w-[180px] animate-pulse rounded-lg bg-muted" />
      </div>
      {/* Cards skeleton */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <div
            key={i}
            className="h-32 animate-pulse rounded-lg border bg-muted"
          />
        ))}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function CompliancePage() {
  const [data, setData] = React.useState<ComplianceStatusResponse | null>(null)
  const [isLoading, setIsLoading] = React.useState(true)
  const [isEvaluating, setIsEvaluating] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  const fetchStatus = React.useCallback(async () => {
    try {
      const res = await fetch("/api/proxy/compliance/status")
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const json: ComplianceStatusResponse = await res.json()
      setData(json)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch compliance status")
    } finally {
      setIsLoading(false)
    }
  }, [])

  React.useEffect(() => {
    fetchStatus()
  }, [fetchStatus])

  const handleReEvaluate = async () => {
    setIsEvaluating(true)
    try {
      const res = await fetch("/api/v1/compliance/evaluate", {
        method: "POST",
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const json: ComplianceStatusResponse = await res.json()
      setData(json)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to re-evaluate")
    } finally {
      setIsEvaluating(false)
    }
  }

  if (isLoading) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Compliance</h1>
          <p className="text-muted-foreground">
            SOC 2 and GDPR readiness overview
          </p>
        </div>
        <ComplianceSkeleton />
      </div>
    )
  }

  if (error && !data) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Compliance</h1>
          <p className="text-muted-foreground">
            SOC 2 and GDPR readiness overview
          </p>
        </div>
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <p className="text-lg font-medium text-muted-foreground">
            Failed to load compliance data
          </p>
          <p className="mt-1 text-sm text-muted-foreground">{error}</p>
          <Button
            variant="outline"
            size="sm"
            className="mt-4"
            onClick={() => {
              setIsLoading(true)
              fetchStatus()
            }}
          >
            Retry
          </Button>
        </div>
      </div>
    )
  }

  const grouped = data ? groupByCategory(data.controls) : new Map()

  return (
    <div className="space-y-8">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Compliance</h1>
          <p className="text-muted-foreground">
            SOC 2 and GDPR readiness overview
          </p>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={handleReEvaluate}
          disabled={isEvaluating}
        >
          <RefreshCw
            className={`mr-2 h-4 w-4 ${isEvaluating ? "animate-spin" : ""}`}
          />
          Re-evaluate
        </Button>
      </div>

      {/* Readiness gauge */}
      {data && (
        <div className="flex flex-col items-center gap-2">
          <ReadinessGauge score={data.readiness_score} />
          <p className="text-xs text-muted-foreground">
            Last evaluated:{" "}
            {new Date(data.evaluated_at).toLocaleString("en-US", {
              dateStyle: "medium",
              timeStyle: "short",
            })}
          </p>
        </div>
      )}

      {/* Controls grouped by category */}
      {CATEGORY_ORDER.map((cat) => {
        const controls = grouped.get(cat)
        if (!controls || controls.length === 0) return null
        return (
          <div key={cat}>
            <h2 className="mb-3 text-lg font-semibold">
              {CATEGORY_TITLES[cat] ?? cat}
            </h2>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {controls.map((control: ControlData) => (
                <ControlCard key={control.id} control={control} />
              ))}
            </div>
          </div>
        )
      })}

      {/* Summary stats */}
      {data && (
        <div className="flex items-center justify-center gap-8 rounded-lg border p-4 text-sm text-muted-foreground">
          <span>
            <span className="font-medium text-emerald-500">
              {data.controls.filter((c) => c.status === "pass").length}
            </span>{" "}
            passing
          </span>
          <span>
            <span className="font-medium text-amber-500">
              {data.controls.filter((c) => c.status === "partial").length}
            </span>{" "}
            partial
          </span>
          <span>
            <span className="font-medium text-red-500">
              {data.controls.filter((c) => c.status === "fail").length}
            </span>{" "}
            failing
          </span>
          <span>
            {data.controls.length} total controls
          </span>
        </div>
      )}
    </div>
  )
}
