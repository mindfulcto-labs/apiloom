"use client"

import { useState } from "react"
import { formatDistanceToNow } from "date-fns"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Bell, MoreHorizontal, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"

import { useAlertRules, useDeleteAlertRule } from "@/lib/api/obs-hooks"
import type { AlertRule, AlertMetric, AlertCondition, AlertSeverity } from "@/lib/api/obs-types"
import AlertRuleForm, { METRIC_LABELS, CONDITION_LABELS } from "./alert-rule-form"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatThreshold(metric: AlertMetric, value: number): string {
  if (metric === "error_rate") return `${(value * 100).toFixed(1)}%`
  if (metric.includes("latency")) return `${value}ms`
  if (metric === "llm_cost_usd") return `$${value.toFixed(2)}`
  return String(value)
}

function formatWindow(seconds: number): string {
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  if (seconds < 86400) return `${Math.round(seconds / 3600)}h`
  return `${Math.round(seconds / 86400)}d`
}

// ---------------------------------------------------------------------------
// Severity badge
// ---------------------------------------------------------------------------

function SeverityBadge({ severity }: { severity: AlertSeverity }) {
  if (severity === "critical") {
    return <Badge variant="destructive">Critical</Badge>
  }
  if (severity === "warning") {
    return (
      <Badge variant="outline" className="text-amber-500 border-amber-500">
        Warning
      </Badge>
    )
  }
  return (
    <Badge variant="outline" className="text-blue-500 border-blue-500">
      Info
    </Badge>
  )
}

// ---------------------------------------------------------------------------
// Status badge
// ---------------------------------------------------------------------------

function StatusBadge({ rule }: { rule: AlertRule }) {
  if (!rule.state) {
    return <Badge variant="secondary">Unknown</Badge>
  }
  if (rule.state.firing) {
    return (
      <div className="flex flex-col gap-0.5">
        <Badge variant="destructive">Firing</Badge>
        {rule.state.last_value != null && (
          <span className="text-[10px] text-muted-foreground font-mono">
            {formatThreshold(rule.metric, rule.state.last_value)}
          </span>
        )}
      </div>
    )
  }
  return (
    <Badge variant="outline" className="text-green-500 border-green-500">
      OK
    </Badge>
  )
}

// ---------------------------------------------------------------------------
// Firing alert card
// ---------------------------------------------------------------------------

