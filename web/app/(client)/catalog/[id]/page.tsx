"use client"

import { use, useMemo, useState } from "react"
import Link from "next/link"
import dynamic from "next/dynamic"
import { ArrowLeft } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { useAuthStore } from "@/lib/stores/auth-store"
import { MOCK_PUBLISHED_APIS } from "@/lib/api/mock-catalog"
import { cn } from "@/lib/utils"

// Scalar requires browser APIs -- load with SSR disabled
const ScalarDocs = dynamic(
  () =>
    import("@scalar/api-reference-react").then((mod) => mod.ApiReferenceReact),
  { ssr: false, loading: () => <ScalarLoading /> }
)

function ScalarLoading() {
  return (
    <div className="flex items-center justify-center py-24">
      <p className="text-sm text-muted-foreground">Loading API docs...</p>
    </div>
  )
}

// Mock subscriptions
const SUBSCRIBED_IDS = new Set(["api_auth_01", "api_data_02"])

type Tab = "docs" | "overview"

export default function APIDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = use(params)
  const [activeTab, setActiveTab] = useState<Tab>("docs")
  const user = useAuthStore((s) => s.user)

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

  const isSubscribed = SUBSCRIBED_IDS.has(api.id)
  const testApiKey = user ? `mock_test_key_${user.id}` : ""
  const healthColor =
    api.health_score > 90
      ? "text-emerald-500"
      : api.health_score > 70
        ? "text-amber-500"
        : "text-red-500"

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
        <div className="shrink-0">
          {isSubscribed ? (
            <Badge className="bg-emerald-500/10 text-emerald-500 border-emerald-500/30 text-sm px-3 py-1">
              Subscribed
            </Badge>
          ) : (
            <Button>Subscribe to Free Tier</Button>
          )}
        </div>
      </div>

      {/* Tab bar */}
      <div className="flex border-b border-border">
        {(
          [
            { key: "docs", label: "Documentation" },
            { key: "overview", label: "Overview" },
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
      {activeTab === "docs" && (
        <div className="rounded-lg border border-border overflow-hidden min-h-[600px]">
          <ScalarDocs
            configuration={
              {
                spec: { url: api.openapi_spec_url },
                darkMode: true,
                authentication: {
                  preferredSecurityScheme: "ApiKeyAuth",
                  apiKey: { token: testApiKey },
                },
                hiddenClients: [],
              } as Record<string, unknown>
            }
          />
        </div>
      )}

      {activeTab === "overview" && (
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
      )}
    </div>
  )
}
