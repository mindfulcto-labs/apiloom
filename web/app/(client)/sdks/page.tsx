"use client"

import { useState } from "react"
import { Check, Copy, Code2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"

// ---------------------------------------------------------------------------
// SDK language definitions
// ---------------------------------------------------------------------------

interface SDKLanguage {
  name: string
  id: string
  icon: string // emoji / text placeholder (real icons in follow-on Phase 7)
  description: string
}

const SDK_LANGUAGES: SDKLanguage[] = [
  { name: "Python", id: "python", icon: "🐍", description: "pip install apiloom" },
  {
    name: "JavaScript / TypeScript",
    id: "javascript",
    icon: "🟨",
    description: "npm install @apiloom/sdk",
  },
  { name: "Go", id: "go", icon: "🐹", description: "go get github.com/apiloom/sdk-go" },
  { name: "Java", id: "java", icon: "☕", description: "com.apiloom:sdk:1.0.0" },
  { name: "Ruby", id: "ruby", icon: "💎", description: "gem install apiloom" },
  { name: "PHP", id: "php", icon: "🐘", description: "composer require apiloom/sdk" },
  { name: "C# / .NET", id: "csharp", icon: "⚙️", description: "dotnet add package Apiloom.SDK" },
  { name: "Swift", id: "swift", icon: "🦅", description: "swift package apiloom" },
  { name: "Kotlin", id: "kotlin", icon: "🟠", description: "implementation(\"com.apiloom:sdk-kotlin\")" },
  { name: "cURL", id: "curl", icon: "⚡", description: "No install required" },
]

// Default gateway URL placeholder — replaced with real env value in follow-on plan.
const GATEWAY_URL = process.env.NEXT_PUBLIC_GATEWAY_URL ?? "https://gateway.apiloom.io"

// ---------------------------------------------------------------------------
// Curl snippet — pre-filled with a placeholder test key
// ---------------------------------------------------------------------------

function buildCurlSnippet(gatewayUrl: string): string {
  return `curl -H "Authorization: Bearer <your-test-key>" \\
     -H "Content-Type: application/json" \\
     "${gatewayUrl}/api/your-endpoint"`
}

// ---------------------------------------------------------------------------
// Copy button
// ---------------------------------------------------------------------------

function CopyButton({ text }: { text: string }) {
  const [copied, setCopied] = useState(false)

  async function handleCopy() {
    await navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <Button size="sm" variant="outline" onClick={handleCopy} className="h-7 px-2">
      {copied ? (
        <Check className="size-3.5 text-emerald-500" />
      ) : (
        <Copy className="size-3.5" />
      )}
    </Button>
  )
}

// ---------------------------------------------------------------------------
// SDK card
// ---------------------------------------------------------------------------

function SDKCard({ lang }: { lang: SDKLanguage }) {
  const curlSnippet = buildCurlSnippet(GATEWAY_URL)

  return (
    <Card className="flex flex-col">
      <CardContent className="flex flex-1 flex-col gap-3 p-4">
        {/* Header */}
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-2">
            <span className="text-2xl leading-none" aria-hidden="true">
              {lang.icon}
            </span>
            <div>
              <p className="text-sm font-semibold leading-tight">{lang.name}</p>
              <p className="text-xs text-muted-foreground mt-0.5">
                {lang.description}
              </p>
            </div>
          </div>
          <Badge variant="secondary" className="text-[10px] shrink-0">
            Coming in Phase 7
          </Badge>
        </div>

        {/* Divider */}
        <div className="h-px bg-border" />

        {/* Curl snippet (available now) */}
        <div className="space-y-1.5">
          <p className="text-xs font-medium text-muted-foreground">
            Base URL — copy and use now
          </p>
          <div className="flex items-start gap-2">
            <pre className="flex-1 overflow-x-auto rounded bg-muted px-2 py-1.5 text-[11px] font-mono text-foreground leading-relaxed whitespace-pre-wrap break-all">
              {lang.id === "curl"
                ? curlSnippet
                : `# ${lang.name} SDK coming soon\n# Use this base URL: ${GATEWAY_URL}`}
            </pre>
            <CopyButton
              text={
                lang.id === "curl"
                  ? curlSnippet
                  : GATEWAY_URL
              }
            />
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// SDKs page
// ---------------------------------------------------------------------------

export default function SDKsPage() {
  return (
    <div className="space-y-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          SDKs &amp; Code Samples
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Official SDKs are coming in Phase 7 (SDK Generation). Until then, use the
          curl snippets with your test key.
        </p>
      </div>

      {/* Info banner */}
      <div className="flex items-start gap-3 rounded-lg border border-blue-500/30 bg-blue-500/5 p-4">
        <Code2 className="size-4 text-blue-500 shrink-0 mt-0.5" />
        <div className="text-sm">
          <p className="font-medium text-foreground">SDK generation in progress</p>
          <p className="mt-1 text-muted-foreground">
            Apiloom will auto-generate type-safe SDKs for your APIs in Phase 7. For
            now, each card shows the planned install command and a working curl snippet
            you can use immediately with your test API key.
          </p>
        </div>
      </div>

      {/* Language grid */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {SDK_LANGUAGES.map((lang) => (
          <SDKCard key={lang.id} lang={lang} />
        ))}
      </div>
    </div>
  )
}
