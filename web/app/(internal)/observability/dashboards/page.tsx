"use client"

import { useState } from "react"
import Link from "next/link"
import { LayoutDashboard, Plus, Star, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { useDashboards, useSaveDashboard, useDeleteDashboard } from "@/lib/api/obs-hooks"
import type { Dashboard } from "@/lib/api/obs-types"

// ---------------------------------------------------------------------------
// Delete confirmation dialog (Base UI dialog pattern)
// ---------------------------------------------------------------------------

interface DeleteDialogProps {
  name: string
  onConfirm: () => void
  onCancel: () => void
}

function DeleteDialog({ name, onConfirm, onCancel }: DeleteDialogProps) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40">
      <div className="bg-card border rounded-lg shadow-lg w-full max-w-sm p-6">
        <h2 className="text-base font-semibold mb-2">Delete Dashboard</h2>
        <p className="text-sm text-muted-foreground mb-4">
          Delete <span className="font-medium text-foreground">{name}</span>? This cannot be undone.
        </p>
        <div className="flex justify-end gap-2">
          <Button size="sm" variant="outline" onClick={onCancel}>Cancel</Button>
          <Button size="sm" variant="destructive" onClick={onConfirm}>Delete</Button>
        </div>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Dashboard card
// ---------------------------------------------------------------------------

interface DashboardCardProps {
  dashboard: Dashboard
  onSetDefault: (id: string) => void
  onDelete: (dashboard: Dashboard) => void
}

function DashboardCard({ dashboard, onSetDefault, onDelete }: DashboardCardProps) {
  return (
    <div className="flex flex-col gap-3 rounded-lg border bg-card p-4 hover:shadow-sm transition-shadow">
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <LayoutDashboard className="h-4 w-4 text-muted-foreground shrink-0" />
          <span className="font-medium text-sm truncate">{dashboard.name}</span>
          {dashboard.is_default && (
            <Badge variant="secondary" className="text-[10px] shrink-0">Default</Badge>
          )}
        </div>
      </div>

      <p className="text-xs text-muted-foreground">
        {dashboard.widgets?.length ?? 0} widget{(dashboard.widgets?.length ?? 0) !== 1 ? "s" : ""}
      </p>

      <div className="flex items-center gap-2 mt-auto pt-1 border-t">
        <Link
          href={`/observability/dashboards/${dashboard.id}`}
          className="inline-flex items-center justify-center rounded-md text-sm font-medium h-7 px-3 border border-input bg-background hover:bg-accent hover:text-accent-foreground transition-colors"
        >
          Open
        </Link>
        {!dashboard.is_default && (
          <Button
            size="sm"
            variant="ghost"
            className="h-7 px-2 text-xs"
            onClick={() => onSetDefault(dashboard.id)}
            title="Set as default"
          >
            <Star className="h-3.5 w-3.5 mr-1" />
            Set Default
          </Button>
        )}
        <Button
          size="sm"
          variant="ghost"
          className="h-7 px-2 text-xs ml-auto text-muted-foreground hover:text-destructive"
          onClick={() => onDelete(dashboard)}
        >
          <Trash2 className="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function DashboardsPage() {
  const { data, isLoading } = useDashboards()
  const saveDashboard = useSaveDashboard()
  const deleteDashboard = useDeleteDashboard()
  const [deleteTarget, setDeleteTarget] = useState<Dashboard | null>(null)

  const dashboards = data?.data ?? []

  const handleCreate = async () => {
    await saveDashboard.mutateAsync({
      name: "New Dashboard",
      widgets: [],
    } as Parameters<typeof saveDashboard.mutateAsync>[0])
  }

  const handleSetDefault = async (id: string) => {
    await saveDashboard.mutateAsync({ id, is_default: true })
  }

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return
    await deleteDashboard.mutateAsync(deleteTarget.id)
    setDeleteTarget(null)
  }

  return (
    <div className="flex flex-col gap-6 p-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold">Dashboards</h1>
          <p className="text-sm text-muted-foreground mt-0.5">
            Build custom observability views from widgets
          </p>
        </div>
        <Button size="sm" onClick={handleCreate} disabled={saveDashboard.isPending}>
          <Plus className="h-3.5 w-3.5 mr-1" />
          New Dashboard
        </Button>
      </div>

      {/* Grid */}
      {isLoading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {[1, 2, 3].map((i) => (
            <div key={i} className="h-36 animate-pulse rounded-lg bg-muted" />
          ))}
        </div>
      ) : dashboards.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-20 text-center gap-3">
          <LayoutDashboard className="h-10 w-10 text-muted-foreground/40" />
          <p className="text-sm text-muted-foreground">No dashboards yet</p>
          <Button size="sm" variant="outline" onClick={handleCreate}>
            <Plus className="h-3.5 w-3.5 mr-1" />
            Create your first dashboard
          </Button>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {dashboards.map((d) => (
            <DashboardCard
              key={d.id}
              dashboard={d}
              onSetDefault={handleSetDefault}
              onDelete={setDeleteTarget}
            />
          ))}
        </div>
      )}

      {/* Delete confirmation */}
      {deleteTarget && (
        <DeleteDialog
          name={deleteTarget.name}
          onConfirm={handleConfirmDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  )
}
