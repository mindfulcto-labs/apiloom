"use client"

import * as React from "react"
import {
  Plus,
  Trash2,
  RefreshCw,
  Flag,
  Pencil,
} from "lucide-react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card"
import {
  Table,
  TableHeader,
  TableBody,
  TableHead,
  TableRow,
  TableCell,
} from "@/components/ui/table"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useAuthStore } from "@/lib/stores/auth-store"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface FeatureFlag {
  key: string
  org_id: string
  environment: string
  enabled: boolean
  rollout: number // 0.0–1.0
}

interface CreateFlagInput {
  key: string
  org_id?: string
  environment?: string
  enabled: boolean
  rollout: number
}

interface UpdateFlagInput {
  enabled?: boolean
  rollout?: number
}

// ---------------------------------------------------------------------------
// API helpers
// ---------------------------------------------------------------------------

const BASE_URL = "/api/proxy"

function getAuthHeaders(): Record<string, string> {
  const headers: Record<string, string> = { "Content-Type": "application/json" }
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    headers["Authorization"] = `Bearer ${session.accessToken}`
  }
  return headers
}

async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: { ...getAuthHeaders(), ...(init.headers as Record<string, string>) },
  })
  if (res.status === 204) return undefined as T
  const body = await res.json()
  if (!res.ok) throw new Error(body?.detail ?? body?.title ?? "Request failed")
  return body as T
}

// ---------------------------------------------------------------------------
// New Flag Dialog
// ---------------------------------------------------------------------------

interface NewFlagDialogProps {
  open: boolean
  onClose: () => void
  onSubmit: (input: CreateFlagInput) => void
  isSubmitting: boolean
}

