"use client"

import * as React from "react"
import { type ColumnDef } from "@tanstack/react-table"
import { Copy, Key, MoreHorizontal, RefreshCw, Trash2, AlertTriangle } from "lucide-react"
import { formatDistanceToNow } from "date-fns"
import { toast } from "sonner"

import type { APIKey } from "@/lib/api/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { DataTable, DataTableColumnHeader } from "@/components/ui/data-table"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  useConsumerKeys,
  useCreateKey,
  useRotateKey,
  useRevokeKey,
} from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"

// ---------------------------------------------------------------------------
// Key status badge helper
// ---------------------------------------------------------------------------

function keyStatusBadge(key: APIKey) {
  if (!key.is_active && key.deprecated_at) {
    return <Badge variant="warning">Deprecated</Badge>
  }
  if (!key.is_active) {
    return <Badge variant="error">Revoked</Badge>
  }
  return <Badge variant="success">Active</Badge>
}

// ---------------------------------------------------------------------------
// Keys Table
// ---------------------------------------------------------------------------

export function KeysTable({ consumerId }: { consumerId: string }) {
  const { data, isLoading } = useConsumerKeys(consumerId)
  const createKey = useCreateKey(consumerId)
  const rotateKey = useRotateKey()
  const revokeKey = useRevokeKey()

  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "consumers:write") : false

  const [newKeyValue, setNewKeyValue] = React.useState<string | null>(null)
  const [rotateTarget, setRotateTarget] = React.useState<APIKey | null>(null)
  const [revokeTarget, setRevokeTarget] = React.useState<APIKey | null>(null)

  // ---- Columns ----

  const columns = React.useMemo<ColumnDef<APIKey>[]>(() => {
    const cols: ColumnDef<APIKey>[] = [
      {
        accessorKey: "key_prefix",
        header: "Key",
        cell: ({ row }) => (
          <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">
            {row.original.key_prefix}...
          </code>
        ),
      },
      {
        id: "status",
        header: "Status",
        cell: ({ row }) => keyStatusBadge(row.original),
      },
      {
        accessorKey: "last_used_at",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Last Used" />
        ),
        cell: ({ row }) => {
          const val = row.original.last_used_at
          if (!val) {
            return <span className="text-muted-foreground text-sm">Never</span>
          }
          return (
            <span className="text-muted-foreground text-sm">
              {formatDistanceToNow(new Date(val), { addSuffix: true })}
            </span>
          )
        },
      },
      {
        accessorKey: "created_at",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Created" />
        ),
        cell: ({ row }) => (
          <span className="text-muted-foreground text-sm">
            {formatDistanceToNow(new Date(row.original.created_at), {
              addSuffix: true,
            })}
          </span>
        ),
      },
    ]

    if (canWrite) {
      cols.push({
        id: "actions",
        cell: ({ row }) => {
          const apiKey = row.original
          if (!apiKey.is_active) return null
          return (
            <DropdownMenu>
              <DropdownMenuTrigger
                render={<Button variant="ghost" size="icon-xs" />}
              >
                <MoreHorizontal className="h-4 w-4" />
                <span className="sr-only">Actions</span>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={() => setRotateTarget(apiKey)}>
                  <RefreshCw />
                  Rotate
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  variant="destructive"
                  onClick={() => setRevokeTarget(apiKey)}
                >
                  <Trash2 />
                  Revoke
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          )
        },
      })
    }

    return cols
  }, [canWrite])

  // ---- Handlers ----

  function handleCreateKey() {
    createKey.mutate(undefined, {
      onSuccess: (res) => {
        setNewKeyValue(res.key)
        toast.success("API key created")
      },
      onError: (err) => toast.error(err.detail || "Failed to create key"),
    })
  }

  function handleRotate() {
    if (!rotateTarget) return
    rotateKey.mutate(
      { consumerId, keyId: rotateTarget.id },
      {
        onSuccess: (res) => {
          setRotateTarget(null)
          setNewKeyValue(res.key)
          toast.success("Key rotated successfully")
        },
        onError: (err) => toast.error(err.detail || "Failed to rotate key"),
      }
    )
  }

  function handleRevoke() {
    if (!revokeTarget) return
    revokeKey.mutate(
      { consumerId, keyId: revokeTarget.id },
      {
        onSuccess: () => {
          setRevokeTarget(null)
          toast.success("Key revoked")
        },
        onError: (err) => toast.error(err.detail || "Failed to revoke key"),
      }
    )
  }

  function handleCopyKey() {
    if (!newKeyValue) return
    navigator.clipboard.writeText(newKeyValue)
    toast.success("Key copied to clipboard")
  }

  // ---- Render ----

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold">API Keys</h2>
        {canWrite && (
          <Button
            variant="outline"
            size="sm"
            onClick={handleCreateKey}
            disabled={createKey.isPending}
          >
            <Key className="mr-1 h-3.5 w-3.5" />
            {createKey.isPending ? "Creating..." : "Create Key"}
          </Button>
        )}
      </div>

      {isLoading ? (
        <p className="text-sm text-muted-foreground">Loading keys...</p>
      ) : (
        <DataTable
          columns={columns}
          data={data?.data ?? []}
          pageSize={5}
        />
      )}

      {/* One-time key display dialog */}
      <Dialog
        open={!!newKeyValue}
        onOpenChange={(open) => !open && setNewKeyValue(null)}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>API Key Created</DialogTitle>
            <DialogDescription>
              Copy this key now. It will not be shown again.
            </DialogDescription>
          </DialogHeader>

          <div className="flex items-center gap-2">
            <Input
              readOnly
              value={newKeyValue ?? ""}
              className="font-mono text-xs"
            />
            <Button variant="outline" size="icon" onClick={handleCopyKey}>
              <Copy className="h-4 w-4" />
            </Button>
          </div>

          <div className="flex items-start gap-2 rounded-lg border border-warning/30 bg-warning/5 p-3">
            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
            <p className="text-xs text-warning">
              This key will only be shown once. Store it securely before closing
              this dialog.
            </p>
          </div>

          <DialogFooter showCloseButton />
        </DialogContent>
      </Dialog>

      {/* Rotate confirmation */}
      <Dialog
        open={!!rotateTarget}
        onOpenChange={(open) => !open && setRotateTarget(null)}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Rotate API Key</DialogTitle>
            <DialogDescription>
              This will create a new key and deprecate the current one. The old
              key will remain active for a 1-hour grace period to allow
              migration.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setRotateTarget(null)}>
              Cancel
            </Button>
            <Button onClick={handleRotate} disabled={rotateKey.isPending}>
              {rotateKey.isPending ? "Rotating..." : "Rotate Key"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Revoke confirmation */}
      <Dialog
        open={!!revokeTarget}
        onOpenChange={(open) => !open && setRevokeTarget(null)}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Revoke API Key</DialogTitle>
            <DialogDescription>
              This will immediately disable the key{" "}
              <code className="rounded bg-muted px-1 py-0.5 font-mono text-xs">
                {revokeTarget?.key_prefix}...
              </code>
              . Any requests using this key will be rejected. This cannot be
              undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setRevokeTarget(null)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleRevoke}
              disabled={revokeKey.isPending}
            >
              {revokeKey.isPending ? "Revoking..." : "Revoke Key"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}
