"use client"

import { useState } from "react"
import { Clock, Trash2, Star } from "lucide-react"
import { useChatContext } from "./chat-provider"
import type { NLSavedQuery, NLQueryHistoryEntry } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

interface QueryHistoryPanelProps {
  onClose: () => void
  onSelectQuery: (question: string) => void
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function relativeTime(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return "just now"
  if (mins < 60) return `${mins}m ago`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

// ---------------------------------------------------------------------------
// Recent history item
// ---------------------------------------------------------------------------

function HistoryItem({
  entry,
  onSelect,
}: {
  entry: NLQueryHistoryEntry
  onSelect: () => void
}) {
  return (
    <button
      onClick={onSelect}
      className="w-full rounded-lg px-3 py-2.5 text-left hover:bg-muted transition-colors"
    >
      <p className="truncate text-xs text-foreground">{entry.question}</p>
      <p className="mt-0.5 text-[10px] text-muted-foreground">
        {relativeTime(entry.created_at)}
      </p>
    </button>
  )
}

// ---------------------------------------------------------------------------
// Saved query item
// ---------------------------------------------------------------------------

function SavedItem({
  query,
  onSelect,
  onDelete,
}: {
  query: NLSavedQuery
  onSelect: () => void
  onDelete: () => void
}) {
  return (
    <div className="group flex items-start gap-2 rounded-lg px-3 py-2.5 hover:bg-muted transition-colors">
      <button onClick={onSelect} className="flex-1 min-w-0 text-left">
        <p className="text-xs font-medium text-foreground">{query.name}</p>
        <p className="mt-0.5 truncate text-[10px] text-muted-foreground">
          {query.question}
        </p>
        <p className="mt-0.5 text-[10px] text-muted-foreground">
          {relativeTime(query.created_at)}
        </p>
      </button>
      <button
        onClick={onDelete}
        className="shrink-0 rounded p-1 text-muted-foreground opacity-0 group-hover:opacity-100 hover:bg-destructive/10 hover:text-destructive transition-opacity"
        aria-label="Remove saved query"
      >
        <Trash2 className="size-3" />
      </button>
    </div>
  )
}

// ---------------------------------------------------------------------------
// QueryHistoryPanel
// ---------------------------------------------------------------------------

export function QueryHistoryPanel({ onClose, onSelectQuery }: QueryHistoryPanelProps) {
  const { history, savedQueries, loadHistory } = useChatContext()
  const [activeTab, setActiveTab] = useState<"recent" | "saved">("recent")
  const [localSaved, setLocalSaved] = useState(savedQueries)

  const orgId = "default"

  function clearHistory() {
    try {
      localStorage.removeItem(`apiloom:nl:history:${orgId}`)
      // Also clear the fallback key used by command palette
      localStorage.removeItem("apiloom:nl:history")
    } catch {
      // localStorage may be unavailable
    }
    loadHistory()
  }

  function deleteQuery(id: string) {
    const updated = localSaved.filter((q) => q.id !== id)
    setLocalSaved(updated)
    try {
      localStorage.setItem(
        `apiloom:nl:saved:${orgId}`,
        JSON.stringify(updated)
      )
    } catch {
      // localStorage may be unavailable
    }
    loadHistory()
  }

  return (
    <div className="absolute inset-0 z-10 flex flex-col bg-background">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-border px-4 py-3">
        <div className="flex items-center gap-2">
          <Clock className="size-4 text-muted-foreground" />
          <h3 className="text-sm font-semibold">Query History</h3>
        </div>
        <button
          onClick={onClose}
          className="text-xs text-muted-foreground hover:text-foreground"
        >
          Back
        </button>
      </div>

      {/* Tabs */}
      <div className="flex border-b border-border">
        <button
          onClick={() => setActiveTab("recent")}
          className={`flex-1 py-2 text-xs font-medium transition-colors ${
            activeTab === "recent"
              ? "border-b-2 border-primary text-primary"
              : "text-muted-foreground hover:text-foreground"
          }`}
        >
          Recent
        </button>
        <button
          onClick={() => setActiveTab("saved")}
          className={`flex items-center justify-center gap-1 flex-1 py-2 text-xs font-medium transition-colors ${
            activeTab === "saved"
              ? "border-b-2 border-primary text-primary"
              : "text-muted-foreground hover:text-foreground"
          }`}
        >
          <Star className="size-3" />
          Saved
        </button>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto p-2">
        {activeTab === "recent" ? (
          <>
            {history.length === 0 ? (
              <p className="px-3 py-4 text-center text-xs text-muted-foreground">
                No recent queries
              </p>
            ) : (
              <div className="space-y-0.5">
                {history.map((entry) => (
                  <HistoryItem
                    key={entry.id}
                    entry={entry}
                    onSelect={() => onSelectQuery(entry.question)}
                  />
                ))}
              </div>
            )}
          </>
        ) : (
          <>
            {localSaved.length === 0 ? (
              <p className="px-3 py-4 text-center text-xs text-muted-foreground">
                No saved queries yet. Star an assistant response to save a query.
              </p>
            ) : (
              <div className="space-y-0.5">
                {localSaved.map((query) => (
                  <SavedItem
                    key={query.id}
                    query={query}
                    onSelect={() => onSelectQuery(query.question)}
                    onDelete={() => deleteQuery(query.id)}
                  />
                ))}
              </div>
            )}
          </>
        )}
      </div>

      {/* Footer: clear history */}
      {activeTab === "recent" && history.length > 0 && (
        <div className="border-t border-border p-3">
          <button
            onClick={clearHistory}
            className="w-full rounded-md px-3 py-1.5 text-xs text-muted-foreground hover:bg-destructive/10 hover:text-destructive transition-colors"
          >
            Clear history
          </button>
        </div>
      )}
    </div>
  )
}
