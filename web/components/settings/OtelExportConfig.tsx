"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { toast } from "sonner"
import { CheckCircle, XCircle, Loader2 } from "lucide-react"

// ---------------------------------------------------------------------------
// Provider presets
// ---------------------------------------------------------------------------

const PRESETS = [
  {
    name: "New Relic",
    endpoint: "https://otlp.nr-data.net:443",
    headerKey: "api-key",
    headerPlaceholder: "Your New Relic License Key",
    docsUrl: "https://docs.newrelic.com/docs/opentelemetry/",
  },
  {
    name: "Datadog",
    endpoint: "https://api.datadoghq.com/api/intake/otlp/v1/traces",
    headerKey: "DD-API-KEY",
    headerPlaceholder: "Your Datadog API Key",
    docsUrl: "https://docs.datadoghq.com/opentelemetry/",
  },
  {
    name: "Grafana Cloud",
    endpoint: "https://otlp-gateway-prod-us-east-0.grafana.net/otlp",
    headerKey: "Authorization",
    headerPlaceholder: "Basic base64(instance_id:api_token)",
    docsUrl: "https://grafana.com/docs/grafana-cloud/send-data/otlp/",
  },
  {
    name: "Splunk",
    endpoint: "https://ingest.signalfx.com/v2/trace/otlp",
    headerKey: "X-SF-Token",
    headerPlaceholder: "Your Splunk Observability Access Token",
    docsUrl: "https://docs.splunk.com/observability/en/gdi/opentelemetry/",
  },
]

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface OtelConfig {
  enabled: boolean
  endpoint: string
  headers: Record<string, string>
  batch_size: number
  flush_interval_seconds: number
}

interface SelfMonitoringStatus {
  gateway_healthy: boolean
  controlplane_healthy: boolean
  last_checked_at: string
  gateway_latency_ms: number
  controlplane_latency_ms: number
}

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

