"use client"

import { use } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import { ChevronLeft, AlertCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useDashboards, useSaveDashboard } from "@/lib/api/obs-hooks"
import type { Dashboard } from "@/lib/api/obs-types"
import DashboardBuilder from "../dashboard-builder"

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

interface Props {
  params: Promise<{ id: string }>
}

export default function DashboardDetailPage({ params }: Props) {
  const { id } = use(params)
  const router = useRouter()
  const { data, isLoading } = useDashboards()
  const saveDashboard = useSaveDashboard()

  const dashboard: Dashboard | undefined = data?.data.find((d) => d.id === id)

  const handleSave = async (updated: Partial<Dashboard> & { id: string }) => {
    await saveDashboard.mutateAsync(updated)
  }

  if (isLoading) {
    return (
      <div className="flex flex-col gap-4 p-6">
        <div className="h-8 w-48 animate-pulse rounded bg-muted" />
        <div className="grid grid-cols-12 gap-3 auto-rows-[120px]">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="col-span-6 row-span-2 animate-pulse rounded-lg bg-muted" />
          ))}
        </div>
      </div>
    )
  }

  if (!dashboard) {
    return (
      <div className="flex flex-col items-center justify-center py-20 gap-4">
        <AlertCircle className="h-10 w-10 text-muted-foreground/40" />
        <p className="text-sm text-muted-foreground">Dashboard not found</p>
        <Link
          href="/observability/dashboards"
          className="text-xs text-primary hover:underline"
        >
          Back to dashboards
        </Link>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4 p-6 h-full">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="sm"
          className="h-7 px-2"
          onClick={() => router.back()}
        >
          <ChevronLeft className="h-3.5 w-3.5 mr-1" />
          Dashboards
        </Button>
      </div>

      {/* Builder */}
      <div className="flex-1 min-h-0">
        <DashboardBuilder
          dashboard={dashboard}
          onSave={handleSave}
          isSaving={saveDashboard.isPending}
        />
      </div>
    </div>
  )
}
