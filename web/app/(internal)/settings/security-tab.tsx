"use client"

import * as React from "react"
import { Plus, X } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { Badge } from "@/components/ui/badge"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { GatewaySettings } from "@/lib/stores/settings-store"

// ---------------------------------------------------------------------------
// Security Settings — form view
// ---------------------------------------------------------------------------

interface SecurityTabProps {
  values: GatewaySettings["security"]
  onChange: (values: Partial<GatewaySettings["security"]>) => void
  readOnly?: boolean
}

export function SecurityTab({ values, onChange, readOnly }: SecurityTabProps) {
  const [newOrigin, setNewOrigin] = React.useState("")
  const [newIp, setNewIp] = React.useState("")

  function addOrigin() {
    const trimmed = newOrigin.trim()
    if (!trimmed || values.cors_allowed_origins.includes(trimmed)) return
    onChange({ cors_allowed_origins: [...values.cors_allowed_origins, trimmed] })
    setNewOrigin("")
  }

  function removeOrigin(origin: string) {
    onChange({
      cors_allowed_origins: values.cors_allowed_origins.filter(
        (o) => o !== origin
      ),
    })
  }

  function addIp() {
    const trimmed = newIp.trim()
    if (!trimmed || values.ip_allowlist.includes(trimmed)) return
    onChange({ ip_allowlist: [...values.ip_allowlist, trimmed] })
    setNewIp("")
  }

  function removeIp(ip: string) {
    onChange({ ip_allowlist: values.ip_allowlist.filter((i) => i !== ip) })
  }

  return (
    <div className="space-y-6">
      {/* CORS Section */}
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <Label>CORS</Label>
            <p className="text-sm text-muted-foreground">
              Cross-origin resource sharing
            </p>
          </div>
          <Switch
            checked={values.cors_enabled}
            onCheckedChange={(checked) =>
              onChange({ cors_enabled: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {values.cors_enabled && (
          <div className="ml-0 space-y-3 rounded-md border p-4">
            <div className="space-y-2">
              <Label>Allowed Origins</Label>
              <div className="flex flex-wrap gap-1.5">
                {values.cors_allowed_origins.map((origin) => (
                  <Badge
                    key={origin}
                    variant="secondary"
                    className="gap-1 font-mono text-xs"
                  >
                    {origin}
                    {!readOnly && (
                      <button
                        onClick={() => removeOrigin(origin)}
                        className="ml-0.5 rounded-sm hover:bg-muted-foreground/20"
                      >
                        <X className="h-3 w-3" />
                      </button>
                    )}
                  </Badge>
                ))}
              </div>
              {!readOnly && (
                <div className="flex gap-2">
                  <Input
                    placeholder="https://example.com"
                    value={newOrigin}
                    onChange={(e) => setNewOrigin(e.target.value)}
                    onKeyDown={(e) => e.key === "Enter" && addOrigin()}
                    className="flex-1"
                  />
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={addOrigin}
                    disabled={!newOrigin.trim()}
                  >
                    <Plus className="mr-1 h-3 w-3" />
                    Add
                  </Button>
                </div>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Rate Limiting */}
      <div className="space-y-4 border-t pt-4">
        <div className="flex items-center justify-between">
          <div>
            <Label>Rate Limiting</Label>
            <p className="text-sm text-muted-foreground">
              Limit requests per consumer/IP
            </p>
          </div>
          <Switch
            checked={values.rate_limit_enabled}
            onCheckedChange={(checked) =>
              onChange({ rate_limit_enabled: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {values.rate_limit_enabled && (
          <div className="grid gap-4 sm:grid-cols-2 rounded-md border p-4">
            <div className="space-y-2">
              <Label htmlFor="rate_limit_rpm">Requests per Minute</Label>
              <Input
                id="rate_limit_rpm"
                type="number"
                value={values.rate_limit_requests_per_minute}
                onChange={(e) =>
                  onChange({
                    rate_limit_requests_per_minute: Number(e.target.value),
                  })
                }
                disabled={readOnly}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="rate_limit_burst">Burst Size</Label>
              <Input
                id="rate_limit_burst"
                type="number"
                value={values.rate_limit_burst_size}
                onChange={(e) =>
                  onChange({ rate_limit_burst_size: Number(e.target.value) })
                }
                disabled={readOnly}
              />
            </div>
          </div>
        )}
      </div>

      {/* TLS / HSTS */}
      <div className="space-y-4 border-t pt-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="tls_min_version">Minimum TLS Version</Label>
            <Select
              value={values.tls_min_version}
              onValueChange={(v) =>
                v && onChange({
                  tls_min_version: v as GatewaySettings["security"]["tls_min_version"],
                })
              }
              disabled={readOnly}
            >
              <SelectTrigger id="tls_min_version">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="1.2">TLS 1.2</SelectItem>
                <SelectItem value="1.3">TLS 1.3</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="hsts_max_age">HSTS Max Age (seconds)</Label>
            <Input
              id="hsts_max_age"
              type="number"
              value={values.hsts_max_age}
              onChange={(e) =>
                onChange({ hsts_max_age: Number(e.target.value) })
              }
              disabled={readOnly}
            />
          </div>
        </div>

        <div className="flex items-center justify-between">
          <div>
            <Label>HSTS</Label>
            <p className="text-sm text-muted-foreground">
              HTTP Strict Transport Security
            </p>
          </div>
          <Switch
            checked={values.hsts_enabled}
            onCheckedChange={(checked) =>
              onChange({ hsts_enabled: !!checked })
            }
            disabled={readOnly}
          />
        </div>
      </div>

      {/* IP Allowlist */}
      <div className="space-y-4 border-t pt-4">
        <div className="flex items-center justify-between">
          <div>
            <Label>IP Allowlist</Label>
            <p className="text-sm text-muted-foreground">
              Restrict access to specific IP addresses
            </p>
          </div>
          <Switch
            checked={values.ip_allowlist_enabled}
            onCheckedChange={(checked) =>
              onChange({ ip_allowlist_enabled: !!checked })
            }
            disabled={readOnly}
          />
        </div>

        {values.ip_allowlist_enabled && (
          <div className="rounded-md border p-4 space-y-3">
            <div className="flex flex-wrap gap-1.5">
              {values.ip_allowlist.length === 0 && (
                <p className="text-sm text-muted-foreground">
                  No IPs configured. All IPs are currently allowed.
                </p>
              )}
              {values.ip_allowlist.map((ip) => (
                <Badge
                  key={ip}
                  variant="secondary"
                  className="gap-1 font-mono text-xs"
                >
                  {ip}
                  {!readOnly && (
                    <button
                      onClick={() => removeIp(ip)}
                      className="ml-0.5 rounded-sm hover:bg-muted-foreground/20"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  )}
                </Badge>
              ))}
            </div>
            {!readOnly && (
              <div className="flex gap-2">
                <Input
                  placeholder="192.168.1.0/24"
                  value={newIp}
                  onChange={(e) => setNewIp(e.target.value)}
                  onKeyDown={(e) => e.key === "Enter" && addIp()}
                  className="flex-1"
                />
                <Button
                  variant="outline"
                  size="sm"
                  onClick={addIp}
                  disabled={!newIp.trim()}
                >
                  <Plus className="mr-1 h-3 w-3" />
                  Add
                </Button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
