"use client"

import * as React from "react"
import Link from "next/link"
import { useParams, useRouter } from "next/navigation"
import { ArrowLeft, Pencil, Trash2, AlertCircle, RefreshCw } from "lucide-react"
import { toast } from "sonner"

import type { UpdateRouteRequest, CreateRouteRequest } from "@/lib/api/types"
import { useRoute, useUpdateRoute, useDeleteRoute, useTrafficMetrics } from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart } from "@/components/ui/charts"
import { StatusIndicator } from "@/components/ui/status-indicator"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { RouteForm } from "../route-form"
import { extractEndpoint, formatRelativeTime } from "../columns"

// ---------------------------------------------------------------------------
// Loading skeleton
// ---------------------------------------------------------------------------

function DetailSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <div className="h-8 w-48 animate-pulse rounded bg-muted" />
        <div className="h-5 w-12 animate-pulse rounded bg-muted" />
      </div>
      <div className="grid gap-4 sm:grid-cols-3">
        {Array.from({ length: 3 }).map((_, i) => (
          <div key={i} className="h-24 animate-pulse rounded-xl bg-muted" />
        ))}
      </div>
      <div className="h-64 animate-pulse rounded-xl bg-muted" />
    </div>
  )
}

// ---------------------------------------------------------------------------
// Route Detail Page
// ---------------------------------------------------------------------------

