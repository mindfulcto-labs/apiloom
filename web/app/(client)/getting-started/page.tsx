"use client"

import { useState } from "react"
import Link from "next/link"
import {
  Search,
  Zap,
  KeyRound,
  Terminal,
  BarChart3,
  HelpCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { cn } from "@/lib/utils"

// ---------------------------------------------------------------------------
// Steps data
// ---------------------------------------------------------------------------

const STEPS = [
  {
    number: 1,
    title: "Browse the API Catalog",
    icon: Search,
    description:
      "Explore available APIs filtered by category. Each listing shows health status, rate limits, and whether a free tier is available.",
    link: { href: "/catalog", label: "Go to Catalog" },
  },
  {
    number: 2,
    title: "Subscribe to an API",
    icon: Zap,
    description:
      'Click "Subscribe to Free Tier" on any API detail page. Subscriptions are instant -- no approval needed for free tier access.',
    link: null,
  },
  {
    number: 3,
    title: "Generate an API Key",
    icon: KeyRound,
    description:
      "Create a test key for development or a production key for live traffic. Test keys have standard rate limits; production keys get higher throughput.",
    link: { href: "/keys", label: "Manage Keys" },
  },
  {
    number: 4,
    title: "Make Your First Request",
    icon: Terminal,
    description:
      "Use your API key in the Authorization header. The example below shows a basic request pattern.",
    link: null,
  },
  {
    number: 5,
    title: "Monitor Usage",
    icon: BarChart3,
    description:
      "Track requests, errors, and latency per API. The usage dashboard updates in real time so you can spot issues early.",
    link: { href: "/usage", label: "View Usage" },
  },
] as const

// ---------------------------------------------------------------------------
// Code examples
// ---------------------------------------------------------------------------

type Language = "curl" | "python" | "go" | "javascript"

const CODE_EXAMPLES: Record<Language, string> = {
  curl: `curl -X GET \\
  https://api.flexgateway.io/v1/your-endpoint \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json"`,

  python: `import requests

response = requests.get(
    "https://api.flexgateway.io/v1/your-endpoint",
    headers={
        "Authorization": "Bearer YOUR_API_KEY",
        "Content-Type": "application/json",
    },
)

data = response.json()
print(data)`,

  go: `package main

import (
    "fmt"
    "io"
    "net/http"
)

func main() {
    req, _ := http.NewRequest("GET",
        "https://api.flexgateway.io/v1/your-endpoint", nil)
    req.Header.Set("Authorization", "Bearer YOUR_API_KEY")
    req.Header.Set("Content-Type", "application/json")

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    fmt.Println(string(body))
}`,

  javascript: `const response = await fetch(
  "https://api.flexgateway.io/v1/your-endpoint",
  {
    method: "GET",
    headers: {
      Authorization: "Bearer YOUR_API_KEY",
      "Content-Type": "application/json",
    },
  }
);

const data = await response.json();
console.log(data);`,
}

const LANGUAGE_LABELS: Record<Language, string> = {
  curl: "cURL",
  python: "Python",
  go: "Go",
  javascript: "JavaScript",
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function GettingStartedPage() {
  const [activeLang, setActiveLang] = useState<Language>("curl")

  return (
    <div className="space-y-8 max-w-3xl">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          Getting Started
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Start using FlexGateway APIs in minutes
        </p>
      </div>

      {/* Steps */}
      <div className="space-y-4">
        {STEPS.map((step) => (
          <Card key={step.number}>
            <CardHeader className="pb-2">
              <div className="flex items-center gap-3">
                <span className="flex items-center justify-center h-7 w-7 rounded-full bg-primary text-primary-foreground text-xs font-bold shrink-0">
                  {step.number}
                </span>
                <step.icon className="size-4 text-muted-foreground shrink-0" />
                <CardTitle className="text-base">{step.title}</CardTitle>
              </div>
            </CardHeader>
            <CardContent className="pl-[3.25rem] space-y-3">
              <p className="text-sm text-muted-foreground">
                {step.description}
              </p>

              {/* Step 4: inline code example */}
              {step.number === 4 && (
                <pre className="rounded-lg bg-muted/10 border border-border p-4 overflow-x-auto">
                  <code className="text-xs font-mono text-foreground">
{`curl -H "Authorization: Bearer YOUR_API_KEY" \\
  https://api.flexgateway.io/v1/your-endpoint`}
                  </code>
                </pre>
              )}

              {step.link && (
                <Link href={step.link.href}>
                  <Button variant="outline" size="sm">
                    {step.link.label}
                  </Button>
                </Link>
              )}
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Code examples section */}
      <div className="space-y-4">
        <h2 className="text-lg font-heading font-semibold text-foreground">
          Code Examples
        </h2>
        <p className="text-sm text-muted-foreground">
          The same request in different languages. Replace{" "}
          <code className="text-xs font-mono bg-muted/10 px-1 py-0.5 rounded">
            YOUR_API_KEY
          </code>{" "}
          with your actual key.
        </p>

        {/* Language tabs */}
        <div className="flex border-b border-border">
          {(Object.keys(CODE_EXAMPLES) as Language[]).map((lang) => (
            <button
              key={lang}
              onClick={() => setActiveLang(lang)}
              className={cn(
                "px-4 py-2 text-sm font-medium border-b-2 transition-colors -mb-px",
                activeLang === lang
                  ? "border-primary text-primary"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {LANGUAGE_LABELS[lang]}
            </button>
          ))}
        </div>

        {/* Code block */}
        <pre className="rounded-lg bg-muted/10 border border-border p-4 overflow-x-auto">
          <code className="text-xs font-mono text-foreground whitespace-pre">
            {CODE_EXAMPLES[activeLang]}
          </code>
        </pre>
      </div>

      {/* Help footer */}
      <Card>
        <CardContent className="flex items-center gap-3 py-4">
          <HelpCircle className="size-5 text-muted-foreground shrink-0" />
          <div className="text-sm">
            <span className="text-muted-foreground">Need help? </span>
            <a
              href="#"
              className="text-primary hover:underline underline-offset-2"
            >
              Read the full documentation
            </a>
            <span className="text-muted-foreground">
              {" "}
              or contact support.
            </span>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