function NewFlagDialog({ open, onClose, onSubmit, isSubmitting }: NewFlagDialogProps) {
  const [key, setKey] = React.useState("")
  const [orgId, setOrgId] = React.useState("")
  const [env, setEnv] = React.useState("")
  const [enabled, setEnabled] = React.useState(true)
  const [rollout, setRollout] = React.useState(100)

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!key.trim()) return
    onSubmit({
      key: key.trim(),
      org_id: orgId.trim() || undefined,
      environment: env.trim() || undefined,
      enabled,
      rollout: rollout / 100,
    })
  }

  // Reset form when dialog opens.
  React.useEffect(() => {
    if (open) {
      setKey("")
      setOrgId("")
      setEnv("")
      setEnabled(true)
      setRollout(100)
    }
  }, [open])

  return (
    <Dialog open={open} onOpenChange={(v) => !v && onClose()}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>New Feature Flag</DialogTitle>
          <DialogDescription>
            Create a feature flag. Leave Org and Environment blank to apply globally.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 mt-2">
          <div className="space-y-1">
            <Label htmlFor="ff-key">Key *</Label>
            <Input
              id="ff-key"
              placeholder="e.g. new-agent-ui"
              value={key}
              onChange={(e) => setKey(e.target.value)}
              required
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="ff-org">Org ID (optional)</Label>
            <Input
              id="ff-org"
              placeholder="Leave blank for all orgs"
              value={orgId}
              onChange={(e) => setOrgId(e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="ff-env">Environment (optional)</Label>
            <Input
              id="ff-env"
              placeholder="e.g. production, staging"
              value={env}
              onChange={(e) => setEnv(e.target.value)}
            />
          </div>
          <div className="flex items-center justify-between">
            <Label htmlFor="ff-enabled">Enabled</Label>
            <button
              id="ff-enabled"
              type="button"
              role="switch"
              aria-checked={enabled}
              onClick={() => setEnabled((v) => !v)}
              className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors ${
                enabled ? "bg-primary" : "bg-muted"
              }`}
            >
              <span
                className={`inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform ${
                  enabled ? "translate-x-4" : "translate-x-0.5"
                }`}
              />
            </button>
          </div>
          <div className="space-y-1">
            <Label htmlFor="ff-rollout">Rollout: {rollout}%</Label>
            <input
              id="ff-rollout"
              type="range"
              min={0}
              max={100}
              value={rollout}
              onChange={(e) => setRollout(Number(e.target.value))}
              className="w-full accent-primary"
            />
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting || !key.trim()}>
              {isSubmitting ? "Creating..." : "Create Flag"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Edit Rollout Drawer (inline in table via state)
// ---------------------------------------------------------------------------

interface EditFlagDialogProps {
  flag: FeatureFlag | null
  onClose: () => void
  onSubmit: (key: string, input: UpdateFlagInput) => void
  isSubmitting: boolean
}

function EditFlagDialog({ flag, onClose, onSubmit, isSubmitting }: EditFlagDialogProps) {
  const [rollout, setRollout] = React.useState(100)

  React.useEffect(() => {
    if (flag) setRollout(Math.round(flag.rollout * 100))
  }, [flag])

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!flag) return
    onSubmit(flag.key, { rollout: rollout / 100 })
  }

  return (
    <Dialog open={!!flag} onOpenChange={(v) => !v && onClose()}>
      <DialogContent className="max-w-sm">
        <DialogHeader>
          <DialogTitle>Edit Rollout</DialogTitle>
          <DialogDescription>
            Adjust rollout percentage for{" "}
            <span className="font-mono font-medium">{flag?.key}</span>
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 mt-2">
          <div className="space-y-1">
            <Label htmlFor="edit-rollout">Rollout: {rollout}%</Label>
            <input
              id="edit-rollout"
              type="range"
              min={0}
              max={100}
              value={rollout}
              onChange={(e) => setRollout(Number(e.target.value))}
              className="w-full accent-primary"
            />
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Saving..." : "Save"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Confirm Delete Dialog
// ---------------------------------------------------------------------------

interface ConfirmDeleteDialogProps {
  flagKey: string | null
  onClose: () => void
  onConfirm: (key: string) => void
  isDeleting: boolean
}

function ConfirmDeleteDialog({ flagKey, onClose, onConfirm, isDeleting }: ConfirmDeleteDialogProps) {
  return (
    <Dialog open={!!flagKey} onOpenChange={(v) => !v && onClose()}>
      <DialogContent className="max-w-sm">
        <DialogHeader>
          <DialogTitle>Delete Feature Flag</DialogTitle>
          <DialogDescription>
            Delete <span className="font-mono font-medium">{flagKey}</span>? This cannot be undone.
          </DialogDescription>
        </DialogHeader>
        <div className="flex justify-end gap-2 mt-4">
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="destructive"
            onClick={() => flagKey && onConfirm(flagKey)}
            disabled={isDeleting}
          >
            {isDeleting ? "Deleting..." : "Delete"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Page component
// ---------------------------------------------------------------------------

export default function FeatureFlagsPage() {
  const queryClient = useQueryClient()
  const [showNewDialog, setShowNewDialog] = React.useState(false)
  const [editFlag, setEditFlag] = React.useState<FeatureFlag | null>(null)
  const [deleteKey, setDeleteKey] = React.useState<string | null>(null)

  const { data: flags = [], isLoading, refetch } = useQuery({
    queryKey: ["feature-flags"],
    queryFn: () => apiFetch<FeatureFlag[]>("/feature-flags"),
  })

  const createMutation = useMutation({
    mutationFn: (input: CreateFlagInput) =>
      apiFetch<FeatureFlag>("/feature-flags", {
        method: "POST",
        body: JSON.stringify(input),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["feature-flags"] })
      setShowNewDialog(false)
      toast.success("Feature flag created")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const toggleMutation = useMutation({
    mutationFn: ({ key, enabled }: { key: string; enabled: boolean }) =>
      apiFetch<FeatureFlag>(`/feature-flags/${encodeURIComponent(key)}`, {
        method: "PATCH",
        body: JSON.stringify({ enabled }),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["feature-flags"] })
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const updateMutation = useMutation({
    mutationFn: ({ key, input }: { key: string; input: UpdateFlagInput }) =>
      apiFetch<FeatureFlag>(`/feature-flags/${encodeURIComponent(key)}`, {
        method: "PATCH",
        body: JSON.stringify(input),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["feature-flags"] })
      setEditFlag(null)
      toast.success("Feature flag updated")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const deleteMutation = useMutation({
    mutationFn: (key: string) =>
      apiFetch<void>(`/feature-flags/${encodeURIComponent(key)}`, { method: "DELETE" }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["feature-flags"] })
      setDeleteKey(null)
      toast.success("Feature flag deleted")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Feature Flags</h1>
          <p className="text-muted-foreground">
            Manage per-org, per-environment feature flags with percentage rollout.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => refetch()}>
            <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
            Refresh
          </Button>
          <Button size="sm" onClick={() => setShowNewDialog(true)}>
            <Plus className="mr-1.5 h-3.5 w-3.5" />
            New Flag
          </Button>
        </div>
      </div>

      {/* Table */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Flag className="h-4 w-4" />
            Flags
          </CardTitle>
          <CardDescription>
            Toggle the Enabled switch to immediately enable or disable a flag.
          </CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground">
              Loading flags...
            </div>
          ) : flags.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center gap-2">
              <Flag className="h-8 w-8 text-muted-foreground/50" />
              <p className="text-muted-foreground">No feature flags yet.</p>
              <Button size="sm" variant="outline" onClick={() => setShowNewDialog(true)}>
                <Plus className="mr-1.5 h-3.5 w-3.5" />
                Create your first flag
              </Button>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Key</TableHead>
                  <TableHead>Org</TableHead>
                  <TableHead>Environment</TableHead>
                  <TableHead>Enabled</TableHead>
                  <TableHead>Rollout %</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {flags.map((flag) => (
                  <TableRow key={flag.key}>
                    <TableCell className="font-mono font-medium">{flag.key}</TableCell>
                    <TableCell>
                      {flag.org_id ? (
                        <span className="font-mono text-sm">{flag.org_id}</span>
                      ) : (
                        <Badge variant="secondary" className="text-xs">All</Badge>
                      )}
                    </TableCell>
                    <TableCell>
                      {flag.environment ? (
                        <Badge variant="outline" className="font-mono text-xs">
                          {flag.environment}
                        </Badge>
                      ) : (
                        <Badge variant="secondary" className="text-xs">All</Badge>
                      )}
                    </TableCell>
                    <TableCell>
                      <button
                        type="button"
                        role="switch"
                        aria-checked={flag.enabled}
                        onClick={() =>
                          toggleMutation.mutate({ key: flag.key, enabled: !flag.enabled })
                        }
                        disabled={toggleMutation.isPending}
                        className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors ${
                          flag.enabled ? "bg-primary" : "bg-muted"
                        }`}
                      >
                        <span
                          className={`inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform ${
                            flag.enabled ? "translate-x-4" : "translate-x-0.5"
                          }`}
                        />
                      </button>
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <div className="w-16 h-1.5 rounded-full bg-muted overflow-hidden">
                          <div
                            className="h-full bg-primary rounded-full"
                            style={{ width: `${Math.round(flag.rollout * 100)}%` }}
                          />
                        </div>
                        <span className="text-sm text-muted-foreground w-8">
                          {Math.round(flag.rollout * 100)}%
                        </span>
                      </div>
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex items-center justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setEditFlag(flag)}
                          className="h-7 w-7 p-0"
                        >
                          <Pencil className="h-3.5 w-3.5" />
                          <span className="sr-only">Edit rollout</span>
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setDeleteKey(flag.key)}
                          className="h-7 w-7 p-0 text-destructive hover:text-destructive"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                          <span className="sr-only">Delete</span>
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Dialogs */}
      <NewFlagDialog
        open={showNewDialog}
        onClose={() => setShowNewDialog(false)}
        onSubmit={(input) => createMutation.mutate(input)}
        isSubmitting={createMutation.isPending}
      />
      <EditFlagDialog
        flag={editFlag}
        onClose={() => setEditFlag(null)}
        onSubmit={(key, input) => updateMutation.mutate({ key, input })}
        isSubmitting={updateMutation.isPending}
      />
      <ConfirmDeleteDialog
        flagKey={deleteKey}
        onClose={() => setDeleteKey(null)}
        onConfirm={(key) => deleteMutation.mutate(key)}
        isDeleting={deleteMutation.isPending}
      />
    </div>
  )
}
