"use client"

import { useState, useCallback, type KeyboardEvent } from "react"
import { Search, Loader2, ChevronDown, ChevronUp } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card } from "@/components/ui/card"
import type { NLQueryResponse, NLSuggestedAction } from "@/lib/api/types"
import { ActionPreviewModal } from "@/components/command/action-preview-modal"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface NLQueryBarProps {
  /** Callback when result sources should be highlighted in the graph. */
  onNodesHighlight?: (nodeIds: string[]) => void
}

// ---------------------------------------------------------------------------
// Risk dot
// ---------------------------------------------------------------------------

function RiskDot({ risk }: { risk: NLSuggestedAction["risk_level"] }) {
  const color =
    risk === "high"
      ? "bg-red-500"
      : risk === "medium"
        ? "bg-yellow-500"
        : "bg-green-500"
  return <span className={`inline-block h-2 w-2 rounded-full ${color} shrink-0 mt-1`} />
}

// ---------------------------------------------------------------------------
// NL Query Bar
// ---------------------------------------------------------------------------

export function NLQueryBar({ onNodesHighlight }: NLQueryBarProps) {
  const [question, setQuestion] = useState("")
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<NLQueryResponse | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [showDetail, setShowDetail] = useState(false)
  const [previewAction, setPreviewAction] = useState<NLSuggestedAction | null>(null)

  const submitQuery = useCallback(async () => {
    const trimmed = question.trim()
    if (!trimmed || loading) return

    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const resp = await fetch("/api/proxy/nl/query", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ question: trimmed }),
      })

      if (resp.status === 429) {
        setError("Please wait before querying again.")
        return
      }

      if (!resp.ok) {
        const body = await resp.json().catch(() => null)
        setError(body?.detail ?? "Query failed. Please try again.")
        return
      }

      const data: NLQueryResponse = await resp.json()
      setResult(data)

      // Highlight sources as node IDs in the graph.
      if (onNodesHighlight && data.sources && data.sources.length > 0) {
        const ids = data.sources.filter(Boolean)
        if (ids.length > 0) {
          onNodesHighlight(ids)
        }
      }
    } catch {
      setError("Network error. Please check your connection.")
    } finally {
      setLoading(false)
    }
  }, [question, loading, onNodesHighlight])

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      submitQuery()
    }
  }

  const confidenceColor = (c: number): string => {
    if (c >= 0.8) return "bg-green-100 text-green-800"
    if (c >= 0.5) return "bg-yellow-100 text-yellow-800"
    return "bg-red-100 text-red-800"
  }

  return (
    <div className="space-y-3">
      {/* Search input */}
      <div className="flex gap-2">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Ask about your API ecosystem..."
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            onKeyDown={handleKeyDown}
            className="pl-10"
            disabled={loading}
          />
        </div>
        <Button onClick={submitQuery} disabled={loading || !question.trim()}>
          {loading ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            "Ask"
          )}
        </Button>
      </div>

      {/* Error */}
      {error && (
        <Card className="p-4 border-destructive/50 bg-destructive/5">
          <p className="text-sm text-destructive">{error}</p>
        </Card>
      )}

      {/* Result */}
      {result && (
        <Card className="p-4 space-y-3">
          <div className="flex items-start justify-between gap-4">
            <p className="text-sm leading-relaxed">{result.answer}</p>
            <Badge
              variant="outline"
              className={confidenceColor(result.confidence)}
            >
              {Math.round(result.confidence * 100)}%
            </Badge>
          </div>

          {result.sources && result.sources.length > 0 && (
            <p className="text-xs text-muted-foreground">
              {result.sources.length} source{result.sources.length !== 1 ? "s" : ""} referenced
            </p>
          )}

          {/* Expandable query detail section */}
          <button
            type="button"
            onClick={() => setShowDetail(!showDetail)}
            className="flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground transition-colors"
          >
            {showDetail ? (
              <ChevronUp className="h-3 w-3" />
            ) : (
              <ChevronDown className="h-3 w-3" />
            )}
            Query type: {result.query_type}
          </button>

          {showDetail && result.sources && result.sources.length > 0 && (
            <pre className="text-xs bg-muted p-3 rounded-md overflow-x-auto font-mono">
              {result.sources.join("\n")}
            </pre>
          )}

          {/* Suggested actions */}
          {result.suggested_actions && result.suggested_actions.length > 0 && (
            <div className="space-y-1 pt-1 border-t">
              <p className="text-xs font-medium text-muted-foreground pt-1">Suggested actions</p>
              {result.suggested_actions.map((action) => (
                <button
                  key={action.id}
                  type="button"
                  onClick={() => setPreviewAction(action)}
                  className="flex items-start gap-2 w-full text-left text-xs py-1 px-2 rounded hover:bg-muted transition-colors"
                >
                  <RiskDot risk={action.risk_level} />
                  <span>{action.label}</span>
                </button>
              ))}
            </div>
          )}
        </Card>
      )}

      {/* Action preview modal */}
      <ActionPreviewModal
        action={previewAction}
        onClose={() => setPreviewAction(null)}
        onConfirm={async (_action) => {
          // Fire and forget — intelligence page doesn't track action outcomes
          setPreviewAction(null)
        }}
      />
    </div>
  )
}
