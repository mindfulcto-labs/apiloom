"use client"

import * as React from "react"
import {
  ChevronUp,
  ChevronDown,
  Settings2,
  Puzzle,
} from "lucide-react"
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
import { Switch } from "@/components/ui/switch"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import { cn } from "@/lib/utils"
import { PluginConfigDialog, type Plugin } from "./plugin-config-dialog"

// ---------------------------------------------------------------------------
// Default plugin data
// TODO: Connect to real plugin management endpoint
// ---------------------------------------------------------------------------

const DEFAULT_PLUGINS: Plugin[] = [
  {
    id: "plugin-auth",
    name: "auth",
    display_name: "Auth",
    description: "JWT and API key validation for incoming requests. Supports JWKS auto-discovery, token rotation, and multi-provider verification.",
    enabled: true,
    priority: 1,
    config: {
      jwt: {
        issuer: "https://auth.flexgateway.io",
        audience: "flexgateway",
        jwks_url: "https://auth.flexgateway.io/.well-known/jwks.json",
        jwks_cache_ttl: "1h",
      },
      api_key: {
        header: "X-API-Key",
        enabled: true,
      },
    },
  },
  {
    id: "plugin-rate-limit",
    name: "rate-limit",
    display_name: "Rate Limit",
    description: "Sliding window rate limiting per consumer, IP, or route. Configurable burst allowance and response headers.",
    enabled: true,
    priority: 2,
    config: {
      strategy: "sliding_window",
      default_limit: 100,
      default_window: "1m",
      burst_multiplier: 1.5,
      response_headers: true,
      redis_prefix: "rl:",
    },
  },
  {
    id: "plugin-ai-proxy",
    name: "ai-proxy",
    display_name: "AI Proxy",
    description: "LLM routing with load balancing, token counting, and budget enforcement. Supports OpenAI, Anthropic, and custom providers.",
    enabled: true,
    priority: 3,
    config: {
      providers: ["openai", "anthropic"],
      load_balancing: "weighted_round_robin",
      token_counting: true,
      budget_enforcement: "hard",
      timeout_ms: 30000,
      retry: { max_attempts: 2, backoff_ms: 500 },
    },
  },
  {
    id: "plugin-cors",
    name: "cors",
    display_name: "CORS",
    description: "Cross-origin resource sharing configuration. Manages allowed origins, methods, headers, and preflight caching.",
    enabled: false,
    priority: 4,
    config: {
      allowed_origins: ["*"],
      allowed_methods: ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"],
      allowed_headers: ["Authorization", "Content-Type", "X-Request-ID"],
      expose_headers: ["X-RateLimit-Remaining", "X-Response-Time"],
      max_age: 86400,
      allow_credentials: false,
    },
  },
  {
    id: "plugin-transform",
    name: "transform",
    display_name: "Transform",
    description: "Request and response transformation middleware. Modify headers, rewrite paths, inject metadata, and shape response bodies.",
    enabled: false,
    priority: 5,
    config: {
      request: {
        add_headers: { "X-Gateway-Version": "1.0" },
        remove_headers: [],
        path_rewrite: {},
      },
      response: {
        add_headers: { "X-Powered-By": "FlexGateway" },
        remove_headers: ["Server"],
      },
    },
  },
  {
    id: "plugin-circuit-breaker",
    name: "circuit-breaker",
    display_name: "Circuit Breaker",
    description: "Automatic circuit breaking for failing backends. Monitors error rates and opens the circuit to prevent cascade failures.",
    enabled: true,
    priority: 6,
    config: {
      error_threshold: 50,
      error_window: "30s",
      open_duration: "60s",
      half_open_max_requests: 5,
      monitored_status_codes: [500, 502, 503, 504],
    },
  },
]

// ---------------------------------------------------------------------------
// Plugins Page
// ---------------------------------------------------------------------------

