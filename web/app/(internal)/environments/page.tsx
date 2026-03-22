"use client"

import * as React from "react"
import { Plus } from "lucide-react"
import { toast } from "sonner"

import type { Environment, CreateEnvironmentRequest } from "@/lib/api/types"
import {
  useEnvironments,
  useCreateEnvironment,
  useDeleteEnvironment,
  usePromoteEnvironment,
} from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import { DataTable } from "@/components/ui/data-table"
import { Button } from "@/components/ui/button"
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
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { createEnvironmentColumns } from "./columns"

// ---------------------------------------------------------------------------
// Skeleton rows for loading state
// ---------------------------------------------------------------------------

function TableSkeleton() {
  return (
    <div className="space-y-3">
      {Array.from({ length: 3 }).map((_, i) => (
        <div
          key={i}
          className="flex items-center gap-4 rounded-lg border border-border p-4"
        >
          <div className="h-4 w-32 animate-pulse rounded bg-muted" />
          <div className="h-4 w-48 animate-pulse rounded bg-muted" />
          <div className="h-4 w-12 animate-pulse rounded bg-muted" />
          <div className="ml-auto h-4 w-16 animate-pulse rounded bg-muted" />
        </div>
      ))}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Create Environment Form
// ---------------------------------------------------------------------------

function CreateEnvironmentForm({
  onSubmit,
  isLoading,
}: {
  onSubmit: (req: CreateEnvironmentRequest) => void
  isLoading: boolean
}) {
  const [name, setName] = React.useState("")
  const [description, setDescription] = React.useState("")

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    onSubmit({ name, description })
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="env-name">Name</Label>
        <Input
          id="env-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="e.g., QA, Canary, DR"
          required
          minLength={2}
          maxLength={50}
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="env-desc">Description</Label>
        <Input
          id="env-desc"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Purpose of this environment"
        />
      </div>
      <div className="flex justify-end gap-2">
        <Button type="submit" disabled={isLoading || name.length < 2}>
          {isLoading ? "Creating..." : "Create"}
        </Button>
      </div>
    </form>
  )
}

// ---------------------------------------------------------------------------
// Promote Dialog
// ---------------------------------------------------------------------------

function PromoteDialog({
  source,
  environments,
  onPromote,
  onClose,
  isLoading,
}: {
  source: Environment
  environments: Environment[]
  onPromote: (targetId: string) => void
  onClose: () => void
  isLoading: boolean
}) {
  const [targetId, setTargetId] = React.useState("")

  const targets = environments.filter((e) => e.id !== source.id)

  return (
    <div className="space-y-4">
      <p className="text-sm text-muted-foreground">
        Promote configuration from <strong>{source.name}</strong> to another
        environment. Routes and backends will be copied to the target.
      </p>
      <div className="space-y-2">
        <Label htmlFor="target-env">Target Environment</Label>
        <Select value={targetId} onValueChange={(val) => setTargetId(val ?? "")}>
          <SelectTrigger id="target-env">
            <SelectValue placeholder="Select target environment" />
          </SelectTrigger>
          <SelectContent>
            {targets.map((env) => (
              <SelectItem key={env.id} value={env.id}>
                {env.name}
                {env.is_production ? " (Production)" : ""}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button
          onClick={() => onPromote(targetId)}
          disabled={!targetId || isLoading}
        >
          {isLoading ? "Promoting..." : "Promote"}
        </Button>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Environments Page
// ---------------------------------------------------------------------------

export default function EnvironmentsPage() {
  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "routes:write") : false

  // Data
  const { data: environments, isLoading, error, refetch } = useEnvironments()
  const createMutation = useCreateEnvironment()
  const deleteMutation = useDeleteEnvironment()
  const promoteMutation = usePromoteEnvironment()

  // Dialog state
  const [createOpen, setCreateOpen] = React.useState(false)
  const [promoteEnv, setPromoteEnv] = React.useState<Environment | null>(null)
  const [deleteEnv, setDeleteEnv] = React.useState<Environment | null>(null)

  // Column definitions
  const columns = React.useMemo(
    () =>
      createEnvironmentColumns({
        canWrite,
        onPromote: (env) => setPromoteEnv(env),
        onDelete: (env) => setDeleteEnv(env),
      }),
    [canWrite]
  )

  // Handlers
  function handleCreate(req: CreateEnvironmentRequest) {
    createMutation.mutate(req, {
      onSuccess: () => {
        toast.success("Environment created")
        setCreateOpen(false)
      },
      onError: (err) => {
        toast.error(err.detail || "Failed to create environment")
      },
    })
  }

  function handlePromote(targetId: string) {
    if (!promoteEnv) return
    promoteMutation.mutate(
      { sourceId: promoteEnv.id, targetId },
      {
        onSuccess: (result) => {
          const total =
            result.routes_created +
            result.routes_updated +
            result.backends_created +
            result.backends_updated
          toast.success(
            `Promotion complete: ${result.routes_created} routes created, ${result.routes_updated} updated, ${result.backends_created} backends created, ${result.backends_updated} updated (${total} total)`
          )
          setPromoteEnv(null)
        },
        onError: (err) => {
          toast.error(err.detail || "Promotion failed")
        },
      }
    )
  }

  function handleDelete() {
    if (!deleteEnv) return
    deleteMutation.mutate(deleteEnv.id, {
      onSuccess: () => {
        toast.success(`Environment "${deleteEnv.name}" deleted`)
        setDeleteEnv(null)
      },
      onError: (err) => {
        toast.error(err.detail || "Failed to delete environment")
      },
    })
  }

  // Error state
  if (error && !isLoading) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Environments</h1>
          <p className="text-muted-foreground">
            Manage deployment environments and promote configurations
          </p>
        </div>
        <Card>
          <CardHeader>
            <CardTitle className="text-destructive">
              Failed to load environments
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

  const envList = environments ?? []

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Environments</h1>
          <p className="text-muted-foreground">
            Manage deployment environments and promote configurations
          </p>
        </div>
        {canWrite && (
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="mr-2 h-4 w-4" />
            Create Environment
          </Button>
        )}
      </div>

      {/* Table */}
      {isLoading ? (
        <TableSkeleton />
      ) : envList.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12">
            <p className="text-lg font-medium text-muted-foreground">
              No environments yet
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              Create environments to separate dev, staging, and production
              configurations.
            </p>
            {canWrite && (
              <Button className="mt-4" onClick={() => setCreateOpen(true)}>
                <Plus className="mr-2 h-4 w-4" />
                Create Environment
              </Button>
            )}
          </CardContent>
        </Card>
      ) : (
        <DataTable
          columns={columns}
          data={envList}
          searchKey="name"
          searchPlaceholder="Search environments..."
        />
      )}

      {/* Create Dialog */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Create Environment</DialogTitle>
            <DialogDescription>
              Add a new deployment environment for your API configurations.
            </DialogDescription>
          </DialogHeader>
          <CreateEnvironmentForm
            onSubmit={handleCreate}
            isLoading={createMutation.isPending}
          />
        </DialogContent>
      </Dialog>

      {/* Promote Dialog */}
      <Dialog
        open={promoteEnv !== null}
        onOpenChange={(open) => {
          if (!open) setPromoteEnv(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Promote Environment</DialogTitle>
            <DialogDescription>
              Copy configuration from one environment to another.
            </DialogDescription>
          </DialogHeader>
          {promoteEnv && (
            <PromoteDialog
              source={promoteEnv}
              environments={envList}
              onPromote={handlePromote}
              onClose={() => setPromoteEnv(null)}
              isLoading={promoteMutation.isPending}
            />
          )}
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={deleteEnv !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteEnv(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Environment</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete &ldquo;{deleteEnv?.name}&rdquo;?
              All routes and backends in this environment will be removed. This
              action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDeleteEnv(null)}>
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
    </div>
  )
}