export default function RouteDetailPage() {
  const params = useParams<{ id: string }>()
  const router = useRouter()
  const routeId = params.id

  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "routes:write") : false

  const { data: route, isLoading, error } = useRoute(routeId)
  const updateMutation = useUpdateRoute()
  const deleteMutation = useDeleteRoute()

  // Real traffic data
  const { data: trafficData, isLoading: trafficLoading, error: trafficError, refetch: refetchTraffic } = useTrafficMetrics({
    route_id: routeId,
    period: "7d",
  })

  const [editOpen, setEditOpen] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)

  // Handlers
  function handleEdit(payload: CreateRouteRequest | UpdateRouteRequest) {
    if (!route) return
    updateMutation.mutate(
      { id: route.id, data: payload as UpdateRouteRequest },
      {
        onSuccess: () => {
          toast.success("Route updated")
          setEditOpen(false)
        },
        onError: (err) => {
          toast.error(err.detail || "Failed to update route")
        },
      }
    )
  }

  function handleDelete() {
    if (!route) return
    deleteMutation.mutate(route.id, {
      onSuccess: () => {
        toast.success(`Route "${route.name}" deleted`)
        router.push("/routes")
      },
      onError: (err) => {
        toast.error(err.detail || "Failed to delete route")
      },
    })
  }

  // Loading state
  if (isLoading) {
    return (
      <div className="space-y-6">
        <Link
          href="/routes"
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Routes
        </Link>
        <DetailSkeleton />
      </div>
    )
  }

  // 404 state
  if (!route || error) {
    return (
      <div className="space-y-6">
        <Link
          href="/routes"
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Routes
        </Link>
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12">
            <p className="text-lg font-medium text-muted-foreground">
              Route not found
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              The route you are looking for does not exist or was deleted.
            </p>
            <Button variant="outline" className="mt-4" onClick={() => router.push("/routes")}>
              Back to Routes
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  const { method, path: endpointPath } = extractEndpoint(route.config)
  const backendHosts = Array.isArray(route.config.backend)
    ? (route.config.backend as string[])
    : []

  // Transform traffic data for chart
  const trafficChartData = (trafficData?.time_series ?? []).map((point) => ({
    day: new Date(point.timestamp).toLocaleDateString([], { weekday: "short" }),
    rps: point.requests,
    latency: point.latency_ms,
    errors: point.errors,
  }))

  return (
    <div className="space-y-6">
      {/* Breadcrumb */}
      <Link
        href="/routes"
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Routes
      </Link>

      {/* Page header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold tracking-tight">{route.name}</h1>
          <Badge variant="outline">v{route.version}</Badge>
          <StatusIndicator
            status={route.is_active ? "healthy" : "down"}
            label={route.is_active ? "Active" : "Inactive"}
            size="sm"
          />
        </div>
        {canWrite && (
          <div className="flex items-center gap-2">
            <Button variant="outline" onClick={() => setEditOpen(true)}>
              <Pencil className="mr-2 h-3.5 w-3.5" />
              Edit
            </Button>
            <Button variant="destructive" onClick={() => setDeleteOpen(true)}>
              <Trash2 className="mr-2 h-3.5 w-3.5" />
              Delete
            </Button>
          </div>
        )}
      </div>

      {/* 3-column info row */}
      <div className="grid gap-4 sm:grid-cols-3">
        <Card size="sm">
          <CardHeader>
            <CardDescription>Endpoint</CardDescription>
            <CardTitle className="flex items-center gap-2">
              <Badge variant="secondary">{method}</Badge>
              <code className="font-mono text-sm">{endpointPath}</code>
            </CardTitle>
          </CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader>
            <CardDescription>Backend Hosts</CardDescription>
            <CardTitle>
              {backendHosts.length > 0 ? (
                <ul className="space-y-0.5">
                  {backendHosts.map((host, i) => (
                    <li key={i} className="font-mono text-xs text-muted-foreground">
                      {host}
                    </li>
                  ))}
                </ul>
              ) : (
                <span className="text-sm text-muted-foreground">None configured</span>
              )}
            </CardTitle>
          </CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader>
            <CardDescription>Last Updated</CardDescription>
            <CardTitle
              title={new Date(route.updated_at).toLocaleString()}
            >
              {formatRelativeTime(route.updated_at)}
            </CardTitle>
          </CardHeader>
        </Card>
      </div>

      {/* Configuration */}
      <Card>
        <CardHeader>
          <CardTitle>Configuration</CardTitle>
        </CardHeader>
        <CardContent>
          <pre className="overflow-x-auto rounded-lg bg-muted p-4 font-mono text-xs leading-relaxed">
            {JSON.stringify(route.config, null, 2)}
          </pre>
          <p className="mt-2 text-xs text-muted-foreground">
            Checksum: {route.checksum}
          </p>
        </CardContent>
      </Card>

      {/* Metadata */}
      {route.metadata && Object.keys(route.metadata).length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Metadata</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-2 sm:grid-cols-2">
              {Object.entries(route.metadata).map(([key, value]) => (
                <div key={key} className="flex flex-col">
                  <dt className="text-xs font-medium text-muted-foreground">
                    {key}
                  </dt>
                  <dd className="text-sm">
                    {typeof value === "string" ? value : JSON.stringify(value)}
                  </dd>
                </div>
              ))}
            </dl>
          </CardContent>
        </Card>
      )}

      {/* Traffic summary */}
      <Card>
        <CardHeader>
          <CardTitle>Traffic (7d)</CardTitle>
          <CardDescription>
            Request rate and latency over the past week
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* Metric cards */}
          <div className="grid gap-4 sm:grid-cols-3">
            <MetricCard
              title="Total Requests"
              value={trafficLoading ? "..." : (trafficData?.total_requests?.toLocaleString() ?? "--")}
              description="this week"
            />
            <MetricCard
              title="p99 Latency"
              value={trafficLoading ? "..." : (trafficData ? `${trafficData.p99_latency_ms}ms` : "--")}
              description="milliseconds"
            />
            <MetricCard
              title="Error Rate"
              value={trafficLoading ? "..." : (trafficData ? `${trafficData.error_rate}%` : "--")}
              description="of total requests"
            />
          </div>
          {trafficError ? (
            <div className="flex flex-col items-center justify-center py-8">
              <AlertCircle className="mb-2 h-6 w-6 text-destructive" />
              <p className="text-sm text-muted-foreground mb-2">Failed to load traffic data</p>
              <Button variant="outline" size="sm" onClick={() => refetchTraffic()}>
                <RefreshCw className="mr-2 h-3.5 w-3.5" />
                Retry
              </Button>
            </div>
          ) : trafficLoading ? (
            <div className="animate-pulse rounded-lg bg-muted h-[250px]" />
          ) : trafficChartData.length === 0 ? (
            <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
              No traffic data available yet. Data appears when requests flow through this route.
            </div>
          ) : (
            <LineChart
              data={trafficChartData}
              dataKeys={["rps", "latency", "errors"]}
              xAxisKey="day"
              height={250}
              labels={{ rps: "Requests", latency: "Latency (ms)", errors: "Errors" }}
            />
          )}
        </CardContent>
      </Card>

      {/* Edit Dialog */}
      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Edit Route</DialogTitle>
            <DialogDescription>
              Update the route configuration.
            </DialogDescription>
          </DialogHeader>
          <RouteForm
            mode="edit"
            defaultValues={route}
            onSubmit={handleEdit}
            isLoading={updateMutation.isPending}
          />
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Dialog */}
      <Dialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Route</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete &ldquo;{route.name}&rdquo;?
              This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDeleteOpen(false)}>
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
