"use client"

import * as React from "react"
import { Plus, Trash2, Upload } from "lucide-react"
import { toast } from "sonner"

import type { Route, CreateRouteRequest, UpdateRouteRequest } from "@/lib/api/types"
import { useRoutes, useCreateRoute, useUpdateRoute, useDeleteRoute } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import { DataTable } from "@/components/ui/data-table"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { createRouteColumns } from "./columns"
import { RouteForm } from "./route-form"
import { ImportWizard } from "./import-wizard"

// ---------------------------------------------------------------------------
// Skeleton rows for loading state
// ---------------------------------------------------------------------------

function TableSkeleton() {
  return (
    <div className="space-y-3">
      {Array.from({ length: 5 }).map((_, i) => (
        <div
          key={i}
          className="flex items-center gap-4 rounded-lg border border-border p-4"
        >
          <div className="h-4 w-4 animate-pulse rounded bg-muted" />
          <div className="h-4 w-32 animate-pulse rounded bg-muted" />
          <div className="h-4 w-24 animate-pulse rounded bg-muted" />
          <div className="h-4 w-12 animate-pulse rounded bg-muted" />
          <div className="ml-auto h-4 w-16 animate-pulse rounded bg-muted" />
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Routes Page
// ---------------------------------------------------------------------------

export default function RoutesPage() {
  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "routes:write") : false

  // Data
  const { data, isLoading, error, refetch } = useRoutes()
  const createMutation = useCreateRoute()
  const updateMutation = useUpdateRoute()
  const deleteMutation = useDeleteRoute()

  // Dialog state
  const [createOpen, setCreateOpen] = React.useState(false)
  const [editRoute, setEditRoute] = React.useState<Route | null>(null)
  const [deleteRoute, setDeleteRoute] = React.useState<Route | null>(null)
  const [bulkDeleteOpen, setBulkDeleteOpen] = React.useState(false)
  const [importOpen, setImportOpen] = React.useState(false)
  const [selectedRows, setSelectedRows] = React.useState<Route[]>([])

  // Column definitions (memoized with callbacks)
  const columns = React.useMemo(
    () =>
      createRouteColumns({
        canWrite,
        onEdit: (route) => setEditRoute(route),
        onDelete: (route) => setDeleteRoute(route),
      }),
    [canWrite]
  )

  // Handlers
  function handleCreate(payload: CreateRouteRequest | UpdateRouteRequest) {
    createMutation.mutate(payload as CreateRouteRequest, {
      onSuccess: () => {
        toast.success("Route created")
        setCreateOpen(false)
      },
      onError: (err) => {
        toast.error(err.detail || "Failed to create route")
      },
    })
  }

  function handleEdit(payload: CreateRouteRequest | UpdateRouteRequest) {
    if (!editRoute) return
    updateMutation.mutate(
      { id: editRoute.id, data: payload as UpdateRouteRequest },
      {
        onSuccess: () => {
          toast.success("Route updated")
          setEditRoute(null)
        },
        onError: (err) => {
          toast.error(err.detail || "Failed to update route")
        },
      }
    )
  }

  function handleDelete() {
    if (!deleteRoute) return
    deleteMutation.mutate(deleteRoute.id, {
      onSuccess: () => {
        toast.success(`Route "${deleteRoute.name}" deleted`)
        setDeleteRoute(null)
      },
      onError: (err) => {
        toast.error(err.detail || "Failed to delete route")
      },
    })
  }

  async function handleBulkDelete() {
    let successCount = 0
    let errorCount = 0

    for (const route of selectedRows) {
      try {
        await deleteMutation.mutateAsync(route.id)
        successCount++
      } catch {
        errorCount++
      }
    }

    if (successCount > 0) {
      toast.success(`Deleted ${successCount} route(s)`)
    }
    if (errorCount > 0) {
      toast.error(`Failed to delete ${errorCount} route(s)`)
    }

    setBulkDeleteOpen(false)
    setSelectedRows([])
  }

  // Error state
  if (error && !isLoading) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Routes</h1>
          <p className="text-muted-foreground">
            Manage your API gateway routes
          </p>
        </div>
        <Card>
          <CardHeader>
            <CardTitle className="text-destructive">
              Failed to load routes
            </CardTitle>
            <CardDescription>{error.detail || error.message}</CardDescription>
          </CardHeader>
          <CardContent>
            <Button variant="outline" onClick={() => refetch()}>
              Retry
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  const routes = data?.data ?? []

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Routes</h1>
          <p className="text-muted-foreground">
            Manage your API gateway routes
          </p>
        </div>
        {canWrite && (
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => setImportOpen(true)}>
              <Upload className="mr-2 h-4 w-4" />
              Import OpenAPI
            </Button>
            <Button onClick={() => setCreateOpen(true)}>
              <Plus className="mr-2 h-4 w-4" />
              Create Route
            </Button>
          </div>
        )}
      </div>

      {/* Bulk action toolbar */}
      {selectedRows.length > 0 && canWrite && (
        <div className="flex items-center gap-3 rounded-lg border border-border bg-muted/50 p-3">
          <Badge variant="secondary">{selectedRows.length} selected</Badge>
          <Button
            variant="destructive"
            size="sm"
            onClick={() => setBulkDeleteOpen(true)}
          >
            <Trash2 className="mr-2 h-3.5 w-3.5" />
            Delete Selected
          </Button>
        </div>
      )}

      {/* Table */}
      {isLoading ? (
        <TableSkeleton />
      ) : routes.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12">
            <p className="text-lg font-medium text-muted-foreground">
              No routes yet
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              Create your first route to start managing API traffic.
            </p>
            {canWrite && (
              <Button className="mt-4" onClick={() => setCreateOpen(true)}>
                <Plus className="mr-2 h-4 w-4" />
                Create Route
              </Button>
            )}
          </CardContent>
        </Card>
      ) : (
        <DataTable
          columns={columns}
          data={routes}
          searchKey="name"
          searchPlaceholder="Search routes..."
          onRowSelectionChange={canWrite ? setSelectedRows : undefined}
        />
      )}

      {/* Create Dialog */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Create Route</DialogTitle>
            <DialogDescription>
              Add a new API gateway route configuration.
            </DialogDescription>
          </DialogHeader>
          <RouteForm
            mode="create"
            onSubmit={handleCreate}
            isLoading={createMutation.isPending}
          />
        </DialogContent>
      </Dialog>

      {/* Edit Dialog */}
      <Dialog
        open={editRoute !== null}
        onOpenChange={(open) => {
          if (!open) setEditRoute(null)
        }}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Edit Route</DialogTitle>
            <DialogDescription>
              Update the route configuration.
            </DialogDescription>
          </DialogHeader>
          {editRoute && (
            <RouteForm
              mode="edit"
              defaultValues={editRoute}
              onSubmit={handleEdit}
              isLoading={updateMutation.isPending}
            />
          )}
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={deleteRoute !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteRoute(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Route</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete &ldquo;{deleteRoute?.name}&rdquo;?
              This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDeleteRoute(null)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleDelete}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending ? "Deleting..." : "Delete"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Bulk Delete Confirmation Dialog */}
      <Dialog open={bulkDeleteOpen} onOpenChange={setBulkDeleteOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Selected Routes</DialogTitle>
            <DialogDescription>
              Are you sure? This will delete {selectedRows.length} route(s).
              This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button
              variant="outline"
              onClick={() => setBulkDeleteOpen(false)}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleBulkDelete}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending ? "Deleting..." : "Delete All"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Import Wizard Dialog */}
      <ImportWizard open={importOpen} onOpenChange={setImportOpen} />
    </div>
  )
}
