"use client"

import * as React from "react"
import { toast } from "sonner"

import type { Route, CreateRouteRequest, UpdateRouteRequest } from "@/lib/api/types"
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

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface RouteFormProps {
  mode: "create" | "edit"
  defaultValues?: Route
  onSubmit: (data: CreateRouteRequest | UpdateRouteRequest) => void
  isLoading?: boolean
}

const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"] as const

// ---------------------------------------------------------------------------
// RouteForm
// ---------------------------------------------------------------------------

function RouteForm({ mode, defaultValues, onSubmit, isLoading }: RouteFormProps) {
  const [name, setName] = React.useState(defaultValues?.name ?? "")
  const [endpoint, setEndpoint] = React.useState(
    typeof defaultValues?.config?.endpoint === "string"
      ? defaultValues.config.endpoint
      : ""
  )
  const [method, setMethod] = React.useState<string>(
    typeof defaultValues?.config?.method === "string"
      ? defaultValues.config.method.toUpperCase()
      : "GET"
  )
  const [backendHosts, setBackendHosts] = React.useState(
    Array.isArray(defaultValues?.config?.backend)
      ? (defaultValues.config.backend as string[]).join("\n")
      : ""
  )
  const [metadataJson, setMetadataJson] = React.useState(
    defaultValues?.metadata ? JSON.stringify(defaultValues.metadata, null, 2) : ""
  )

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()

    // Client-side validation
    if (name.length < 3 || name.length > 100) {
      toast.error("Route name must be between 3 and 100 characters")
      return
    }

    if (!endpoint.trim()) {
      toast.error("Endpoint path is required")
      return
    }

    // Parse backend hosts
    const backends = backendHosts
      .split("\n")
      .map((h) => h.trim())
      .filter(Boolean)

    // Parse metadata
    let metadata: Record<string, unknown> | undefined
    if (metadataJson.trim()) {
      try {
        metadata = JSON.parse(metadataJson)
      } catch {
        toast.error("Metadata must be valid JSON")
        return
      }
    }

    const config: Record<string, unknown> = {
      endpoint: endpoint.trim(),
      method: method,
      backend: backends,
    }

    const payload: CreateRouteRequest | UpdateRouteRequest = {
      name: name.trim(),
      config,
      ...(metadata && { metadata }),
    }

    onSubmit(payload)
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {/* Name */}
      <div className="space-y-2">
        <Label htmlFor="route-name">Name</Label>
        <Input
          id="route-name"
          placeholder="my-api-route"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
          minLength={3}
          maxLength={100}
        />
        <p className="text-xs text-muted-foreground">
          3-100 characters. Used as a unique identifier.
        </p>
      </div>

      {/* Endpoint Path */}
      <div className="space-y-2">
        <Label htmlFor="route-endpoint">Endpoint Path</Label>
        <Input
          id="route-endpoint"
          placeholder="/api/v1/users"
          value={endpoint}
          onChange={(e) => setEndpoint(e.target.value)}
          required
        />
      </div>

      {/* HTTP Method */}
      <div className="space-y-2">
        <Label>HTTP Method</Label>
        <Select value={method} onValueChange={(v) => { if (v) setMethod(v) }}>
          <SelectTrigger className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {HTTP_METHODS.map((m) => (
              <SelectItem key={m} value={m}>
                {m}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Backend Hosts */}
      <div className="space-y-2">
        <Label htmlFor="route-backends">Backend Hosts</Label>
        <textarea
          id="route-backends"
          className="flex min-h-[80px] w-full rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm transition-colors placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-input/30"
          placeholder={"https://backend-1.example.com\nhttps://backend-2.example.com"}
          value={backendHosts}
          onChange={(e) => setBackendHosts(e.target.value)}
        />
        <p className="text-xs text-muted-foreground">
          One host per line. Multiple hosts enable load balancing.
        </p>
      </div>

      {/* Metadata JSON */}
      <div className="space-y-2">
        <Label htmlFor="route-metadata">
          Metadata <span className="text-muted-foreground">(optional)</span>
        </Label>
        <textarea
          id="route-metadata"
          className="flex min-h-[60px] w-full rounded-lg border border-input bg-transparent px-2.5 py-2 font-mono text-xs transition-colors placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-input/30"
          placeholder='{"team": "platform", "env": "production"}'
          value={metadataJson}
          onChange={(e) => setMetadataJson(e.target.value)}
        />
      </div>

      {/* Submit */}
      <Button type="submit" disabled={isLoading} className="w-full">
        {isLoading
          ? mode === "create"
            ? "Creating..."
            : "Saving..."
          : mode === "create"
            ? "Create Route"
            : "Save Changes"}
      </Button>
    </form>
  )
}

export { RouteForm }