export default function PluginsPage() {
  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "plugins:write") : false

  const [plugins, setPlugins] = React.useState<Plugin[]>(DEFAULT_PLUGINS)
  const [configPlugin, setConfigPlugin] = React.useState<Plugin | null>(null)

  // Sort by priority (ascending)
  const sortedPlugins = React.useMemo(
    () => [...plugins].sort((a, b) => a.priority - b.priority),
    [plugins]
  )

  function handleToggle(pluginId: string) {
    setPlugins((prev) =>
      prev.map((p) => {
        if (p.id !== pluginId) return p
        const updated = { ...p, enabled: !p.enabled }
        toast.success(`${p.display_name} ${updated.enabled ? "enabled" : "disabled"}`)
        return updated
      })
    )
  }

  function handleMovePriority(pluginId: string, direction: "up" | "down") {
    setPlugins((prev) => {
      const sorted = [...prev].sort((a, b) => a.priority - b.priority)
      const idx = sorted.findIndex((p) => p.id === pluginId)
      if (idx < 0) return prev

      const swapIdx = direction === "up" ? idx - 1 : idx + 1
      if (swapIdx < 0 || swapIdx >= sorted.length) return prev

      // Swap priorities
      const updated = sorted.map((p) => ({ ...p }))
      const tempPriority = updated[idx].priority
      updated[idx].priority = updated[swapIdx].priority
      updated[swapIdx].priority = tempPriority

      return updated
    })
  }

  function handleSaveConfig(pluginId: string, config: Record<string, unknown>) {
    setPlugins((prev) =>
      prev.map((p) => (p.id === pluginId ? { ...p, config } : p))
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Plugins</h1>
        <p className="text-muted-foreground">
          Manage gateway middleware plugins
        </p>
      </div>

      {/* Plugin cards */}
      <div className="space-y-3">
        {sortedPlugins.map((plugin, idx) => (
          <Card
            key={plugin.id}
            className={cn(
              "transition-colors",
              !plugin.enabled && "opacity-60"
            )}
          >
            <CardHeader className="pb-3">
              <div className="flex items-start gap-3">
                {/* Icon */}
                <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-muted">
                  <Puzzle className="h-5 w-5 text-muted-foreground" />
                </div>

                {/* Title + description */}
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <CardTitle className="text-base">
                      {plugin.display_name}
                    </CardTitle>
                    <Badge variant="outline" className="text-[10px]">
                      Priority {plugin.priority}
                    </Badge>
                    {plugin.enabled ? (
                      <Badge variant="success" className="text-[10px]">Active</Badge>
                    ) : (
                      <Badge variant="secondary" className="text-[10px]">Inactive</Badge>
                    )}
                  </div>
                  <CardDescription className="mt-1 line-clamp-2">
                    {plugin.description}
                  </CardDescription>
                </div>

                {/* Controls */}
                <div className="flex items-center gap-2 shrink-0">
                  {/* Priority reorder */}
                  {canWrite && (
                    <div className="flex flex-col">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        disabled={idx === 0}
                        onClick={() => handleMovePriority(plugin.id, "up")}
                        title="Move up"
                      >
                        <ChevronUp className="h-3.5 w-3.5" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        disabled={idx === sortedPlugins.length - 1}
                        onClick={() => handleMovePriority(plugin.id, "down")}
                        title="Move down"
                      >
                        <ChevronDown className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  )}

                  {/* Configure */}
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setConfigPlugin(plugin)}
                  >
                    <Settings2 className="mr-1.5 h-3.5 w-3.5" />
                    Configure
                  </Button>

                  {/* Enable/disable toggle */}
                  <Switch
                    checked={plugin.enabled}
                    onCheckedChange={() => canWrite && handleToggle(plugin.id)}
                    disabled={!canWrite}
                  />
                </div>
              </div>
            </CardHeader>
          </Card>
        ))}
      </div>

      {/* Config dialog */}
      <PluginConfigDialog
        plugin={configPlugin}
        open={configPlugin !== null}
        onOpenChange={(open) => {
          if (!open) setConfigPlugin(null)
        }}
        onSave={handleSaveConfig}
        canWrite={canWrite}
      />
    </div>
  )
}
