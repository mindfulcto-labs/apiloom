"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useCreateAlertRule } from "@/lib/api/obs-hooks"
import { toast } from "sonner"
import type { AlertMetric, AlertCondition, AlertSeverity } from "@/lib/api/obs-types"

// ---------------------------------------------------------------------------
// Label maps
// ---------------------------------------------------------------------------

export const METRIC_LABELS: Record<AlertMetric, string> = {
  rps: "RPS",
  error_rate: "Error Rate",
  p50_latency_ms: "P50 Latency",
  p95_latency_ms: "P95 Latency",
  p99_latency_ms: "P99 Latency",
  llm_cost_usd: "LLM Cost",
}

export const CONDITION_LABELS: Record<AlertCondition, string> = {
  gt: ">",
  lt: "<",
  gte: "≥",
  lte: "≤",
}

const CONDITION_FULL_LABELS: Record<AlertCondition, string> = {
  gt: "Greater than (>)",
  lt: "Less than (<)",
  gte: "Greater than or equal (≥)",
  lte: "Less than or equal (≤)",
}

const WINDOW_OPTIONS: { value: number; label: string }[] = [
  { value: 60, label: "1 minute" },
  { value: 300, label: "5 minutes" },
  { value: 900, label: "15 minutes" },
  { value: 3600, label: "1 hour" },
  { value: 21600, label: "6 hours" },
]

function getThresholdSuffix(metric: AlertMetric | ""): string {
  if (!metric) return ""
  if (metric.includes("latency")) return "ms"
  if (metric === "error_rate") return "%"
  return ""
}

function getThresholdPrefix(metric: AlertMetric | ""): string {
  if (metric === "llm_cost_usd") return "$"
  return ""
}

// ---------------------------------------------------------------------------
// Form state & validation
// ---------------------------------------------------------------------------

interface FormState {
  name: string
  metric: AlertMetric | ""
  condition: AlertCondition
  threshold: string
  window_seconds: number
  severity: AlertSeverity
  notification_channel: string
}

interface FormErrors {
  name?: string
  metric?: string
  threshold?: string
}

function validate(state: FormState): FormErrors {
  const errors: FormErrors = {}
  if (!state.name.trim()) errors.name = "Name is required"
  if (!state.metric) errors.metric = "Metric is required"
  const t = parseFloat(state.threshold)
  if (isNaN(t) || t <= 0) errors.threshold = "Threshold must be a positive number"
  return errors
}

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

interface AlertRuleFormProps {
  onSuccess: () => void
}

export default function AlertRuleForm({ onSuccess }: AlertRuleFormProps) {
  const { mutate: createRule, isPending } = useCreateAlertRule()

  const [form, setForm] = useState<FormState>({
    name: "",
    metric: "",
    condition: "gt",
    threshold: "",
    window_seconds: 300,
    severity: "warning",
    notification_channel: "in_app",
  })
  const [errors, setErrors] = useState<FormErrors>({})

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    const errs = validate(form)
    setErrors(errs)
    if (Object.keys(errs).length > 0) return

    const rawThreshold = parseFloat(form.threshold)
    // For error_rate, convert % display (0-100) to decimal (0.0-1.0)
    const threshold = form.metric === "error_rate" ? rawThreshold / 100 : rawThreshold

    createRule(
      {
        name: form.name,
        metric: form.metric as AlertMetric,
        condition: form.condition,
        threshold,
        window_seconds: form.window_seconds,
        severity: form.severity,
        notification_channel: form.notification_channel,
        enabled: true,
      } as Parameters<typeof createRule>[0],
      {
        onSuccess: () => {
          toast.success("Alert rule created")
          onSuccess()
        },
        onError: () => toast.error("Failed to create alert rule"),
      }
    )
  }

  function set<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }))
    setErrors((prev) => ({ ...prev, [key]: undefined }))
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {/* Name */}
      <div className="space-y-1">
        <Label htmlFor="rule-name">Name</Label>
        <Input
          id="rule-name"
          placeholder="e.g., High P99 Latency"
          value={form.name}
          onChange={(e) => set("name", e.target.value)}
        />
        {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
      </div>

      {/* Metric */}
      <div className="space-y-1">
        <Label>Metric</Label>
        <Select value={form.metric} onValueChange={(v) => set("metric", (v ?? "") as AlertMetric | "")}>
          <SelectTrigger>
            <SelectValue placeholder="Select metric..." />
          </SelectTrigger>
          <SelectContent>
            {(Object.entries(METRIC_LABELS) as [AlertMetric, string][]).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {errors.metric && <p className="text-xs text-destructive">{errors.metric}</p>}
      </div>

      {/* Condition */}
      <div className="space-y-1">
        <Label>Condition</Label>
        <Select
          value={form.condition}
          onValueChange={(v) => set("condition", (v ?? "gt") as AlertCondition)}
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {(Object.entries(CONDITION_FULL_LABELS) as [AlertCondition, string][]).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Threshold */}
      <div className="space-y-1">
        <Label htmlFor="threshold">
          Threshold
          {form.metric && (
            <span className="text-muted-foreground ml-1 text-xs">
              ({getThresholdPrefix(form.metric)}value{getThresholdSuffix(form.metric)})
            </span>
          )}
        </Label>
        <div className="flex items-center gap-1">
          {getThresholdPrefix(form.metric) && (
            <span className="text-sm text-muted-foreground">{getThresholdPrefix(form.metric)}</span>
          )}
          <Input
            id="threshold"
            type="number"
            step="any"
            min="0"
            value={form.threshold}
            onChange={(e) => set("threshold", e.target.value)}
          />
          {getThresholdSuffix(form.metric) && (
            <span className="text-sm text-muted-foreground">{getThresholdSuffix(form.metric)}</span>
          )}
        </div>
        {errors.threshold && <p className="text-xs text-destructive">{errors.threshold}</p>}
      </div>

      {/* Window */}
      <div className="space-y-1">
        <Label>Evaluation Window</Label>
        <Select
          value={String(form.window_seconds)}
          onValueChange={(v) => set("window_seconds", parseInt(v ?? "300", 10))}
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {WINDOW_OPTIONS.map((o) => (
              <SelectItem key={o.value} value={String(o.value)}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Severity */}
      <div className="space-y-1">
        <Label>Severity</Label>
        <Select
          value={form.severity}
          onValueChange={(v) => set("severity", (v ?? "warning") as AlertSeverity)}
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="info">Info</SelectItem>
            <SelectItem value="warning">Warning</SelectItem>
            <SelectItem value="critical">Critical</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Notification channel */}
      <div className="space-y-1">
        <Label>Notification Channel</Label>
        <Select
          value={form.notification_channel}
          onValueChange={(v) => set("notification_channel", v ?? "in_app")}
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="in_app">In-app</SelectItem>
            <SelectItem value="email">Email</SelectItem>
            <SelectItem value="webhook">Webhook</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <Button type="submit" className="w-full" disabled={isPending}>
        {isPending ? "Creating..." : "Create Alert Rule"}
      </Button>
    </form>
  )
}
