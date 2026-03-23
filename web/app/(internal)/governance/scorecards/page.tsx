"use client"

import * as React from "react"
import {
  ChevronDown,
  ChevronRight,
  Download,
  RefreshCw,
  ShieldCheck,
} from "lucide-react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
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
import { useAuthStore } from "@/lib/stores/auth-store"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface APIScorecard {
  api_id: string
  security: number
  documentation: number
  test_coverage: number
  consistency: number
  overall: number
  computed_at: string
}

interface TeamScorecard {
  team_id: string
  apis: APIScorecard[]
  average: APIScorecard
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

async function fetchScorecards(): Promise<TeamScorecard[]> {
  const res = await fetch(`${BASE_URL}/governance/scorecards`, {
    headers: getAuthHeaders(),
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body?.detail ?? "Failed to load scorecards")
  }
  return res.json()
}

// ---------------------------------------------------------------------------
// Score utilities
// ---------------------------------------------------------------------------

function scoreColor(score: number): string {
  if (score > 0.8) return "text-green-600"
  if (score > 0.6) return "text-yellow-600"
  return "text-red-600"
}

function scoreBadgeVariant(score: number): "default" | "outline" | "secondary" | "destructive" {
  if (score > 0.8) return "default"
  if (score > 0.6) return "secondary"
  return "destructive"
}

function ScoreBar({ label, value }: { label: string; value: number }) {
  const pct = Math.round(value * 100)
  return (
    <div className="flex items-center gap-2 text-sm">
      <span className="w-36 shrink-0 text-muted-foreground">{label}</span>
      <div className="flex-1 h-2 rounded-full bg-muted overflow-hidden">
        <div
          className={`h-full rounded-full transition-all ${
            value > 0.8
              ? "bg-green-500"
              : value > 0.6
              ? "bg-yellow-500"
              : "bg-red-500"
          }`}
          style={{ width: `${pct}%` }}
        />
      </div>
      <span className={`w-10 text-right font-medium ${scoreColor(value)}`}>
        {pct}%
      </span>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Page component
// ---------------------------------------------------------------------------

export default function GovernanceScorecardsPage() {
  const [expandedTeams, setExpandedTeams] = React.useState<Set<string>>(new Set())

  const { data: teams = [], isLoading, refetch } = useQuery({
    queryKey: ["governance-scorecards"],
    queryFn: fetchScorecards,
  })

  function toggleTeam(teamId: string) {
    setExpandedTeams((prev) => {
      const next = new Set(prev)
      if (next.has(teamId)) {
        next.delete(teamId)
      } else {
        next.add(teamId)
      }
      return next
    })
  }

  function handleExport() {
    const json = JSON.stringify(teams, null, 2)
    const blob = new Blob([json], { type: "application/json" })
    const url = URL.createObjectURL(blob)
    const a = document.createElement("a")
    a.href = url
    a.download = "governance-scorecards.json"
    a.click()
    URL.revokeObjectURL(url)
    toast.success("Scorecards exported")
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">API Governance Scorecards</h1>
          <p className="text-muted-foreground">
            Team API maturity overview across security, documentation, test coverage, and consistency.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => refetch()}>
            <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
            Refresh
          </Button>
          <Button variant="outline" size="sm" onClick={handleExport} disabled={teams.length === 0}>
            <Download className="mr-1.5 h-3.5 w-3.5" />
            Export
          </Button>
        </div>
      </div>

      {/* Main card */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ShieldCheck className="h-4 w-4" />
            Team Scorecards
          </CardTitle>
          <CardDescription>
            Click a team row to expand per-API scorecard details.
          </CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground">
              Loading scorecards...
            </div>
          ) : teams.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center gap-2">
              <ShieldCheck className="h-8 w-8 text-muted-foreground/50" />
              <p className="text-muted-foreground">No team scorecards available yet.</p>
              <p className="text-sm text-muted-foreground">
                Scorecards appear once APIs are registered with teams.
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-8" />
                  <TableHead>Team</TableHead>
                  <TableHead>Overall Score</TableHead>
                  <TableHead>APIs</TableHead>
                  <TableHead>Security</TableHead>
                  <TableHead>Docs</TableHead>
                  <TableHead>Tests</TableHead>
                  <TableHead>Consistency</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {teams.map((team) => {
                  const isExpanded = expandedTeams.has(team.team_id)
                  const avg = team.average
                  return (
                    <React.Fragment key={team.team_id}>
                      <TableRow
                        className="cursor-pointer hover:bg-muted/50"
                        onClick={() => toggleTeam(team.team_id)}
                      >
                        <TableCell>
                          {isExpanded ? (
                            <ChevronDown className="h-4 w-4 text-muted-foreground" />
                          ) : (
                            <ChevronRight className="h-4 w-4 text-muted-foreground" />
                          )}
                        </TableCell>
                        <TableCell className="font-medium">{team.team_id}</TableCell>
                        <TableCell>
                          <Badge variant={scoreBadgeVariant(avg?.overall ?? 0)}>
                            {Math.round((avg?.overall ?? 0) * 100)}%
                          </Badge>
                        </TableCell>
                        <TableCell>{team.apis?.length ?? 0}</TableCell>
                        <TableCell className={scoreColor(avg?.security ?? 0)}>
                          {Math.round((avg?.security ?? 0) * 100)}%
                        </TableCell>
                        <TableCell className={scoreColor(avg?.documentation ?? 0)}>
                          {Math.round((avg?.documentation ?? 0) * 100)}%
                        </TableCell>
                        <TableCell className={scoreColor(avg?.test_coverage ?? 0)}>
                          {Math.round((avg?.test_coverage ?? 0) * 100)}%
                        </TableCell>
                        <TableCell className={scoreColor(avg?.consistency ?? 0)}>
                          {Math.round((avg?.consistency ?? 0) * 100)}%
                        </TableCell>
                      </TableRow>

                      {/* Expanded per-API rows */}
                      {isExpanded &&
                        (team.apis ?? []).map((api) => (
                          <TableRow key={api.api_id} className="bg-muted/30">
                            <TableCell />
                            <TableCell className="pl-8">
                              <span className="text-sm text-muted-foreground font-mono">
                                {api.api_id}
                              </span>
                            </TableCell>
                            <TableCell colSpan={7}>
                              <div className="space-y-1 py-1">
                                <ScoreBar label="Security" value={api.security} />
                                <ScoreBar label="Documentation" value={api.documentation} />
                                <ScoreBar label="Test Coverage" value={api.test_coverage} />
                                <ScoreBar label="Consistency" value={api.consistency} />
                              </div>
                            </TableCell>
                          </TableRow>
                        ))}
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
