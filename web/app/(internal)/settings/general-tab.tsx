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
// General Settings — form view
// ---------------------------------------------------------------------------

interface GeneralTabProps {
  values: GatewaySettings["general"]
  onChange: (values: Partial<GatewaySettings["general"]>) => void
  readOnly?: boolean
}

export function GeneralTab({ values, onChange, readOnly }: GeneralTabProps) {
  return (
    <div className="space-y-6">
      <div className="grid gap-4 sm:grid-cols-2">
        {/* Gateway Name */}
        <div className="space-y-2">
          <Label htmlFor="gateway_name">Gateway Name</Label>
          <Input
            id="gateway_name"
            value={values.gateway_name}
            onChange={(e) => onChange({ gateway_name: e.target.value })}
            disabled={readOnly}
          />
        </div>

        {/* Gateway URL */}
        <div className="space-y-2">
          <Label htmlFor="gateway_url">Gateway URL</Label>
          <Input
            id="gateway_url"
            value={values.gateway_url}
            onChange={(e) => onChange({ gateway_url: e.target.value })}
            disabled={readOnly}
          />
        </div>

        {/* Environment */}
        <div className="space-y-2">
          <Label htmlFor="environment">Environment</Label>
          <Select
            value={values.environment}
            onValueChange={(v) =>
              v && onChange({ environment: v as GatewaySettings["general"]["environment"] })
            }
            disabled={readOnly}
          >
            <SelectTrigger id="environment">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="production">Production</SelectItem>
              <SelectItem value="staging">Staging</SelectItem>
              <SelectItem value="development">Development</SelectItem>
            </SelectContent>
          </Select>
        </div>

        {/* Log Level */}
        <div className="space-y-2">
          <Label htmlFor="log_level">Log Level</Label>
          <Select
            value={values.log_level}
            onValueChange={(v) =>
              v && onChange({ log_level: v as GatewaySettings["general"]["log_level"] })
            }
            disabled={readOnly}
          >
            <SelectTrigger id="log_level">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="debug">Debug</SelectItem>
              <SelectItem value="info">Info</SelectItem>
              <SelectItem value="warn">Warn</SelectItem>
              <SelectItem value="error">Error</SelectItem>
            </SelectContent>
          </Select>
        </div>

        {/* Request Timeout */}
        <div className="space-y-2">
          <Label htmlFor="request_timeout_ms">Request Timeout (ms)</Label>
          <Input
            id="request_timeout_ms"
            type="number"
            value={values.request_timeout_ms}
            onChange={(e) =>
              onChange({ request_timeout_ms: Number(e.target.value) })
            }
            disabled={readOnly}
          />
        </div>

        {/* Max Request Body Size */}
        <div className="space-y-2">
          <Label htmlFor="max_request_body_size">Max Request Body Size</Label>
          <Input
            id="max_request_body_size"
            value={values.max_request_body_size}
            onChange={(e) =>
              onChange({ max_request_body_size: e.target.value })
            }
            disabled={readOnly}
          />
        </div>
      </div>

      <div className="space-y-4 border-t pt-4">
        {/* Enable Compression */}
        <div className="flex items-center justify-between">
          <div>
            <Label>Response Compression</Label>
            <p className="text-sm text-muted-foreground">
              Enable gzip/brotli compression for responses
            </p>
          </div>
          <Switch
            checked={values.enable_compression}
            onCheckedChange={(checked) =>
              onChange({ enable_compression: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {/* Maintenance Mode */}
        <div className="flex items-center justify-between">
          <div>
            <Label>Maintenance Mode</Label>
            <p className="text-sm text-muted-foreground">
              Return 503 to all requests while maintenance is active
            </p>
          </div>
          <Switch
            checked={values.maintenance_mode}
            onCheckedChange={(checked) =>
              onChange({ maintenance_mode: !!checked })
            }
            disabled={readOnly}
          />
        </div>
      </div>
    </div>
  )
}
