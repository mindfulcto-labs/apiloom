"use client"

import * as React from "react"
import Link from "next/link"
import { useParams, useRouter } from "next/navigation"
import {
  ArrowLeft,
  Calendar,
  Key,
  Pencil,
  Trash2,
  Users,
  Zap,
  AlertTriangle,
  Clock,
} from "lucide-react"
import { format } from "date-fns"
import { toast } from "sonner"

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
import { MetricCard } from "@/components/ui/metric-card"
import { LineChart } from "@/components/ui/charts"
import {
  useConsumer,
  useConsumerKeys,
  useUpdateConsumer,
  useDeleteConsumer,
  useTrafficMetrics,
} from "@/lib/api/hooks"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import type { CreateConsumerRequest } from "@/lib/api/types"

import { ConsumerForm } from "../consumer-form"
import { KeysTable } from "./keys-table"

// ---------------------------------------------------------------------------
// Consumer Detail Page
// ---------------------------------------------------------------------------

export default function ConsumerDetailPage() {
  const params = useParams<{ id: string }>()
  const router = useRouter()
  const consumerId = params.id

  const { data: consumer, isLoading, error } = useConsumer(consumerId)
  const { data: keysData } = useConsumerKeys(consumerId)
  const updateConsumer = useUpdateConsumer()
  const deleteConsumer = useDeleteConsumer()

  // Usage data from real API
  const { data: trafficData, isLoading: trafficLoading } = useTrafficMetrics({
    consumer_id: consumerId,
    period: "30d",
  })

  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "consumers:write") : false

  const [editOpen, setEditOpen] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)

  // ---- Handlers ----

  function handleEdit(formData: CreateConsumerRequest) {
    if (!consumer) return
    updateConsumer.mutate(
      { id: consumer.id, data: formData },
      {
        onSuccess: () => {
          toast.success("Consumer updated")
          setEditOpen(false)
        },
        onError: (err) =>
          toast.error(err.detail || "Failed to update consumer"),
      }
    )
  }

  function handleDelete() {
    if (!consumer) return
    deleteConsumer.mutate(consumer.id, {
      onSuccess: () => {
        toast.success("Consumer deleted")
        router.push("/consumers")
      },
      onError: (err) => toast.error(err.detail || "Failed to delete consumer"),
    })
  }

  // ---- Loading / Error ----

  if (isLoading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <p className="text-muted-foreground">Loading consumer...</p>
      </div>
    )
  }

  if (error || !consumer) {
    return (
      <div className="flex h-64 items-center justify-center">
        <p className="text-destructive">
          {error?.detail || "Consumer not found"}
        </p>
      </div>
    )
  }

  const plan = (consumer.metadata?.plan as string) ?? null
  const team = (consumer.metadata?.team as string) ?? null
  const keyCount = keysData?.data?.length ?? 0

  // Transform traffic data for chart
  const usageChartData = (trafficData?.time_series ?? []).map((point) => ({
    day: new Date(point.timestamp).toLocaleDateString([], { month: "short", day: "numeric" }),
    requests: point.requests,
    errors: point.errors,
  }))

  return (
    <div className="space-y-6">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <Link
          href="/consumers"
          className="inline-flex items-center gap-1 hover:text-foreground transition-colors"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Consumers
        </Link>
        <span>/</span>
        <span className="text-foreground">{consumer.name}</span>
      </div>

      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold tracking-tight">
            {consumer.name}
          </h1>
          <Badge variant={consumer.is_active ? "success" : "error"}>
            {consumer.is_active ? "Active" : "Inactive"}
          </Badge>
        </div>
        {canWrite && (
          <div className="flex items-center gap-2">
            <Button variant="outline" size="sm" onClick={() => setEditOpen(true)}>
              <Pencil className="mr-1 h-3.5 w-3.5" />
              Edit
            </Button>
            <Button
              variant="ghost-destructive"
              size="sm"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 className="mr-1 h-3.5 w-3.5" />
              Delete
            </Button>
          </div>
        )}
      </div>

      {/* Info cards row */}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          title="Plan"
          value={plan ? plan.charAt(0).toUpperCase() + plan.slice(1) : "--"}
          icon={Users}
          description="current tier"
        />
        <MetricCard
          title="Team"
          value={team ?? "--"}
          icon={Users}
          description="owning team"
        />
        <MetricCard
          title="Created"
          value={format(new Date(consumer.created_at), "MMM d, yyyy")}
          icon={Calendar}
          description="registration date"
        />
        <MetricCard
          title="API Keys"
          value={keyCount}
          icon={Key}
          description="active and inactive"
        />
      </div>

      {/* API Keys section */}
      <Card>
        <CardContent className="pt-0">
          <KeysTable consumerId={consumerId} />
        </CardContent>
      </Card>

      {/* Usage section -- real data */}
      <Card>
        <CardHeader>
          <CardTitle>Usage (30d)</CardTitle>
          <CardDescription>
            Request volume and errors over the past 30 days
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="mb-4 grid gap-4 sm:grid-cols-3">
            <MetricCard
              title="Total Requests"
              value={trafficLoading ? "..." : (trafficData?.total_requests?.toLocaleString() ?? "--")}
              icon={Zap}
            />
            <MetricCard
              title="Avg Latency"
              value={trafficLoading ? "..." : (trafficData ? `${trafficData.avg_latency_ms}ms` : "--")}
              icon={Clock}
            />
            <MetricCard
              title="Error Rate"
              value={trafficLoading ? "..." : (trafficData ? `${trafficData.error_rate}%` : "--")}
              icon={AlertTriangle}
            />
          </div>
          {trafficLoading ? (
            <div className="animate-pulse rounded-lg bg-muted h-[250px]" />
          ) : usageChartData.length === 0 ? (
            <div className="flex h-[250px] items-center justify-center text-sm text-muted-foreground">
              No usage data available yet. Data appears when this consumer sends requests.
            </div>
          ) : (
            <LineChart
              data={usageChartData}
              dataKeys={["requests", "errors"]}
              xAxisKey="day"
              height={250}
              labels={{ requests: "Requests", errors: "Errors" }}
            />
          )}
        </CardContent>
      </Card>

      {/* Subscriptions section -- placeholder */}
      <Card>
        <CardHeader>
          <CardTitle>Route Subscriptions</CardTitle>
          <CardDescription>
            Routes this consumer is authorized to access
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex h-24 items-center justify-center text-sm text-muted-foreground">
            No route subscriptions yet
          </div>
        </CardContent>
      </Card>

      {/* Edit Dialog */}
      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Edit Consumer</DialogTitle>
            <DialogDescription>Update consumer details.</DialogDescription>
          </DialogHeader>
          <ConsumerForm
            mode="edit"
            defaultValues={consumer}
            onSubmit={handleEdit}
            isLoading={updateConsumer.isPending}
          />
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Dialog */}
      <Dialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete Consumer</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <span className="font-medium text-foreground">
                {consumer.name}
              </span>
              ? This action cannot be undone. All associated API keys will be
              revoked.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDeleteOpen(false)}>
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
