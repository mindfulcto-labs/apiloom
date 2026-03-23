"use client"

import { useState, useCallback } from "react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { formatDistanceToNow } from "date-fns"
import {
  Activity,
  AlertCircle,
  Clock,
  KeyRound,
  RotateCw,
  Copy,
  Check,
  AlertTriangle,
  Loader2,
  TrendingUp,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { LineChart } from "@/components/ui/charts"

// ---------------------------------------------------------------------------
// API types
// ---------------------------------------------------------------------------

interface PortalTopRoute {
  path: string
  calls: number
  errors: number
}

interface PortalUsageSummary {
  period: string
  requests_total: number
  error_count: number
  error_rate_pct: number
  p50_ms: number
  p95_ms: number
  top_routes: PortalTopRoute[]
  api_key_last_used: string
}

interface PortalAPIKey {
  id: string
  last4: string
  created_at: string
  last_used_at?: string
  rate_limit: number
  expires_at?: string
  key?: string // only on rotate
}

// ---------------------------------------------------------------------------
// API calls
// ---------------------------------------------------------------------------

async function fetchUsageSummary(): Promise<PortalUsageSummary> {
  const res = await fetch("/api/v1/portal/consumers/me/usage", {
    credentials: "include",
  })
  if (!res.ok) throw new Error(`Failed to fetch usage: ${res.statusText}`)
  return res.json()
}

async function fetchKeys(): Promise<{ data: PortalAPIKey[] }> {
  const res = await fetch("/api/v1/portal/consumers/me/keys", {
    credentials: "include",
  })
  if (!res.ok) throw new Error(`Failed to fetch keys: ${res.statusText}`)
  return res.json()
}

async function rotateKey(keyId: string): Promise<PortalAPIKey> {
  const res = await fetch(`/api/v1/portal/consumers/me/keys/${keyId}/rotate`, {
    method: "POST",
    credentials: "include",
  })
  if (!res.ok) throw new Error(`Failed to rotate key: ${res.statusText}`)
  return res.json()
}

// ---------------------------------------------------------------------------
// Stat card
// ---------------------------------------------------------------------------

function StatCard({
  title,
  value,
  sub,
  icon: Icon,
  colorClass,
}: {
  title: string
  value: string | number
  sub?: string
  icon: React.ElementType
  colorClass?: string
}) {
  return (
    <Card>
      <CardContent className="flex items-start gap-4 p-5">
        <div className={`rounded-lg p-2 ${colorClass ?? "bg-muted"}`}>
          <Icon className="size-5 text-foreground" />
        </div>
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground truncate">{title}</p>
          <p className="text-2xl font-bold tracking-tight">{value}</p>
          {sub && (
            <p className="text-xs text-muted-foreground mt-0.5">{sub}</p>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// Rotated key display dialog
// ---------------------------------------------------------------------------

function RotatedKeyDialog({
  apiKey,
  onClose,
}: {
  apiKey: PortalAPIKey | null
  onClose: () => void
}) {
  const [copied, setCopied] = useState(false)

  const handleCopy = useCallback(async () => {
    if (!apiKey?.key) return
    await navigator.clipboard.writeText(apiKey.key)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }, [apiKey?.key])

  return (
    <Dialog open={!!apiKey} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>New API Key</DialogTitle>
          <DialogDescription>
            Your key has been rotated. Copy this now — it will not be shown again.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <Input
              readOnly
              value={apiKey?.key ?? ""}
              className="font-mono text-xs"
            />
            <Button size="sm" variant="outline" onClick={handleCopy}>
              {copied ? (
                <Check className="size-4 text-emerald-500" />
              ) : (
                <Copy className="size-4" />
              )}
            </Button>
          </div>
          <div className="flex items-start gap-2 rounded-md border border-destructive/30 bg-destructive/5 p-3">
            <AlertTriangle className="size-4 text-destructive shrink-0 mt-0.5" />
            <p className="text-xs text-destructive">
              This key will not be shown again. Store it securely.
            </p>
          </div>
        </div>
        <DialogFooter>
          <Button onClick={onClose}>Done</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Rotate confirm dialog
// ---------------------------------------------------------------------------

function RotateConfirmDialog({
  open,
  onConfirm,
  onCancel,
  isPending,
}: {
  open: boolean
  onConfirm: () => void
  onCancel: () => void
  isPending?: boolean
}) {
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onCancel()}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Rotate API Key</DialogTitle>
          <DialogDescription>
            The current key will be immediately invalidated. Any services using
            it will need to be updated with the new key.
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={onConfirm} disabled={isPending}>
            {isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              "Rotate Key"
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Dashboard page
// ---------------------------------------------------------------------------

export default function DashboardPage() {
  const queryClient = useQueryClient()
  const [rotateKeyId, setRotateKeyId] = useState<string | null>(null)
  const [rotatedKey, setRotatedKey] = useState<PortalAPIKey | null>(null)

  const {
    data: usage,
    isLoading: usageLoading,
    error: usageError,
  } = useQuery({
    queryKey: ["portal", "usage"],
    queryFn: fetchUsageSummary,
  })

  const {
    data: keysData,
    isLoading: keysLoading,
  } = useQuery({
    queryKey: ["portal", "keys"],
    queryFn: fetchKeys,
  })

  const rotateMutation = useMutation({
    mutationFn: (keyId: string) => rotateKey(keyId),
    onSuccess: (newKey) => {
      setRotateKeyId(null)
      setRotatedKey(newKey)
      queryClient.invalidateQueries({ queryKey: ["portal", "keys"] })
    },
  })

  const keys = keysData?.data ?? []

  // Build last-7-days chart data from top routes as a placeholder.
  // Real daily breakdown requires a separate endpoint (future enhancement).
  const chartData = (usage?.top_routes ?? []).map((r, i) => ({
    route: r.path.length > 20 ? r.path.slice(0, 20) + "…" : r.path,
    calls: r.calls,
    errors: r.errors,
    day: `Day ${i + 1}`,
  }))

  if (usageLoading || keysLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  if (usageError) {
    return (
      <div className="flex flex-col items-center justify-center gap-3 py-24">
        <AlertCircle className="size-8 text-destructive" />
        <p className="text-sm text-muted-foreground">
          Failed to load usage data. Please try again.
        </p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          Dashboard
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Last 7 days — real usage from request traces
        </p>
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          title="Total Requests"
          value={(usage?.requests_total ?? 0).toLocaleString()}
          sub={`Last ${usage?.period ?? "7d"}`}
          icon={Activity}
          colorClass="bg-blue-500/10"
        />
        <StatCard
          title="Error Rate"
          value={`${(usage?.error_rate_pct ?? 0).toFixed(2)}%`}
          sub={`${usage?.error_count ?? 0} errors`}
          icon={AlertTriangle}
          colorClass={
            (usage?.error_rate_pct ?? 0) > 5
              ? "bg-red-500/10"
              : "bg-emerald-500/10"
          }
        />
        <StatCard
          title="P95 Latency"
          value={`${Math.round(usage?.p95_ms ?? 0)}ms`}
          sub={`P50: ${Math.round(usage?.p50_ms ?? 0)}ms`}
          icon={Clock}
          colorClass="bg-amber-500/10"
        />
        <StatCard
          title="Active Keys"
          value={keys.length}
          sub={
            usage?.api_key_last_used
              ? `Last used ${formatDistanceToNow(new Date(usage.api_key_last_used), { addSuffix: true })}`
              : "No recent usage"
          }
          icon={KeyRound}
          colorClass="bg-purple-500/10"
        />
      </div>

      {/* Request volume chart */}
      {chartData.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <TrendingUp className="size-4" />
              Route Breakdown
            </CardTitle>
          </CardHeader>
          <CardContent>
            <LineChart
              data={chartData}
              dataKeys={["calls", "errors"]}
              xAxisKey="route"
              height={200}
              labels={{ calls: "Requests", errors: "Errors" }}
            />
          </CardContent>
        </Card>
      )}

      {/* Route error breakdown table */}
      {(usage?.top_routes ?? []).length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Top Routes by Error Count</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border text-left text-muted-foreground">
                    <th className="pb-2 pr-4 font-medium">Path</th>
                    <th className="pb-2 pr-4 font-medium text-right">Calls</th>
                    <th className="pb-2 pr-4 font-medium text-right">Errors</th>
                    <th className="pb-2 font-medium text-right">Error %</th>
                  </tr>
                </thead>
                <tbody>
                  {usage!.top_routes.slice(0, 5).map((route) => {
                    const errorPct =
                      route.calls > 0
                        ? ((route.errors / route.calls) * 100).toFixed(1)
                        : "0.0"
                    return (
                      <tr key={route.path} className="border-b border-border/50 last:border-0">
                        <td className="py-2 pr-4 font-mono text-xs truncate max-w-[240px]">
                          {route.path}
                        </td>
                        <td className="py-2 pr-4 text-right">
                          {route.calls.toLocaleString()}
                        </td>
                        <td className="py-2 pr-4 text-right text-destructive">
                          {route.errors.toLocaleString()}
                        </td>
                        <td className="py-2 text-right">
                          <Badge
                            variant={
                              parseFloat(errorPct) > 5
                                ? "destructive"
                                : "secondary"
                            }
                            className="text-[10px]"
                          >
                            {errorPct}%
                          </Badge>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>
      )}

      {/* API Keys table */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">API Keys</CardTitle>
        </CardHeader>
        <CardContent>
          {keys.length === 0 ? (
            <div className="flex flex-col items-center gap-3 py-8">
              <KeyRound className="size-8 text-muted-foreground" />
              <p className="text-sm text-muted-foreground">No API keys yet.</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border text-left text-muted-foreground">
                    <th className="pb-2 pr-4 font-medium">Key</th>
                    <th className="pb-2 pr-4 font-medium">Created</th>
                    <th className="pb-2 pr-4 font-medium">Last Used</th>
                    <th className="pb-2 pr-4 font-medium">Rate Limit</th>
                    <th className="pb-2 pr-4 font-medium">Expires</th>
                    <th className="pb-2 font-medium" />
                  </tr>
                </thead>
                <tbody>
                  {keys.map((key) => (
                    <tr
                      key={key.id}
                      className="border-b border-border/50 last:border-0"
                    >
                      <td className="py-2 pr-4">
                        <code className="rounded bg-muted px-1.5 py-0.5 text-xs">
                          ···{key.last4}
                        </code>
                      </td>
                      <td className="py-2 pr-4 text-muted-foreground text-xs">
                        {formatDistanceToNow(new Date(key.created_at), {
                          addSuffix: true,
                        })}
                      </td>
                      <td className="py-2 pr-4 text-muted-foreground text-xs">
                        {key.last_used_at
                          ? formatDistanceToNow(new Date(key.last_used_at), {
                              addSuffix: true,
                            })
                          : "Never"}
                      </td>
                      <td className="py-2 pr-4 text-xs">
                        {key.rate_limit.toLocaleString()} req/day
                      </td>
                      <td className="py-2 pr-4 text-xs text-muted-foreground">
                        {key.expires_at
                          ? formatDistanceToNow(new Date(key.expires_at), {
                              addSuffix: true,
                            })
                          : "Never"}
                      </td>
                      <td className="py-2">
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => setRotateKeyId(key.id)}
                          className="h-7 text-xs gap-1"
                        >
                          <RotateCw className="size-3" />
                          Rotate
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Rotate confirmation dialog */}
      <RotateConfirmDialog
        open={!!rotateKeyId}
        onConfirm={() => {
          if (rotateKeyId) rotateMutation.mutate(rotateKeyId)
        }}
        onCancel={() => setRotateKeyId(null)}
        isPending={rotateMutation.isPending}
      />

      {/* Show new key after rotation */}
      <RotatedKeyDialog
        apiKey={rotatedKey}
        onClose={() => setRotatedKey(null)}
      />
    </div>
  )
}
