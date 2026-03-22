"use client"

import * as React from "react"
import { Plus, Trash2, Upload, Search, X, ChevronDown, SlidersHorizontal } from "lucide-react"
import { toast } from "sonner"

import type { Route, CreateRouteRequest, UpdateRouteRequest } from "@/lib/api/types"
import { useRoutes, useCreateRoute, useUpdateRoute, useDeleteRoute } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import { DataTable } from "@/components/ui/data-table"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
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
import { createRouteColumns, extractEndpoint } from "./columns"
import { RouteForm } from "./route-form"
import { ImportWizard } from "./import-wizard"

// ---------------------------------------------------------------------------
// Filter constants
// ---------------------------------------------------------------------------

const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"] as const
type HttpMethod = (typeof HTTP_METHODS)[number]

type StatusFilter = "all" | "active" | "inactive"
type SortField = "name" | "created_at" | "updated_at" | "version"
type SortDir = "asc" | "desc"

const SORT_OPTIONS: { value: SortField; label: string }[] = [
  { value: "name", label: "Name" },
  { value: "created_at", label: "Created" },
  { value: "updated_at", label: "Updated" },
  { value: "version", label: "Version" },
]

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

  // Filter state
  const [searchQuery, setSearchQuery] = React.useState("")
  const [methodFilters, setMethodFilters] = React.useState<Set<HttpMethod>>(new Set())
  const [statusFilter, setStatusFilter] = React.useState<StatusFilter>("all")
  const [sortField, setSortField] = React.useState<SortField>("updated_at")
  const [sortDir, setSortDir] = React.useState<SortDir>("desc")
  const [filtersExpanded, setFiltersExpanded] = React.useState(false)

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

  // ---------- Filter helpers ----------

  function toggleMethod(method: HttpMethod) {
    setMethodFilters((prev) => {
      const next = new Set(prev)
      if (next.has(method)) {
        next.delete(method)
      } else {
        next.add(method)
      }
      return next
    })
  }

  const activeFilterCount =
    (searchQuery ? 1 : 0) +
    (methodFilters.size > 0 ? 1 : 0) +
    (statusFilter !== "all" ? 1 : 0)

  function clearFilters() {
    setSearchQuery("")
    setMethodFilters(new Set())
    setStatusFilter("all")
    setSortField("updated_at")
    setSortDir("desc")
  }

  // ---------- Filtered + sorted data ----------

  const allRoutes = data?.data ?? []

  const filteredRoutes = React.useMemo(() => {
    let result = allRoutes

    // Search by name or path
    if (searchQuery) {
      const q = searchQuery.toLowerCase()
      result = result.filter((r) => {
        const { path } = extractEndpoint(r.config)
        return (
          r.name.toLowerCase().includes(q) ||
          path.toLowerCase().includes(q)
        )
      })
    }

    // Method filter
    if (methodFilters.size > 0) {
      result = result.filter((r) => {
        const { method } = extractEndpoint(r.config)
        return methodFilters.has(method as HttpMethod)
      })
    }

    // Status filter
    if (statusFilter === "active") {
      result = result.filter((r) => r.is_active)
    } else if (statusFilter === "inactive") {
      result = result.filter((r) => !r.is_active)
    }

    // Sort
    result = [...result].sort((a, b) => {
      let cmp = 0
      switch (sortField) {
        case "name":
          cmp = a.name.localeCompare(b.name)
          break
        case "created_at":
          cmp = new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
          break
        case "updated_at":
          cmp = new Date(a.updated_at).getTime() - new Date(b.updated_at).getTime()
          break
        case "version":
          cmp = a.version - b.version
          break
      }
      return sortDir === "asc" ? cmp : -cmp
    })

    return result
  }, [allRoutes, searchQuery, methodFilters, statusFilter, sortField, sortDir])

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

      {/* Search + filter bar */}
      {!isLoading && allRoutes.length > 0 && (
        <div className="space-y-3">
          {/* Primary row: search + toggle + clear */}
          <div className="flex flex-wrap items-center gap-2">
            <div className="relative flex-1 min-w-[200px] max-w-sm">
              <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="Search by name or path..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-8 h-8"
              />
            </div>

            <Button
              variant={filtersExpanded ? "secondary" : "outline"}
              size="sm"
              onClick={() => setFiltersExpanded((v) => !v)}
            >
              <SlidersHorizontal className="mr-1.5 h-3.5 w-3.5" />
              Filters
              {activeFilterCount > 0 && (
                <Badge variant="default" className="ml-1.5 h-4 min-w-4 px-1 text-[10px]">
                  {activeFilterCount}
                </Badge>
              )}
              <ChevronDown
                className={`ml-1 h-3 w-3 transition-transform ${filtersExpanded ? "rotate-180" : ""}`}
              />
            </Button>

            {activeFilterCount > 0 && (
              <Button variant="ghost" size="sm" onClick={clearFilters}>
                <X className="mr-1 h-3 w-3" />
                Clear filters
              </Button>
            )}

            <span className="ml-auto text-xs text-muted-foreground">
              {filteredRoutes.length} of {allRoutes.length} route{allRoutes.length !== 1 ? "s" : ""}
            </span>
          </div>

          {/* Expandable advanced filters */}
          {filtersExpanded && (
            <div className="flex flex-wrap items-center gap-3 rounded-lg border border-border bg-muted/30 p-3">
              {/* Method pills */}
              <div className="flex items-center gap-1.5">
                <span className="text-xs font-medium text-muted-foreground mr-1">Method</span>
                {HTTP_METHODS.map((m) => (
                  <Button
                    key={m}
                    variant={methodFilters.has(m) ? "default" : "outline"}
                    size="sm"
                    className="h-6 px-2 text-xs"
                    onClick={() => toggleMethod(m)}
                  >
                    {m}
                  </Button>
                ))}
              </div>

              {/* Divider */}
              <div className="h-6 w-px bg-border" />

              {/* Status filter */}
              <div className="flex items-center gap-1.5">
                <span className="text-xs font-medium text-muted-foreground mr-1">Status</span>
                <Select value={statusFilter} onValueChange={(v) => setStatusFilter((v ?? "all") as StatusFilter)}>
                  <SelectTrigger size="sm" className="w-[110px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">All</SelectItem>
                    <SelectItem value="active">Active</SelectItem>
                    <SelectItem value="inactive">Inactive</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              {/* Divider */}
              <div className="h-6 w-px bg-border" />

              {/* Sort */}
              <div className="flex items-center gap-1.5">
                <span className="text-xs font-medium text-muted-foreground mr-1">Sort by</span>
                <Select value={sortField} onValueChange={(v) => { if (v) setSortField(v as SortField) }}>
                  <SelectTrigger size="sm" className="w-[120px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {SORT_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  size="sm"
                  className="h-7 px-2 text-xs"
                  onClick={() => setSortDir((d) => (d === "asc" ? "desc" : "asc"))}
                >
                  {sortDir === "asc" ? "\u2191 Asc" : "\u2193 Desc"}
                </Button>
              </div>
            </div>
          )}
        </div>
      )}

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
      ) : allRoutes.length === 0 ? (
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
      ) : filteredRoutes.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12">
            <p className="text-lg font-medium text-muted-foreground">
              No routes match your filters
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              Try adjusting your search or filter criteria.
            </p>
            <Button variant="outline" className="mt-4" onClick={clearFilters}>
              Clear filters
            </Button>
          </CardContent>
        </Card>
      ) : (
        <DataTable
          columns={columns}
          data={filteredRoutes}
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
