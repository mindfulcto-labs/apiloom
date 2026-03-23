"use client"

import * as React from "react"
import { Trash2 } from "lucide-react"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface FederationCluster {
  id: string
  name: string
  control_plane_url: string
  region: string
  tags?: Record<string, string>
  health: "healthy" | "unhealthy" | string
  last_seen: string
  registered_at: string
}

interface ClustersTableProps {
  clusters: FederationCluster[]
  onDelete: (id: string) => Promise<void>
}

// ---------------------------------------------------------------------------
// Health indicator dot
// ---------------------------------------------------------------------------

function HealthDot({ health, error }: { health: string; error?: string }) {
  const isHealthy = health === "healthy"
  return (
    <span
      className={`inline-block h-2.5 w-2.5 rounded-full ${
        isHealthy ? "bg-green-500" : "bg-red-500"
      }`}
      title={error ? `Unhealthy: ${error}` : health}
    />
  )
}

// ---------------------------------------------------------------------------
// ClustersTable
// ---------------------------------------------------------------------------

export function ClustersTable({ clusters, onDelete }: ClustersTableProps) {
  const [deleteTarget, setDeleteTarget] = React.useState<FederationCluster | null>(null)
  const [deleting, setDeleting] = React.useState(false)

  async function handleConfirmDelete() {
    if (!deleteTarget) return
    setDeleting(true)
    try {
      await onDelete(deleteTarget.id)
    } finally {
      setDeleting(false)
      setDeleteTarget(null)
    }
  }

  function formatLastSeen(ts: string) {
    try {
      return new Date(ts).toLocaleString()
    } catch {
      return ts
    }
  }

  return (
    <>
      <div className="rounded-md border border-border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Region</TableHead>
              <TableHead>Control Plane URL</TableHead>
              <TableHead>Health</TableHead>
              <TableHead>Last Seen</TableHead>
              <TableHead className="w-[80px]">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {clusters.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                  No clusters registered.
                </TableCell>
              </TableRow>
            ) : (
              clusters.map((cluster) => (
                <TableRow key={cluster.id}>
                  <TableCell className="font-medium">{cluster.name}</TableCell>
                  <TableCell>{cluster.region}</TableCell>
                  <TableCell>
                    <span className="font-mono text-xs text-muted-foreground">
                      {cluster.control_plane_url}
                    </span>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      <HealthDot health={cluster.health} />
                      <span className="text-xs capitalize">{cluster.health}</span>
                    </div>
                  </TableCell>
                  <TableCell className="text-xs text-muted-foreground">
                    {formatLastSeen(cluster.last_seen)}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-destructive hover:text-destructive"
                      onClick={() => setDeleteTarget(cluster)}
                    >
                      <Trash2 className="h-4 w-4" />
                      <span className="sr-only">Delete {cluster.name}</span>
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Delete confirmation dialog */}
      <Dialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Deregister Cluster</DialogTitle>
            <DialogDescription>
              Are you sure you want to deregister &ldquo;{deleteTarget?.name}&rdquo;?
              The cluster will no longer receive config syncs.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2 pt-2">
            <Button variant="outline" onClick={() => setDeleteTarget(null)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleConfirmDelete}
              disabled={deleting}
            >
              {deleting ? "Deregistering..." : "Deregister"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}
