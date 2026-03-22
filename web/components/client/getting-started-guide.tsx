"use client"

import { useState } from "react"
import Link from "next/link"
import { CheckCircle2, Circle, ExternalLink } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { generateSDK } from "@/lib/sdk/generate"
import type { PublishedAPI } from "@/lib/api/types"

interface GettingStartedGuideProps {
  api: PublishedAPI
  apiKey?: string
  isSubscribed?: boolean
  onSubscribe?: () => void
}

type Language = "curl" | "python" | "go" | "typescript"

const INSTALL_COMMANDS: Record<Language, string> = {
  curl: "# curl is pre-installed on most systems",
  python: "pip install requests",
  go: "# No external dependencies needed",
  typescript: "# No external dependencies -- uses native fetch",
}

export function GettingStartedGuide({
  api,
  apiKey,
  isSubscribed,
  onSubscribe,
}: GettingStartedGuideProps) {
  const [selectedLang, setSelectedLang] = useState<Language>("curl")
  const displayKey = apiKey || "YOUR_API_KEY"

  const snippet = generateSDK(selectedLang, {
    baseUrl: api.base_url,
    apiKey: displayKey,
    apiName: api.name,
  })

  // Truncate snippet to first meaningful call (roughly first 20 lines for curl, more for others)
  const snippetLines = snippet.split("\n")
  const previewLines =
    selectedLang === "curl" ? snippetLines.slice(0, 16) : snippetLines.slice(0, 24)
  const previewCode = previewLines.join("\n")

  return (
    <div className="space-y-4">
      {/* Step 1: Subscribe */}
      <StepCard
        step={1}
        title="Subscribe to this API"
        done={!!isSubscribed}
      >
        {isSubscribed ? (
          <p className="text-sm text-emerald-500 flex items-center gap-1.5">
            <CheckCircle2 className="size-4" />
            Subscribed to {api.name}
          </p>
        ) : (
          <div className="space-y-2">
            <p className="text-sm text-muted-foreground">
              Subscribe to get access and start making API calls.
            </p>
            {onSubscribe ? (
              <Button size="sm" onClick={onSubscribe}>
                Subscribe to Free Tier
              </Button>
            ) : (
              <p className="text-sm text-muted-foreground">
                Use the Subscribe button at the top of this page.
              </p>
            )}
          </div>
        )}
      </StepCard>

      {/* Step 2: Generate key */}
      <StepCard
        step={2}
        title="Generate an API Key"
        done={!!apiKey}
      >
        {apiKey ? (
          <div className="space-y-1">
            <p className="text-sm text-emerald-500 flex items-center gap-1.5">
              <CheckCircle2 className="size-4" />
              Key active
            </p>
            <code className="text-xs font-mono text-muted-foreground">
              {apiKey.length > 20 ? apiKey.slice(0, 16) + "..." : apiKey}
            </code>
          </div>
        ) : (
          <div className="space-y-2">
            <p className="text-sm text-muted-foreground">
              Create a test key to authenticate your API calls.
            </p>
            <Link href="/keys">
              <Button size="sm" variant="outline">
                Go to API Keys
                <ExternalLink className="size-3.5 ml-1" />
              </Button>
            </Link>
          </div>
        )}
      </StepCard>

      {/* Step 3: Install SDK */}
      <StepCard step={3} title="Install the SDK">
        <div className="space-y-3">
          <div className="flex gap-1">
            {(["curl", "python", "go", "typescript"] as const).map((lang) => (
              <Button
                key={lang}
                size="sm"
                variant={selectedLang === lang ? "default" : "outline"}
                className="h-7 text-xs"
                onClick={() => setSelectedLang(lang)}
              >
                {lang === "curl"
                  ? "cURL"
                  : lang === "typescript"
                    ? "TypeScript"
                    : lang === "python"
                      ? "Python"
                      : "Go"}
              </Button>
            ))}
          </div>
          <pre className="rounded-md bg-zinc-950 p-3 overflow-x-auto">
            <code className="text-xs font-mono text-zinc-300">
              {INSTALL_COMMANDS[selectedLang]}
            </code>
          </pre>
        </div>
      </StepCard>

      {/* Step 4: First call */}
      <StepCard step={4} title="Make your first API call">
        <pre className="rounded-md bg-zinc-950 p-3 overflow-x-auto max-h-80">
          <code className="text-xs font-mono text-zinc-300 whitespace-pre">
            {previewCode}
          </code>
        </pre>
        {!apiKey && (
          <p className="text-xs text-amber-500 mt-2">
            Replace YOUR_API_KEY with your actual key after generating one.
          </p>
        )}
      </StepCard>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Step card wrapper
// ---------------------------------------------------------------------------

function StepCard({
  step,
  title,
  done,
  children,
}: {
  step: number
  title: string
  done?: boolean
  children: React.ReactNode
}) {
  return (
    <Card>
      <CardContent className="pt-4 pb-4 space-y-3">
        <div className="flex items-center gap-3">
          <Badge
            variant={done ? "default" : "outline"}
            className="h-6 w-6 p-0 flex items-center justify-center text-xs shrink-0"
          >
            {done ? (
              <CheckCircle2 className="size-3.5" />
            ) : (
              <Circle className="size-3.5" />
            )}
          </Badge>
          <h3 className="text-sm font-medium text-foreground">{title}</h3>
        </div>
        <div className="ml-9">{children}</div>
      </CardContent>
    </Card>
  )
}
