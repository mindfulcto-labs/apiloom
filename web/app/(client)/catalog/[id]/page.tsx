"use client"

import { use, useMemo, useState } from "react"
import Link from "next/link"
import dynamic from "next/dynamic"
import { ArrowLeft, KeyRound, Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { useAuthStore } from "@/lib/stores/auth-store"
import { MOCK_PUBLISHED_APIS, useClientStore } from "@/lib/api/mock-catalog"
import { cn } from "@/lib/utils"
import { SDKViewer } from "@/components/client/sdk-viewer"
import { GettingStartedGuide } from "@/components/client/getting-started-guide"

// Scalar requires browser APIs -- load with SSR disabled
const ScalarDocs = dynamic(
  () =>
    import("@scalar/api-reference-react").then((mod) => mod.ApiReferenceReact),
  {
    ssr: false,
    loading: () => (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-5 animate-spin text-muted-foreground mr-2" />
        <p className="text-sm text-muted-foreground">Loading API docs...</p>
      </div>
    ),
  }
)

// ---------------------------------------------------------------------------
// API Playground — interactive try-it-out
// ---------------------------------------------------------------------------

function PlaygroundSection({ baseUrl, apiKey }: { baseUrl: string; apiKey: string }) {
  const [method, setMethod] = useState("GET")
  const [path, setPath] = useState("/resource")
  const [response, setResponse] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  function handleSend() {
    setLoading(true)
    // Simulate API response
    setTimeout(() => {
      const mockResponses: Record<string, unknown> = {
        GET: {
          data: [
            { id: "usr_001", name: "John Doe", email: "john@example.com", status: "active" },
            { id: "usr_002", name: "Jane Smith", email: "jane@example.com", status: "active" },
          ],
          pagination: { page: 1, per_page: 20, total: 47, has_more: true },
        },
        POST: {
          id: "usr_048",
          name: "New User",
          email: "new@example.com",
          status: "active",
          created_at: new Date().toISOString(),
        },
        PUT: { id: "usr_001", name: "Updated User", status: "active", updated_at: new Date().toISOString() },
        DELETE: { message: "Resource deleted", id: "usr_001" },
      }
      setResponse(JSON.stringify(mockResponses[method] ?? mockResponses["GET"], null, 2))
      setLoading(false)
    }, 600)
  }

  return (
    <div className="space-y-3">
      <div className="flex gap-2">
        <select
          value={method}
          onChange={(e) => setMethod(e.target.value)}
          className="rounded-md border border-border bg-background px-3 py-1.5 text-sm font-mono font-medium"
        >
          <option value="GET">GET</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="DELETE">DELETE</option>
        </select>
        <div className="flex-1 flex items-center rounded-md border border-border bg-muted/30 px-3">
          <span className="text-xs text-muted-foreground font-mono">{baseUrl}</span>
          <input
            type="text"
            value={path}
            onChange={(e) => setPath(e.target.value)}
            className="flex-1 bg-transparent px-1 py-1.5 text-sm font-mono outline-none"
          />
        </div>
        <Button onClick={handleSend} disabled={loading} size="sm">
          {loading ? <Loader2 className="size-4 animate-spin" /> : "Send"}
        </Button>
      </div>
      <div className="flex items-center gap-2 text-xs text-muted-foreground">
        <span className="font-mono bg-muted px-2 py-0.5 rounded">Authorization: Bearer {apiKey || "YOUR_KEY"}</span>
      </div>
      {response && (
        <div className="relative">
          <Badge variant="outline" className="absolute right-2 top-2 text-[10px] bg-emerald-500/10 text-emerald-400 border-emerald-500/20">
            200 OK
          </Badge>
          <pre className="rounded-md bg-zinc-950 p-4 overflow-x-auto max-h-64">
            <code className="text-xs font-mono text-zinc-300">{response}</code>
          </pre>
        </div>
      )}
    </div>
  )
}

type Tab = "overview" | "docs" | "sdk" | "getting-started"

export default function APIDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = use(params)
  const [activeTab, setActiveTab] = useState<Tab>("overview")
  const [justSubscribed, setJustSubscribed] = useState(false)
  const user = useAuthStore((s) => s.user)

  const isSubscribed = useClientStore((s) => s.isSubscribed(id))
  const subscribe = useClientStore((s) => s.subscribe)
  const unsubscribe = useClientStore((s) => s.unsubscribe)
  const clientKeys = useClientStore((s) => s.clientKeys)

  const api = useMemo(
    () => MOCK_PUBLISHED_APIS.find((a) => a.id === id),
    [id]
  )

  if (!api) {
    return (
      <div className="space-y-4">
        <Link
          href="/catalog"
          className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" />
          Back to Catalog
        </Link>
        <p className="text-muted-foreground">API not found.</p>
      </div>
    )
  }

  // Find user's first active test key for Scalar pre-fill
  const activeTestKey = clientKeys.find(
    (k) => k.type === "test" && k.is_active
  )
  const testApiKey = activeTestKey?.key_prefix ?? (user ? `mock_test_key_${user.id}` : "")

  const healthColor =
    api.health_score > 90
      ? "text-emerald-500"
      : api.health_score > 70
        ? "text-amber-500"
        : "text-red-500"

  function handleSubscribe() {
    const consumerId = user?.id ?? "anonymous"
    subscribe(api!.id, consumerId)
    setJustSubscribed(true)
  }

  function handleUnsubscribe() {
    unsubscribe(api!.id)
    setJustSubscribed(false)
  }

  return (
    <div className="space-y-6">
      {/* Back link */}
      <Link
        href="/catalog"
        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-4" />
        Back to Catalog
      </Link>

      {/* API header */}
      <div className="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-heading font-bold text-foreground">
              {api.name}
            </h1>
            <Badge variant="outline">v{api.version}</Badge>
            <Badge variant="secondary">{api.category}</Badge>
            <span className={cn("text-sm font-medium", healthColor)}>
              {api.health_score}% healthy
            </span>
          </div>
          <p className="text-sm text-muted-foreground max-w-2xl">
            {api.description}
          </p>
        </div>
        <div className="shrink-0 flex items-center gap-2">
          {isSubscribed ? (
            <>
              <Badge className="bg-emerald-500/10 text-emerald-500 border-emerald-500/30 text-sm px-3 py-1">
                Subscribed
              </Badge>
              <Button
                variant="outline"
                size="sm"
                onClick={handleUnsubscribe}
              >
                Unsubscribe
              </Button>
            </>
          ) : (
            <Button onClick={handleSubscribe}>Subscribe to Free Tier</Button>
          )}
        </div>
      </div>

      {/* Post-subscribe prompt */}
      {justSubscribed && isSubscribed && (
        <Card className="border-emerald-500/30 bg-emerald-500/5">
          <CardContent className="flex items-center gap-3 py-3">
            <KeyRound className="size-5 text-emerald-500 shrink-0" />
            <p className="text-sm text-foreground">
              Subscribed! Generate a test API key to start making requests.
            </p>
            <Link href="/keys">
              <Button size="sm" variant="default">
                Generate Key
              </Button>
            </Link>
          </CardContent>
        </Card>
      )}

      {/* Tab bar */}
      <div className="flex border-b border-border">
        {(
          [
            { key: "overview", label: "Overview" },
            { key: "docs", label: "Documentation" },
            { key: "sdk", label: "SDK" },
            { key: "getting-started", label: "Getting Started" },
          ] as const
        ).map((tab) => (
          <button
            key={tab.key}
            onClick={() => setActiveTab(tab.key)}
            className={cn(
              "px-4 py-2 text-sm font-medium border-b-2 transition-colors -mb-px",
              activeTab === tab.key
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {/* Tab content */}
      {activeTab === "overview" && (
        <div className="space-y-6">
          <div className="grid gap-4 md:grid-cols-2">
            <Card>
              <CardContent className="pt-6 space-y-3">
                <h3 className="text-sm font-medium text-foreground">
                  Connection Details
                </h3>
                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Base URL</dt>
                    <dd className="font-mono text-xs">{api.base_url}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Rate Limit</dt>
                    <dd>{api.rate_limit}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Free Tier</dt>
                    <dd>{api.is_free_tier ? "Yes" : "No"}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Auth</dt>
                    <dd>Bearer Token</dd>
                  </div>
                </dl>
              </CardContent>
            </Card>
            <Card>
              <CardContent className="pt-6 space-y-3">
                <h3 className="text-sm font-medium text-foreground">
                  API Info
                </h3>
                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Version</dt>
                    <dd>{api.version}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Category</dt>
                    <dd>{api.category}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Created</dt>
                    <dd>{new Date(api.created_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Updated</dt>
                    <dd>{new Date(api.updated_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-muted-foreground">Health Score</dt>
                    <dd className={healthColor}>{api.health_score}%</dd>
                  </div>
                </dl>
              </CardContent>
            </Card>
          </div>

          {/* Quick example snippet on overview */}
          <Card>
            <CardContent className="pt-6 space-y-3">
              <h3 className="text-sm font-medium text-foreground">
                Quick Example
              </h3>
              <pre className="rounded-md bg-zinc-950 p-4 overflow-x-auto">
                <code className="text-xs font-mono text-zinc-300 whitespace-pre">{`curl -X GET ${api.base_url}/resource \\
  -H "Authorization: Bearer ${testApiKey || "YOUR_API_KEY"}" \\
  -H "Content-Type: application/json"`}</code>
              </pre>
            </CardContent>
          </Card>
        </div>
      )}

      {activeTab === "docs" && (
        <div className="space-y-4">
          {/* Interactive Playground */}
          <Card>
            <CardContent className="pt-6 space-y-4">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium">API Playground</h3>
                <Badge variant="outline" className="text-[10px]">Try it live</Badge>
              </div>
              <PlaygroundSection baseUrl={api.base_url} apiKey={testApiKey} />
            </CardContent>
          </Card>

          {/* Scalar API Reference */}
          <div className="rounded-lg border border-border overflow-hidden bg-background" style={{ minHeight: 400 }}>
            <ScalarDocs
              configuration={
                {
                  spec: { url: api.openapi_spec_url },
                  darkMode: document.documentElement.classList.contains("dark"),
                  layout: "modern",
                  hideDownloadButton: false,
                  authentication: {
                    preferredSecurityScheme: "ApiKeyAuth",
                    apiKey: { token: testApiKey },
                  },
                  hiddenClients: [],
                } as Record<string, unknown>
              }
            />
          </div>
        </div>
      )}

      {activeTab === "sdk" && (
        <SDKViewer
          baseUrl={api.base_url}
          apiKey={testApiKey}
          apiName={api.name}
        />
      )}

      {activeTab === "getting-started" && (
        <GettingStartedGuide
          api={api}
          apiKey={testApiKey}
          isSubscribed={isSubscribed}
          onSubscribe={handleSubscribe}
        />
      )}
    </div>
  )
}
