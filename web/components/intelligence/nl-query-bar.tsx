"use client"

import { useState, useCallback, type KeyboardEvent } from "react"
import { Search, Loader2, ChevronDown, ChevronUp } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card } from "@/components/ui/card"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface NLQueryResult {
  answer: string
  cypher: string
  nodes: Record<string, unknown>[]
  confidence: number
  query_type: string
}

interface NLQueryBarProps {
  /** Callback when result nodes should be highlighted in the graph. */
  onNodesHighlight?: (nodeIds: string[]) => void
}

// ---------------------------------------------------------------------------
// NL Query Bar
// ---------------------------------------------------------------------------

export function NLQueryBar({ onNodesHighlight }: NLQueryBarProps) {
  const [question, setQuestion] = useState("")
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<NLQueryResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [showCypher, setShowCypher] = useState(false)

  const submitQuery = useCallback(async () => {
    const trimmed = question.trim()
    if (!trimmed || loading) return

    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const resp = await fetch("/api/v1/graph/query", {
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

      const data: NLQueryResult = await resp.json()
      setResult(data)

      // Highlight returned nodes in the graph.
      if (onNodesHighlight && data.nodes?.length > 0) {
        const ids = data.nodes
          .map((n) => (n.id as string) ?? "")
          .filter(Boolean)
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

          {result.nodes?.length > 0 && (
            <p className="text-xs text-muted-foreground">
              {result.nodes.length} node{result.nodes.length !== 1 ? "s" : ""}{" "}
              found
            </p>
          )}

          {/* Expandable Cypher section */}
          <button
            type="button"
            onClick={() => setShowCypher(!showCypher)}
            className="flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground transition-colors"
          >
            {showCypher ? (
              <ChevronUp className="h-3 w-3" />
            ) : (
              <ChevronDown className="h-3 w-3" />
            )}
            View Cypher
          </button>

          {showCypher && (
            <pre className="text-xs bg-muted p-3 rounded-md overflow-x-auto font-mono">
              {result.cypher}
            </pre>
          )}
        </Card>
      )}
    </div>
  )
}
