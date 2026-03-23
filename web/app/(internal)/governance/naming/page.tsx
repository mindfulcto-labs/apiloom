"use client"

import * as React from "react"
import {
  ChevronDown,
  ChevronRight,
  RefreshCw,
  Tag,
} from "lucide-react"
import { useQuery } from "@tanstack/react-query"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card"
import {
  Table,
  TableHeader,
  TableBody,
  TableHead,
  TableRow,
  TableCell,
} from "@/components/ui/table"
import { Button } from "@/components/ui/button"
import { useAuthStore } from "@/lib/stores/auth-store"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

type NamingStyle = "camelCase" | "snake_case" | "PascalCase" | "kebab-case" | "unknown"

interface NamingUsage {
  api_id: string
  field_name: string
  style: NamingStyle
  context: string
}

interface NamingInconsistency {
  concept: string
  usages: NamingUsage[]
  styles: NamingStyle[]
}

// ---------------------------------------------------------------------------
// API helpers
// ---------------------------------------------------------------------------

const BASE_URL = "/api/proxy"

function getAuthHeaders(): Record<string, string> {
  const headers: Record<string, string> = { "Content-Type": "application/json" }
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    headers["Authorization"] = `Bearer ${session.accessToken}`
  }
  return headers
}

async function fetchNamingInconsistencies(): Promise<NamingInconsistency[]> {
  const res = await fetch(`${BASE_URL}/governance/naming`, {
    headers: getAuthHeaders(),
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body?.detail ?? "Failed to load naming analysis")
  }
  return res.json()
}

// ---------------------------------------------------------------------------
// Style badge color
// ---------------------------------------------------------------------------

function styleBadgeClass(style: NamingStyle): string {
  switch (style) {
    case "camelCase":
      return "bg-blue-100 text-blue-700 border-blue-200"
    case "snake_case":
      return "bg-green-100 text-green-700 border-green-200"
    case "PascalCase":
      return "bg-purple-100 text-purple-700 border-purple-200"
    case "kebab-case":
      return "bg-orange-100 text-orange-700 border-orange-200"
    default:
      return "bg-muted text-muted-foreground"
  }
}

// Returns the most common style in a usage list (suggestion for standardization).
function suggestedStyle(usages: NamingUsage[]): NamingStyle | null {
  const counts: Record<string, number> = {}
  for (const u of usages) {
    if (u.style !== "unknown") {
      counts[u.style] = (counts[u.style] ?? 0) + 1
    }
  }
  const entries = Object.entries(counts)
  if (entries.length === 0) return null
  return entries.sort((a, b) => b[1] - a[1])[0][0] as NamingStyle
}

// ---------------------------------------------------------------------------
// Page component
// ---------------------------------------------------------------------------

export default function NamingInconsistenciesPage() {
  const [expandedRows, setExpandedRows] = React.useState<Set<string>>(new Set())

  const { data: inconsistencies = [], isLoading, refetch } = useQuery({
    queryKey: ["governance-naming"],
    queryFn: fetchNamingInconsistencies,
  })

  function toggleRow(concept: string) {
    setExpandedRows((prev) => {
      const next = new Set(prev)
      if (next.has(concept)) {
        next.delete(concept)
      } else {
        next.add(concept)
      }
      return next
    })
  }

  // Count unique APIs affected by a given inconsistency.
  function apisAffected(usages: NamingUsage[]): number {
    return new Set(usages.map((u) => u.api_id)).size
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Naming Inconsistencies</h1>
          <p className="text-muted-foreground">
            Cross-API field naming conflicts detected by the governance analyzer.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => refetch()}>
          <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>

      {/* Main card */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Tag className="h-4 w-4" />
            Detected Inconsistencies
          </CardTitle>
          <CardDescription>
            Concepts that appear with 2+ distinct naming styles across 2+ APIs.
            Click a row to see the full usage list and standardization suggestion.
          </CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground">
              Analyzing naming patterns...
            </div>
          ) : inconsistencies.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center gap-2">
              <Tag className="h-8 w-8 text-muted-foreground/50" />
              <p className="font-medium">No naming inconsistencies detected</p>
              <p className="text-sm text-muted-foreground">
                No naming inconsistencies detected across your APIs.
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-8" />
                  <TableHead>Concept</TableHead>
                  <TableHead>APIs Affected</TableHead>
                  <TableHead>Styles Found</TableHead>
                  <TableHead>Examples</TableHead>
                  <TableHead>Suggestion</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {inconsistencies.map((item) => {
                  const isExpanded = expandedRows.has(item.concept)
                  const suggestion = suggestedStyle(item.usages)
                  const examples = item.usages.slice(0, 3).map((u) => u.field_name)

                  return (
                    <React.Fragment key={item.concept}>
                      <TableRow
                        className="cursor-pointer hover:bg-muted/50"
                        onClick={() => toggleRow(item.concept)}
                      >
                        <TableCell>
                          {isExpanded ? (
                            <ChevronDown className="h-4 w-4 text-muted-foreground" />
                          ) : (
                            <ChevronRight className="h-4 w-4 text-muted-foreground" />
                          )}
                        </TableCell>
                        <TableCell className="font-mono font-medium">{item.concept}</TableCell>
                        <TableCell>{apisAffected(item.usages)}</TableCell>
                        <TableCell>
                          <div className="flex flex-wrap gap-1">
                            {(item.styles ?? []).map((style) => (
                              <span
                                key={style}
                                className={`inline-flex items-center rounded border px-1.5 py-0.5 text-xs font-medium ${styleBadgeClass(style)}`}
                              >
                                {style}
                              </span>
                            ))}
                          </div>
                        </TableCell>
                        <TableCell>
                          <span className="text-sm text-muted-foreground font-mono">
                            {examples.join(", ")}
                            {item.usages.length > 3 ? ` +${item.usages.length - 3} more` : ""}
                          </span>
                        </TableCell>
                        <TableCell>
                          {suggestion && (
                            <span
                              className={`inline-flex items-center rounded border px-1.5 py-0.5 text-xs font-medium ${styleBadgeClass(suggestion)}`}
                            >
                              {suggestion}
                            </span>
                          )}
                        </TableCell>
                      </TableRow>

                      {/* Expanded: full usage list */}
                      {isExpanded && (
                        <TableRow className="bg-muted/30">
                          <TableCell />
                          <TableCell colSpan={5} className="py-3">
                            <div className="text-sm font-medium mb-2">All usages:</div>
                            <div className="space-y-1">
                              {(item.usages ?? []).map((u, idx) => (
                                <div key={idx} className="flex items-center gap-3 text-sm">
                                  <span className="text-muted-foreground w-40 truncate font-mono">
                                    {u.api_id}
                                  </span>
                                  <span className="font-mono">{u.field_name}</span>
                                  <span
                                    className={`inline-flex items-center rounded border px-1.5 py-0.5 text-xs ${styleBadgeClass(u.style)}`}
                                  >
                                    {u.style}
                                  </span>
                                  <span className="text-muted-foreground text-xs">{u.context}</span>
                                </div>
                              ))}
                            </div>
                            {suggestion && (
                              <div className="mt-3 p-2 rounded bg-blue-50 border border-blue-200 text-sm text-blue-700">
                                Standardize suggestion: use{" "}
                                <span className="font-mono font-medium">{suggestion}</span> (most
                                common across your APIs)
                              </div>
                            )}
                          </TableCell>
                        </TableRow>
                      )}
                    </React.Fragment>
                  )
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