function FiringAlertCard({ rule }: { rule: AlertRule }) {
  const firedAt = rule.state?.fired_at
  return (
    <div className="flex items-start justify-between rounded-lg border border-destructive/30 bg-destructive/5 p-3">
      <div className="space-y-0.5">
        <div className="flex items-center gap-2">
          <Bell className="h-3.5 w-3.5 text-destructive" />
          <span className="text-sm font-medium">{rule.name}</span>
          <SeverityBadge severity={rule.severity} />
        </div>
        <p className="text-xs text-muted-foreground">
          {METRIC_LABELS[rule.metric]} {CONDITION_LABELS[rule.condition]}{" "}
          {formatThreshold(rule.metric, rule.threshold)}
          {rule.state?.last_value != null && (
            <>
              {" "}
              &mdash; current:{" "}
              <span className="font-mono">
                {formatThreshold(rule.metric, rule.state.last_value)}
              </span>
            </>
          )}
        </p>
        {firedAt && (
          <p className="text-xs text-destructive">
            Firing for {formatDistanceToNow(new Date(firedAt))}
          </p>
        )}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Skeleton rows
// ---------------------------------------------------------------------------

function SkeletonRows() {
  return (
    <>
      {Array.from({ length: 5 }).map((_, i) => (
        <TableRow key={i}>
          <TableCell><div className="h-4 w-32 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-24 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-20 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-4 w-12 animate-pulse rounded bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-16 animate-pulse rounded-full bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-16 animate-pulse rounded-full bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-10 animate-pulse rounded-full bg-muted" /></TableCell>
          <TableCell><div className="h-5 w-5 animate-pulse rounded bg-muted" /></TableCell>
        </TableRow>
      ))}
    </>
  )
}

// ---------------------------------------------------------------------------
// Main page
// ---------------------------------------------------------------------------

const API_PROXY = "/api/proxy"

export default function AlertsPage() {
  const [sheetOpen, setSheetOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<AlertRule | null>(null)
  const [severityFilter, setSeverityFilter] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [search, setSearch] = useState("")

  const { data, isLoading } = useAlertRules()
  const { mutate: deleteRule } = useDeleteAlertRule()
  const queryClient = useQueryClient()

  // Patch enabled/disabled
  const { mutate: patchRule } = useMutation({
    mutationFn: async ({ id, update }: { id: string; update: Partial<AlertRule> }) => {
      const res = await fetch(`${API_PROXY}/obs/alerts/${id}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
      })
      if (!res.ok) throw new Error("Failed to update")
      return res.json()
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["obs", "alerts"] })
      toast.success("Alert rule updated")
    },
    onError: () => toast.error("Failed to update alert rule"),
  })

  const rules = data?.data ?? []

  // Filter
  const filtered = rules.filter((r) => {
    if (severityFilter && r.severity !== severityFilter) return false
    if (statusFilter === "firing" && !r.state?.firing) return false
    if (statusFilter === "ok" && r.state?.firing !== false) return false
    if (search && !r.name.toLowerCase().includes(search.toLowerCase())) return false
    return true
  })

  const firingRules = rules.filter((r) => r.state?.firing)

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Alert Rules</h1>
          <p className="text-sm text-muted-foreground mt-1">
            Threshold-based alerts on gateway and AI metrics
          </p>
        </div>
        <Button onClick={() => setSheetOpen(true)} size="sm">
          <Plus className="mr-2 h-4 w-4" />
          New Rule
        </Button>
      </div>

      {/* Firing alerts section */}
      {firingRules.length > 0 && (
        <div className="space-y-2">
          <h2 className="text-sm font-semibold text-destructive">
            Firing Now ({firingRules.length})
          </h2>
          <div className="space-y-2">
            {firingRules.map((rule) => (
              <FiringAlertCard key={rule.id} rule={rule} />
            ))}
          </div>
        </div>
      )}

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-3">
        <Select value={severityFilter} onValueChange={(v) => setSeverityFilter(v ?? "")}>
          <SelectTrigger className="w-[140px]">
            <SelectValue placeholder="All severities" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All</SelectItem>
            <SelectItem value="info">Info</SelectItem>
            <SelectItem value="warning">Warning</SelectItem>
            <SelectItem value="critical">Critical</SelectItem>
          </SelectContent>
        </Select>

        <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v ?? "")}>
          <SelectTrigger className="w-[130px]">
            <SelectValue placeholder="All statuses" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All</SelectItem>
            <SelectItem value="firing">Firing</SelectItem>
            <SelectItem value="ok">OK</SelectItem>
          </SelectContent>
        </Select>

        <Input
          placeholder="Search rules..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-xs"
        />
      </div>

      {/* Table */}
      <div className="rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Metric</TableHead>
              <TableHead>Condition</TableHead>
              <TableHead>Window</TableHead>
              <TableHead>Severity</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Enabled</TableHead>
              <TableHead />
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <SkeletonRows />
            ) : filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={8} className="py-12 text-center text-sm text-muted-foreground">
                  {rules.length === 0
                    ? "No alert rules yet. Create a rule to get notified when metrics exceed thresholds."
                    : "No rules match the current filters."}
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((rule) => (
                <TableRow key={rule.id}>
                  <TableCell className="font-medium">{rule.name}</TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {METRIC_LABELS[rule.metric]}
                  </TableCell>
                  <TableCell className="font-mono text-sm">
                    {CONDITION_LABELS[rule.condition]} {formatThreshold(rule.metric, rule.threshold)}
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {formatWindow(rule.window_seconds)}
                  </TableCell>
                  <TableCell>
                    <SeverityBadge severity={rule.severity} />
                  </TableCell>
                  <TableCell>
                    <StatusBadge rule={rule} />
                  </TableCell>
                  <TableCell>
                    <Switch
                      checked={rule.enabled}
                      onCheckedChange={(checked) =>
                        patchRule({ id: rule.id, update: { enabled: checked } })
                      }
                    />
                  </TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger render={
                        <Button variant="ghost" size="icon" className="h-7 w-7">
                          <MoreHorizontal className="h-4 w-4" />
                        </Button>
                      } />
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem
                          className="text-destructive focus:text-destructive"
                          onClick={() => setDeleteTarget(rule)}
                        >
                          <Trash2 className="mr-2 h-4 w-4" />
                          Delete
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Create rule sheet */}
      <Sheet open={sheetOpen} onOpenChange={setSheetOpen}>
        <SheetContent side="right" className="sm:max-w-md w-full overflow-y-auto">
          <SheetHeader>
            <SheetTitle>New Alert Rule</SheetTitle>
            <SheetDescription>
              Configure a threshold-based alert on any gateway metric
            </SheetDescription>
          </SheetHeader>
          <div className="px-4 pb-6 pt-2">
            <AlertRuleForm onSuccess={() => setSheetOpen(false)} />
          </div>
        </SheetContent>
      </Sheet>

      {/* Delete confirmation */}
      <Dialog open={!!deleteTarget} onOpenChange={(open) => { if (!open) setDeleteTarget(null) }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete alert rule?</DialogTitle>
            <DialogDescription>
              This will permanently delete &ldquo;{deleteTarget?.name}&rdquo;. This cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteTarget(null)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={() => {
                if (deleteTarget) {
                  deleteRule(deleteTarget.id, {
                    onSuccess: () => {
                      toast.success("Alert rule deleted")
                      setDeleteTarget(null)
                    },
                    onError: () => toast.error("Failed to delete alert rule"),
                  })
                }
              }}
            >
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