export function OtelExportConfig() {
  const [config, setConfig] = useState<OtelConfig>({
    enabled: false,
    endpoint: "",
    headers: {},
    batch_size: 512,
    flush_interval_seconds: 5,
  })
  const [selectedPreset, setSelectedPreset] = useState<
    (typeof PRESETS)[0] | null
  >(null)
  const [headerValue, setHeaderValue] = useState("")
  const [saving, setSaving] = useState(false)
  const [selfStatus, setSelfStatus] = useState<SelfMonitoringStatus | null>(
    null
  )

  useEffect(() => {
    fetch("/api/proxy/v1/platform/otel-config")
      .then((r) => r.json())
      .then((data: OtelConfig) => setConfig(data))
      .catch(() => {})

    fetch("/api/proxy/v1/platform/self-monitoring")
      .then((r) => r.json())
      .then((data: SelfMonitoringStatus) => setSelfStatus(data))
      .catch(() => {})
  }, [])

  function applyPreset(preset: (typeof PRESETS)[0]) {
    setSelectedPreset(preset)
    setConfig((c) => ({ ...c, endpoint: preset.endpoint }))
    setHeaderValue("")
  }

  async function save() {
    setSaving(true)
    const body: OtelConfig = {
      ...config,
      headers:
        selectedPreset && headerValue
          ? { [selectedPreset.headerKey]: headerValue }
          : config.headers,
    }
    try {
      const res = await fetch("/api/proxy/v1/platform/otel-config", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      })
      if (!res.ok) {
        const err = await res.json().catch(() => ({ title: "Save failed" }))
        toast.error((err as { title?: string }).title ?? "Save failed")
        return
      }
      toast.success("OTel export configuration saved")
    } catch {
      toast.error("Network error — could not save configuration")
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Self-monitoring status */}
      {selfStatus && (
        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-sm font-medium">
              Platform Self-Monitoring
            </CardTitle>
            <CardDescription>
              Apiloom probes its own components every 30 seconds to detect
              self-degradation.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-2 gap-4">
              <div className="flex items-center gap-2">
                {selfStatus.gateway_healthy ? (
                  <CheckCircle className="h-4 w-4 text-green-500" />
                ) : (
                  <XCircle className="h-4 w-4 text-red-500" />
                )}
                <span className="text-sm">Gateway</span>
                <Badge variant="outline" className="text-xs">
                  {selfStatus.gateway_latency_ms}ms
                </Badge>
              </div>
              <div className="flex items-center gap-2">
                {selfStatus.controlplane_healthy ? (
                  <CheckCircle className="h-4 w-4 text-green-500" />
                ) : (
                  <XCircle className="h-4 w-4 text-red-500" />
                )}
                <span className="text-sm">Control Plane</span>
                <Badge variant="outline" className="text-xs">
                  {selfStatus.controlplane_latency_ms}ms
                </Badge>
              </div>
            </div>
            {selfStatus.last_checked_at && (
              <p className="mt-3 text-xs text-muted-foreground">
                Last checked:{" "}
                {new Date(selfStatus.last_checked_at).toLocaleTimeString()}
              </p>
            )}
          </CardContent>
        </Card>
      )}

      {/* OTel export config */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle>OTel Export</CardTitle>
              <CardDescription>
                Push traces and metrics to your existing observability stack via
                OTLP.
              </CardDescription>
            </div>
            <Switch
              checked={config.enabled}
              onCheckedChange={(v) => setConfig((c) => ({ ...c, enabled: v }))}
            />
          </div>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* Preset buttons */}
          <div>
            <Label className="mb-2 block text-sm font-medium">
              Quick Setup
            </Label>
            <div className="flex flex-wrap gap-2">
              {PRESETS.map((p) => (
                <Button
                  key={p.name}
                  variant={
                    selectedPreset?.name === p.name ? "default" : "outline"
                  }
                  size="sm"
                  onClick={() => applyPreset(p)}
                >
                  {p.name}
                </Button>
              ))}
              <Button
                variant={!selectedPreset ? "default" : "outline"}
                size="sm"
                onClick={() => {
                  setSelectedPreset(null)
                  setHeaderValue("")
                }}
              >
                Custom
              </Button>
            </div>
          </div>

          {/* Endpoint */}
          <div className="space-y-1.5">
            <Label htmlFor="otel-endpoint">OTLP Endpoint</Label>
            <Input
              id="otel-endpoint"
              value={config.endpoint}
              onChange={(e) =>
                setConfig((c) => ({ ...c, endpoint: e.target.value }))
              }
              placeholder="https://otlp.example.com:443"
            />
            <p className="text-xs text-muted-foreground">
              Must be an HTTPS URL. Credentials in headers are transmitted
              securely.
            </p>
          </div>

          {/* Auth header for preset */}
          {selectedPreset && (
            <div className="space-y-1.5">
              <Label htmlFor="otel-auth">{selectedPreset.headerKey}</Label>
              <Input
                id="otel-auth"
                type="password"
                value={headerValue}
                onChange={(e) => setHeaderValue(e.target.value)}
                placeholder={selectedPreset.headerPlaceholder}
              />
              <p className="text-xs text-muted-foreground">
                <a
                  href={selectedPreset.docsUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="underline"
                >
                  Where to find this key in {selectedPreset.name}
                </a>
              </p>
            </div>
          )}

          {/* Advanced settings */}
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1.5">
              <Label htmlFor="otel-batch">Batch Size</Label>
              <Input
                id="otel-batch"
                type="number"
                value={config.batch_size}
                onChange={(e) =>
                  setConfig((c) => ({
                    ...c,
                    batch_size: parseInt(e.target.value) || 512,
                  }))
                }
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="otel-flush">Flush Interval (seconds)</Label>
              <Input
                id="otel-flush"
                type="number"
                value={config.flush_interval_seconds}
                onChange={(e) =>
                  setConfig((c) => ({
                    ...c,
                    flush_interval_seconds: parseInt(e.target.value) || 5,
                  }))
                }
              />
            </div>
          </div>

          <Button
            onClick={save}
            disabled={saving || !config.endpoint}
            className="w-full sm:w-auto"
          >
            {saving && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            Save Configuration
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}
