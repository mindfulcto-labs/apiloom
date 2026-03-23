"use client"

import * as React from "react"
import { Plus, RefreshCw } from "lucide-react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { useAuthStore } from "@/lib/stores/auth-store"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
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
import { ClustersTable, type FederationCluster } from "./clusters-table"

// ---------------------------------------------------------------------------
// API helpers (direct fetch via Next.js proxy — avoids apiClient coupling)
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

async function fetchClusters(): Promise<FederationCluster[]> {
  return apiFetch<FederationCluster[]>("/federation/clusters")
}

async function registerCluster(data: RegisterFormState): Promise<FederationCluster> {
  return apiFetch<FederationCluster>("/federation/clusters", {
    method: "POST",
    body: JSON.stringify(data),
  })
}

async function deregisterCluster(id: string): Promise<void> {
  return apiFetch<void>(`/federation/clusters/${id}`, { method: "DELETE" })
}

async function triggerSync(): Promise<{ synced_clusters: number; failed_clusters: number; errors?: string[] }> {
  return apiFetch("/federation/sync", { method: "POST" })
}

// ---------------------------------------------------------------------------
// Register cluster form state
// ---------------------------------------------------------------------------

interface RegisterFormState {
  id: string
  name: string
  control_plane_url: string
  token: string
  region: string
}

const emptyForm = (): RegisterFormState => ({
  id: crypto.randomUUID(),
  name: "",
  control_plane_url: "",
  token: "",
  region: "",
})

// ---------------------------------------------------------------------------
// Federation Page
// ---------------------------------------------------------------------------

export default function FederationPage() {
  const queryClient = useQueryClient()
  const [registerOpen, setRegisterOpen] = React.useState(false)
  const [form, setForm] = React.useState<RegisterFormState>(emptyForm())
  const [syncing, setSyncing] = React.useState(false)

  // Fetch cluster list
  const { data: clusters = [], isLoading, error } = useQuery({
    queryKey: ["federation-clusters"],
    queryFn: fetchClusters,
    refetchInterval: 30_000,
  })

  // Register mutation
  const registerMutation = useMutation({
    mutationFn: registerCluster,
    onSuccess: () => {
      toast.success("Cluster registered successfully")
      queryClient.invalidateQueries({ queryKey: ["federation-clusters"] })
      setRegisterOpen(false)
      setForm(emptyForm())
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to register cluster")
    },
  })

  // Deregister mutation
  const deregisterMutation = useMutation({
    mutationFn: deregisterCluster,
    onSuccess: () => {
      toast.success("Cluster deregistered")
      queryClient.invalidateQueries({ queryKey: ["federation-clusters"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to deregister cluster")
    },
  })

  // Sync all handler
  async function handleSyncAll() {
    setSyncing(true)
    try {
      const result = await triggerSync()
      const msg =
        result.failed_clusters > 0
          ? `Sync complete: ${result.synced_clusters} synced, ${result.failed_clusters} failed`
          : `Sync complete: ${result.synced_clusters} cluster(s) synced`
      toast.success(msg)
      queryClient.invalidateQueries({ queryKey: ["federation-clusters"] })
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Sync failed")
    } finally {
      setSyncing(false)
    }
  }

  function handleFormChange(field: keyof RegisterFormState, value: string) {
    setForm((prev) => ({ ...prev, [field]: value }))
  }

  function handleRegisterSubmit(e: React.FormEvent) {
    e.preventDefault()
    registerMutation.mutate(form)
  }

  // ---------------------------------------------------------------------------
  // Error state
  // ---------------------------------------------------------------------------

  if (error && !isLoading) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Federation</h1>
          <p className="text-muted-foreground">Manage multi-cluster federation</p>
        </div>
        <Card>
          <CardHeader>
            <CardTitle className="text-destructive">Failed to load clusters</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="mb-3 text-sm text-muted-foreground">
              {(error as Error).message}
            </p>
            <Button
              variant="outline"
              onClick={() => queryClient.invalidateQueries({ queryKey: ["federation-clusters"] })}
            >
              Retry
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  // ---------------------------------------------------------------------------
  // Main render
  // ---------------------------------------------------------------------------

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Federation</h1>
          <p className="text-muted-foreground">
            Register and monitor remote clusters. Config changes sync in parallel.
          </p>
        </div>
        <div className="flex gap-2">
          <Button
            variant="outline"
            onClick={handleSyncAll}
            disabled={syncing || clusters.length === 0}
          >
            <RefreshCw className={`mr-2 h-4 w-4 ${syncing ? "animate-spin" : ""}`} />
            {syncing ? "Syncing..." : "Sync All"}
          </Button>
          <Button onClick={() => setRegisterOpen(true)}>
            <Plus className="mr-2 h-4 w-4" />
            Register Cluster
          </Button>
        </div>
      </div>

      {/* Summary cards */}
      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Total Clusters
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">{clusters.length}</p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Healthy
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold text-green-600">
              {clusters.filter((c) => c.health === "healthy").length}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Unhealthy
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold text-red-600">
              {clusters.filter((c) => c.health !== "healthy").length}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Clusters table */}
      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <div
              key={i}
              className="flex items-center gap-4 rounded-lg border border-border p-4"
            >
              <div className="h-4 w-32 animate-pulse rounded bg-muted" />
              <div className="h-4 w-20 animate-pulse rounded bg-muted" />
              <div className="h-4 w-48 animate-pulse rounded bg-muted" />
              <div className="h-4 w-16 animate-pulse rounded bg-muted" />
            </div>
          ))}
        </div>
      ) : (
        <ClustersTable
          clusters={clusters}
          onDelete={(id) => deregisterMutation.mutateAsync(id)}
        />
      )}

      {/* Register cluster dialog */}
      <Dialog
        open={registerOpen}
        onOpenChange={(open) => {
          setRegisterOpen(open)
          if (!open) setForm(emptyForm())
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Register Cluster</DialogTitle>
            <DialogDescription>
              Add a remote cluster to this federation. Config changes will be pushed to it automatically.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleRegisterSubmit} className="space-y-4 pt-2">
            <div className="space-y-1.5">
              <Label htmlFor="cluster-name">Name *</Label>
              <Input
                id="cluster-name"
                placeholder="eu-west-prod"
                value={form.name}
                onChange={(e) => handleFormChange("name", e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="cluster-url">Control Plane URL *</Label>
              <Input
                id="cluster-url"
                placeholder="https://eu-west.apiloom.io"
                value={form.control_plane_url}
                onChange={(e) => handleFormChange("control_plane_url", e.target.value)}
                required
                type="url"
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="cluster-region">Region *</Label>
              <Input
                id="cluster-region"
                placeholder="eu-west-1"
                value={form.region}
                onChange={(e) => handleFormChange("region", e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="cluster-token">API Token *</Label>
              <Input
                id="cluster-token"
                type="password"
                placeholder="Scoped API key for this cluster"
                value={form.token}
                onChange={(e) => handleFormChange("token", e.target.value)}
                required
              />
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => setRegisterOpen(false)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={registerMutation.isPending}>
                {registerMutation.isPending ? "Registering..." : "Register"}
              </Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
