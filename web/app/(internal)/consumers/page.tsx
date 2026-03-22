"use client"

import * as React from "react"
import { Plus, Users } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { DataTable } from "@/components/ui/data-table"
import {
  useConsumers,
  useCreateConsumer,
  useUpdateConsumer,
  useDeleteConsumer,
} from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import type { Consumer, CreateConsumerRequest } from "@/lib/api/types"

import { getConsumerColumns } from "./columns"
import { ConsumerForm } from "./consumer-form"

// ---------------------------------------------------------------------------
// Consumers List Page
// ---------------------------------------------------------------------------

export default function ConsumersPage() {
  const { data, isLoading, error } = useConsumers()
  const createConsumer = useCreateConsumer()
  const updateConsumer = useUpdateConsumer()
  const deleteConsumer = useDeleteConsumer()

  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "consumers:write") : false

  const [createOpen, setCreateOpen] = React.useState(false)
  const [editTarget, setEditTarget] = React.useState<Consumer | null>(null)
  const [deleteTarget, setDeleteTarget] = React.useState<Consumer | null>(null)

  const columns = React.useMemo(
    () =>
      getConsumerColumns({
        canWrite,
        onEdit: (c) => setEditTarget(c),
        onDelete: (c) => setDeleteTarget(c),
      }),
    [canWrite]
  )

  // ---- Handlers ----

  function handleCreate(formData: CreateConsumerRequest) {
    createConsumer.mutate(formData, {
      onSuccess: () => {
        toast.success("Consumer created")
        setCreateOpen(false)
      },
      onError: (err) => toast.error(err.detail || "Failed to create consumer"),
    })
  }

  function handleEdit(formData: CreateConsumerRequest) {
    if (!editTarget) return
    updateConsumer.mutate(
      { id: editTarget.id, data: formData },
      {
        onSuccess: () => {
          toast.success("Consumer updated")
          setEditTarget(null)
        },
        onError: (err) =>
          toast.error(err.detail || "Failed to update consumer"),
      }
    )
  }

  function handleDelete() {
    if (!deleteTarget) return
    deleteConsumer.mutate(deleteTarget.id, {
      onSuccess: () => {
        toast.success("Consumer deleted")
        setDeleteTarget(null)
      },
      onError: (err) => toast.error(err.detail || "Failed to delete consumer"),
    })
  }

  // ---- Loading / Error states ----

  if (error) {
    return (
      <div className="flex h-64 items-center justify-center">
        <p className="text-destructive">
          Failed to load consumers: {error.detail || error.message}
        </p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Consumers</h1>
          <p className="text-muted-foreground">
            Manage API consumers and their access keys
          </p>
        </div>
        {canWrite && (
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="mr-1 h-4 w-4" />
            Add Consumer
          </Button>
        )}
      </div>

      {/* Table */}
      {isLoading ? (
        <div className="flex h-64 items-center justify-center">
          <p className="text-muted-foreground">Loading consumers...</p>
        </div>
      ) : data?.data.length === 0 ? (
        <div className="flex h-64 flex-col items-center justify-center gap-2">
          <Users className="h-10 w-10 text-muted-foreground" />
          <p className="text-muted-foreground">No consumers yet</p>
          {canWrite && (
            <Button variant="outline" onClick={() => setCreateOpen(true)}>
              <Plus className="mr-1 h-4 w-4" />
              Create your first consumer
            </Button>
          )}
        </div>
      ) : (
        <DataTable
          columns={columns}
          data={data?.data ?? []}
          searchKey="name"
          searchPlaceholder="Search consumers..."
        />
      )}

      {/* Create Dialog */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Create Consumer</DialogTitle>
            <DialogDescription>
              Add a new API consumer to your gateway.
            </DialogDescription>
          </DialogHeader>
          <ConsumerForm
            mode="create"
            onSubmit={handleCreate}
            isLoading={createConsumer.isPending}
          />
        </DialogContent>
      </Dialog>

      {/* Edit Dialog */}
      <Dialog
        open={!!editTarget}
        onOpenChange={(open) => !open && setEditTarget(null)}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Edit Consumer</DialogTitle>
            <DialogDescription>
              Update consumer details.
            </DialogDescription>
          </DialogHeader>
          {editTarget && (
            <ConsumerForm
              mode="edit"
              defaultValues={editTarget}
              onSubmit={handleEdit}
              isLoading={updateConsumer.isPending}
            />
          )}
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete Consumer</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <span className="font-medium text-foreground">
                {deleteTarget?.name}
              </span>
              ? This action cannot be undone. All associated API keys will be
              revoked.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button
              variant="outline"
              onClick={() => setDeleteTarget(null)}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleDelete}
              disabled={deleteConsumer.isPending}
            >
              {deleteConsumer.isPending ? "Deleting..." : "Delete"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}
