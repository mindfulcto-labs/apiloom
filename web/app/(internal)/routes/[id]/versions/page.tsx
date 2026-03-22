"use client"

import * as React from "react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { ArrowLeft, GitCompare, Plus, AlertTriangle, Gauge, AlertCircle, RefreshCw } from "lucide-react"
import { toast } from "sonner"

import {
  useRouteVersions,
  useCreateVersion,
  useVersionDiff,
  useCanaryConfig,
  useSetCanary,
  useClearCanary,
} from "@/lib/api/hooks"
import type { APIVersion, DiffResponse } from "@/lib/api/types"
import { Badge } from "@/components/ui/badge"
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
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"

// ---------------------------------------------------------------------------
// Create Version Dialog
// ---------------------------------------------------------------------------

function CreateVersionDialog({
  open,
  onOpenChange,
  onSubmit,
  isLoading,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (tag: string, changelog: string) => void
  isLoading: boolean
}) {
  const [tag, setTag] = React.useState("")
  const [changelog, setChangelog] = React.useState("")

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    onSubmit(tag, changelog)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Create Version</DialogTitle>
          <DialogDescription>
            Tag the current route configuration as a named version.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="version-tag">Version Tag</Label>
            <Input
              id="version-tag"
              placeholder="v1.2.0"
              value={tag}
              onChange={(e) => setTag(e.target.value)}
              pattern="^v\d+\.\d+\.\d+$"
              required
            />
            <p className="text-xs text-muted-foreground">
              Semver format: vMAJOR.MINOR.PATCH
            </p>
          </div>
          <div className="space-y-2">
            <Label htmlFor="changelog">Changelog (optional)</Label>
            <Input
              id="changelog"
              placeholder="What changed in this version?"
              value={changelog}
              onChange={(e) => setChangelog(e.target.value)}
            />
          </div>
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isLoading || !tag}>
              {isLoading ? "Creating..." : "Create Version"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Diff View
// ---------------------------------------------------------------------------

function DiffView({ diffData }: { diffData: DiffResponse }) {
  const { diff, migration_notes, is_breaking } = diffData

  return (
    <div className="space-y-4">
      {is_breaking && (
        <div className="flex items-center gap-2 rounded-lg border border-destructive/50 bg-destructive/5 p-3 text-sm text-destructive">
          <AlertTriangle className="h-4 w-4" />
          This diff contains breaking changes.
        </div>
      )}

      {diff.removed.length > 0 && (
        <div>
          <h4 className="mb-2 text-sm font-medium text-destructive">
            Removed Fields
          </h4>
          <div className="space-y-1">
            {diff.removed.map((field) => (
              <div
                key={field}
                className="rounded bg-destructive/10 px-3 py-1.5 font-mono text-xs text-destructive"
              >
                - {field}
              </div>
            ))}
          </div>
        </div>
      )}

      {diff.added.length > 0 && (
        <div>
          <h4 className="mb-2 text-sm font-medium text-green-600 dark:text-green-400">
            Added Fields
          </h4>
          <div className="space-y-1">
            {diff.added.map((field) => (
              <div
                key={field}
                className="rounded bg-green-500/10 px-3 py-1.5 font-mono text-xs text-green-600 dark:text-green-400"
              >
                + {field}
              </div>
            ))}
          </div>
        </div>
      )}

      {diff.changed.length > 0 && (
        <div>
          <h4 className="mb-2 text-sm font-medium text-yellow-600 dark:text-yellow-400">
            Changed Fields
          </h4>
          <div className="space-y-1">
            {diff.changed.map((c) => (
              <div
                key={c.field}
                className="rounded bg-yellow-500/10 px-3 py-1.5 font-mono text-xs text-yellow-600 dark:text-yellow-400"
              >
                ~ {c.field}: {c.old_value} {"->"} {c.new_value}
              </div>
            ))}
          </div>
        </div>
      )}

      {migration_notes.length > 0 && (
        <div>
          <h4 className="mb-2 text-sm font-medium">Migration Notes</h4>
          <ul className="list-inside list-disc space-y-1 text-sm text-muted-foreground">
            {migration_notes.map((note, i) => (
              <li key={i}>{note}</li>
            ))}
          </ul>
        </div>
      )}

      {diff.added.length === 0 &&
        diff.removed.length === 0 &&
        diff.changed.length === 0 && (
          <p className="text-sm text-muted-foreground">
            No differences found between these versions.
          </p>
        )}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Canary Section
// ---------------------------------------------------------------------------

function CanarySection({
  routeId,
  versions,
}: {
  routeId: string
  versions: APIVersion[]
}) {
  const { data: canary } = useCanaryConfig(routeId)
  const setCanaryMutation = useSetCanary(routeId)
  const clearCanaryMutation = useClearCanary(routeId)

  const [weight, setWeight] = React.useState(canary?.canary_weight ?? 0)
  const [selectedCanaryId, setSelectedCanaryId] = React.useState(
    canary?.canary_version_id ?? ""
  )

  React.useEffect(() => {
    if (canary) {
      setWeight(canary.canary_weight)
      setSelectedCanaryId(canary.canary_version_id)
    }
  }, [canary])

  function handleEnable() {
    if (!selectedCanaryId) {
      toast.error("Select a canary version first")
      return
    }
    setCanaryMutation.mutate(
      { canary_version_id: selectedCanaryId, weight },
      {
        onSuccess: () => toast.success(`Canary enabled at ${weight}%`),
        onError: (err) => toast.error(err.detail || "Failed to enable canary"),
      }
    )
  }

  function handleDisable() {
    clearCanaryMutation.mutate(undefined, {
      onSuccess: () => {
        setWeight(0)
        setSelectedCanaryId("")
        toast.success("Canary disabled")
      },
      onError: (err) => toast.error(err.detail || "Failed to disable canary"),
    })
  }

  function handleWeightChange(newWeight: number) {
    setWeight(newWeight)
    if (canary) {
      setCanaryMutation.mutate(
        { canary_version_id: selectedCanaryId, weight: newWeight },
        { onError: (err) => toast.error(err.detail || "Failed to update canary weight") }
      )
    }
  }

  const primaryVersion = canary
    ? versions.find((v) => v.id === canary.primary_version_id)
    : null
  const canaryVersion = canary
    ? versions.find((v) => v.id === canary.canary_version_id)
    : null

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Gauge className="h-5 w-5 text-muted-foreground" />
            <CardTitle>Canary Routing</CardTitle>
          </div>
          {canary ? (
            <Button variant="outline" size="sm" onClick={handleDisable} disabled={clearCanaryMutation.isPending}>
              Disable Canary
            </Button>
          ) : (
            <Button size="sm" onClick={handleEnable} disabled={versions.length < 2 || setCanaryMutation.isPending}>
              Enable Canary
            </Button>
          )}
        </div>
        <CardDescription>
          Split traffic between two versions by weight percentage.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {canary ? (
          <div className="space-y-4">
            <div className="flex items-center justify-between text-sm">
              <span>
                Primary: <Badge variant="outline">{primaryVersion?.version_tag ?? "unknown"}</Badge>
              </span>
              <span>
                Canary: <Badge variant="secondary">{canaryVersion?.version_tag ?? "unknown"}</Badge>
              </span>
            </div>
            <div className="space-y-2">
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Primary ({100 - weight}%)</span>
                <span>Canary ({weight}%)</span>
              </div>
              <input
                type="range"
                min={0}
                max={100}
                value={weight}
                onChange={(e) => handleWeightChange(Number(e.target.value))}
                className="w-full accent-primary"
              />
            </div>
          </div>
        ) : (
          <div className="space-y-3">
            {versions.length < 2 ? (
              <p className="text-sm text-muted-foreground">
                At least 2 versions are required to enable canary routing.
              </p>
            ) : (
              <div className="space-y-2">
                <Label>Canary Version</Label>
                <select
                  value={selectedCanaryId}
                  onChange={(e) => setSelectedCanaryId(e.target.value)}
                  className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                >
                  <option value="">Select a version...</option>
                  {versions.map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.version_tag}
                    </option>
                  ))}
                </select>
                <div className="space-y-1">
                  <Label>Weight ({weight}%)</Label>
                  <input
                    type="range"
                    min={0}
                    max={100}
                    value={weight}
                    onChange={(e) => setWeight(Number(e.target.value))}
                    className="w-full accent-primary"
                  />
                </div>
              </div>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// Version History Page
// ---------------------------------------------------------------------------

export default function VersionsPage() {
  const params = useParams<{ id: string }>()
  const routeId = params.id

  const { data: versions, isLoading, error, refetch } = useRouteVersions(routeId)
  const createVersionMutation = useCreateVersion(routeId)

  const versionList = versions ?? []

  const [createOpen, setCreateOpen] = React.useState(false)
  const [diffOpen, setDiffOpen] = React.useState(false)
  const [diffData, setDiffData] = React.useState<DiffResponse | null>(null)
  const [compareFrom, setCompareFrom] = React.useState("")
  const [compareTo, setCompareTo] = React.useState("")

  // Diff query -- only runs when both are set and diff dialog is open
  const { data: fetchedDiff } = useVersionDiff(routeId, compareFrom, compareTo)

  function handleCreate(tag: string, changelog: string) {
    createVersionMutation.mutate(
      { version_tag: tag, changelog },
      {
        onSuccess: () => {
          setCreateOpen(false)
          toast.success(`Version ${tag} created`)
        },
        onError: (err) => toast.error(err.detail || "Failed to create version"),
      }
    )
  }

  function handleCompare() {
    if (!compareFrom || !compareTo) {
      toast.error("Select two versions to compare")
      return
    }
    if (fetchedDiff) {
      setDiffData(fetchedDiff)
    }
    setDiffOpen(true)
  }

  // Update diff data when it arrives
  React.useEffect(() => {
    if (fetchedDiff && diffOpen) {
      setDiffData(fetchedDiff)
    }
  }, [fetchedDiff, diffOpen])

  function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    })
  }

  if (isLoading) {
    return (
      <div className="space-y-6">
        <Link
          href={`/routes/${routeId}`}
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Route Detail
        </Link>
        <div className="space-y-4">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="h-16 animate-pulse rounded-xl bg-muted" />
          ))}
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="space-y-6">
        <Link
          href={`/routes/${routeId}`}
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Route Detail
        </Link>
        <div className="flex flex-col items-center justify-center rounded-lg border border-border py-16">
          <AlertCircle className="mb-2 h-8 w-8 text-destructive" />
          <p className="text-lg font-medium text-muted-foreground">Failed to load versions</p>
          <Button variant="outline" size="sm" className="mt-4" onClick={() => refetch()}>
            <RefreshCw className="mr-2 h-3.5 w-3.5" />
            Retry
          </Button>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Breadcrumb */}
      <Link
        href={`/routes/${routeId}`}
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Route Detail
      </Link>

      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">
            Version History
          </h1>
          <p className="text-sm text-muted-foreground">
            Track configuration changes and manage version deployments.
          </p>
        </div>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          Create Version
        </Button>
      </div>

      {/* Canary section */}
      <CanarySection routeId={routeId} versions={versionList} />

      {/* Compare controls */}
      {versionList.length >= 2 && (
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <GitCompare className="h-5 w-5 text-muted-foreground" />
              <CardTitle>Compare Versions</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            <div className="flex items-end gap-3">
              <div className="flex-1 space-y-1">
                <Label>From</Label>
                <select
                  value={compareFrom}
                  onChange={(e) => setCompareFrom(e.target.value)}
                  className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                >
                  <option value="">Select version...</option>
                  {versionList.map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.version_tag}
                    </option>
                  ))}
                </select>
              </div>
              <div className="flex-1 space-y-1">
                <Label>To</Label>
                <select
                  value={compareTo}
                  onChange={(e) => setCompareTo(e.target.value)}
                  className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                >
                  <option value="">Select version...</option>
                  {versionList.map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.version_tag}
                    </option>
                  ))}
                </select>
              </div>
              <Button
                onClick={handleCompare}
                disabled={!compareFrom || !compareTo}
              >
                <GitCompare className="mr-2 h-4 w-4" />
                Compare
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Version history table */}
      <Card>
        <CardHeader>
          <CardTitle>Versions</CardTitle>
          <CardDescription>
            {versionList.length} version{versionList.length !== 1 ? "s" : ""} recorded
          </CardDescription>
        </CardHeader>
        <CardContent>
          {versionList.length === 0 ? (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No versions yet. Create your first version to start tracking
              configuration changes.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Tag</TableHead>
                  <TableHead>Date</TableHead>
                  <TableHead>Created By</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Changelog</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {versionList.map((v) => (
                  <TableRow key={v.id}>
                    <TableCell>
                      <span className="font-mono text-sm font-medium">
                        {v.version_tag}
                      </span>
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {formatDate(v.created_at)}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {v.created_by}
                    </TableCell>
                    <TableCell>
                      {v.is_breaking ? (
                        <Badge variant="destructive">Breaking</Badge>
                      ) : (
                        <Badge variant="outline">Compatible</Badge>
                      )}
                    </TableCell>
                    <TableCell className="max-w-xs truncate text-sm text-muted-foreground">
                      {v.changelog || "-"}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Create version dialog */}
      <CreateVersionDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onSubmit={handleCreate}
        isLoading={createVersionMutation.isPending}
      />

      {/* Diff dialog */}
      <Dialog open={diffOpen} onOpenChange={setDiffOpen}>
        <DialogContent className="sm:max-w-2xl max-h-[80vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Version Diff</DialogTitle>
            <DialogDescription>
              Comparing configuration changes between versions.
            </DialogDescription>
          </DialogHeader>
          {diffData && <DiffView diffData={diffData} />}
        </DialogContent>
      </Dialog>
    </div>
  )
}
