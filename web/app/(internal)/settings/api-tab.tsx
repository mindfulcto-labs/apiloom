"use client"

import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { GatewaySettings } from "@/lib/stores/settings-store"

// ---------------------------------------------------------------------------
// API Settings — form view
// ---------------------------------------------------------------------------

interface ApiTabProps {
  values: GatewaySettings["api"]
  onChange: (values: Partial<GatewaySettings["api"]>) => void
  readOnly?: boolean
}

export function ApiTab({ values, onChange, readOnly }: ApiTabProps) {
  return (
    <div className="space-y-6">
      {/* API Version */}
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="api_version">API Version</Label>
          <Select
            value={values.api_version}
            onValueChange={(v) => v && onChange({ api_version: v })}
            disabled={readOnly}
          >
            <SelectTrigger id="api_version">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="v1">v1</SelectItem>
              <SelectItem value="v2">v2 (Beta)</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <Label htmlFor="metrics_path">Metrics Path</Label>
          <Input
            id="metrics_path"
            value={values.metrics_path}
            onChange={(e) => onChange({ metrics_path: e.target.value })}
            disabled={readOnly}
          />
        </div>
      </div>

      {/* Pagination */}
      <div className="space-y-4 border-t pt-4">
        <h3 className="text-sm font-medium">Pagination</h3>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="pagination_default_limit">Default Page Size</Label>
            <Input
              id="pagination_default_limit"
              type="number"
              value={values.pagination_default_limit}
              onChange={(e) =>
                onChange({
                  pagination_default_limit: Number(e.target.value),
                })
              }
              disabled={readOnly}
              min={1}
              max={values.pagination_max_limit}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="pagination_max_limit">Max Page Size</Label>
            <Input
              id="pagination_max_limit"
              type="number"
              value={values.pagination_max_limit}
              onChange={(e) =>
                onChange({ pagination_max_limit: Number(e.target.value) })
              }
              disabled={readOnly}
              min={1}
            />
          </div>
        </div>
      </div>

      {/* Feature Flags */}
      <div className="space-y-4 border-t pt-4">
        <h3 className="text-sm font-medium">Features</h3>

        <div className="flex items-center justify-between">
          <div>
            <Label>GraphQL Playground</Label>
            <p className="text-sm text-muted-foreground">
              Enable interactive GraphQL explorer
            </p>
          </div>
          <Switch
            checked={values.enable_graphql_playground}
            onCheckedChange={(checked) =>
              onChange({ enable_graphql_playground: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        <div className="flex items-center justify-between">
          <div>
            <Label>Request Logging</Label>
            <p className="text-sm text-muted-foreground">
              Log all API requests for debugging
            </p>
          </div>
          <Switch
            checked={values.enable_request_logging}
            onCheckedChange={(checked) =>
              onChange({ enable_request_logging: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {values.enable_request_logging && (
          <div className="ml-0 rounded-md border p-4">
            <div className="space-y-2">
              <Label htmlFor="log_retention_days">
                Log Retention (days)
              </Label>
              <Input
                id="log_retention_days"
                type="number"
                value={values.log_retention_days}
                onChange={(e) =>
                  onChange({ log_retention_days: Number(e.target.value) })
                }
                disabled={readOnly}
                min={1}
              />
            </div>
          </div>
        )}

        <div className="flex items-center justify-between">
          <div>
            <Label>Metrics Endpoint</Label>
            <p className="text-sm text-muted-foreground">
              Expose Prometheus-compatible metrics
            </p>
          </div>
          <Switch
            checked={values.enable_metrics_endpoint}
            onCheckedChange={(checked) =>
              onChange({ enable_metrics_endpoint: !!checked })
            }
            disabled={readOnly}
          />
        </div>
      </div>
    </div>
  )
}
