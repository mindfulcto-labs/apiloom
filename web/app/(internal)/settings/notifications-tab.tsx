"use client"

import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import type { GatewaySettings } from "@/lib/stores/settings-store"

// ---------------------------------------------------------------------------
// Notifications Settings — form view
// ---------------------------------------------------------------------------

interface NotificationsTabProps {
  values: GatewaySettings["notifications"]
  onChange: (values: Partial<GatewaySettings["notifications"]>) => void
  readOnly?: boolean
}

export function NotificationsTab({
  values,
  onChange,
  readOnly,
}: NotificationsTabProps) {
  return (
    <div className="space-y-6">
      {/* Email Alerts */}
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <Label>Email Alerts</Label>
            <p className="text-sm text-muted-foreground">
              Receive alerts via email
            </p>
          </div>
          <Switch
            checked={values.email_alerts_enabled}
            onCheckedChange={(checked) =>
              onChange({ email_alerts_enabled: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {values.email_alerts_enabled && (
          <div className="rounded-md border p-4 space-y-4">
            <div className="space-y-2">
              <Label htmlFor="alert_email">Alert Email Address</Label>
              <Input
                id="alert_email"
                type="email"
                value={values.alert_email}
                onChange={(e) => onChange({ alert_email: e.target.value })}
                disabled={readOnly}
              />
            </div>
          </div>
        )}
      </div>

      {/* Webhook */}
      <div className="space-y-4 border-t pt-4">
        <div className="space-y-2">
          <Label htmlFor="webhook_url">Webhook URL</Label>
          <p className="text-sm text-muted-foreground">
            POST alerts to this URL (Slack, PagerDuty, etc.)
          </p>
          <Input
            id="webhook_url"
            value={values.webhook_url}
            onChange={(e) => onChange({ webhook_url: e.target.value })}
            placeholder="https://hooks.slack.com/services/..."
            disabled={readOnly}
          />
        </div>
      </div>

      {/* Alert Conditions */}
      <div className="space-y-4 border-t pt-4">
        <h3 className="text-sm font-medium">Alert Conditions</h3>

        {/* Error Rate */}
        <div className="flex items-center justify-between">
          <div>
            <Label>High Error Rate</Label>
            <p className="text-sm text-muted-foreground">
              Alert when error rate exceeds threshold
            </p>
          </div>
          <Switch
            checked={values.alert_on_error_rate}
            onCheckedChange={(checked) =>
              onChange({ alert_on_error_rate: !!checked })
            }
            disabled={readOnly}
          />
        </div>
        {values.alert_on_error_rate && (
          <div className="ml-0 rounded-md border p-4">
            <div className="space-y-2">
              <Label htmlFor="error_rate_threshold">
                Error Rate Threshold (%)
              </Label>
              <Input
                id="error_rate_threshold"
                type="number"
                value={values.error_rate_threshold}
                onChange={(e) =>
                  onChange({ error_rate_threshold: Number(e.target.value) })
                }
                disabled={readOnly}
                min={0}
                max={100}
              />
            </div>
          </div>
        )}

        {/* High Latency */}
        <div className="flex items-center justify-between">
          <div>
            <Label>High Latency</Label>
            <p className="text-sm text-muted-foreground">
              Alert when p99 latency exceeds threshold
            </p>
          </div>
          <Switch
            checked={values.alert_on_high_latency}
            onCheckedChange={(checked) =>
              onChange({ alert_on_high_latency: !!checked })
            }
            disabled={readOnly}
          />
        </div>
        {values.alert_on_high_latency && (
          <div className="ml-0 rounded-md border p-4">
            <div className="space-y-2">
              <Label htmlFor="latency_threshold_ms">
                Latency Threshold (ms)
              </Label>
              <Input
                id="latency_threshold_ms"
                type="number"
                value={values.latency_threshold_ms}
                onChange={(e) =>
                  onChange({ latency_threshold_ms: Number(e.target.value) })
                }
                disabled={readOnly}
              />
            </div>
          </div>
        )}

        {/* Downtime */}
        <div className="flex items-center justify-between">
          <div>
            <Label>Downtime Detection</Label>
            <p className="text-sm text-muted-foreground">
              Alert when gateway becomes unreachable
            </p>
          </div>
          <Switch
            checked={values.alert_on_downtime}
            onCheckedChange={(checked) =>
              onChange({ alert_on_downtime: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {/* Daily Digest */}
        <div className="flex items-center justify-between">
          <div>
            <Label>Daily Digest</Label>
            <p className="text-sm text-muted-foreground">
              Receive a daily summary of gateway activity
            </p>
          </div>
          <Switch
            checked={values.daily_digest}
            onCheckedChange={(checked) =>
              onChange({ daily_digest: !!checked })
            }
            disabled={readOnly}
          />
        </div>
      </div>
    </div>
  )
}
