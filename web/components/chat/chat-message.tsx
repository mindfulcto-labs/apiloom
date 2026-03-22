"use client"

import { useState } from "react"
import { Sparkles, Star, ChevronDown, ChevronRight } from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { apiClient } from "@/lib/api/client"
import { ActionPreviewModal } from "@/components/command/action-preview-modal"
import type { ChatMessage } from "./chat-provider"
import type { NLSuggestedAction } from "@/lib/api/types"
import { useChatContext } from "./chat-provider"

// ---------------------------------------------------------------------------
// Loading dots animation
// ---------------------------------------------------------------------------

export function ChatMessageLoading() {
  return (
    <div className="flex items-start gap-2.5 px-4 py-2">
      <div className="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
        <Sparkles className="size-3.5" />
      </div>
      <div className="rounded-xl rounded-tl-sm bg-muted px-3 py-2">
        <div className="flex items-center gap-1">
          <span className="size-1.5 animate-bounce rounded-full bg-muted-foreground/50 [animation-delay:0ms]" />
          <span className="size-1.5 animate-bounce rounded-full bg-muted-foreground/50 [animation-delay:150ms]" />
          <span className="size-1.5 animate-bounce rounded-full bg-muted-foreground/50 [animation-delay:300ms]" />
        </div>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatTime(date: Date): string {
  return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
}

function RiskDot({ level }: { level: NLSuggestedAction["risk_level"] }) {
  const color =
    level === "low"
      ? "bg-green-500"
      : level === "medium"
        ? "bg-amber-500"
        : "bg-red-500"
  return <span className={`inline-block size-2 shrink-0 rounded-full ${color}`} />
}

function ConfidencePill({
  confidence,
  queryType,
}: {
  confidence: number
  queryType: string
}) {
  const pct = Math.round(confidence * 100)
  const color =
    pct >= 80
      ? "text-green-600 dark:text-green-400 bg-green-50 dark:bg-green-950/30"
      : pct >= 50
        ? "text-amber-600 dark:text-amber-400 bg-amber-50 dark:bg-amber-950/30"
        : "text-red-600 dark:text-red-400 bg-red-50 dark:bg-red-950/30"
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-medium ${color}`}
    >
      {pct}% · {queryType} query
    </span>
  )
}

// ---------------------------------------------------------------------------
// Save button with inline name form
// ---------------------------------------------------------------------------

function SaveButton({
  messageId,
  isSaved,
}: {
  messageId: string
  isSaved: boolean
}) {
  const { saveMessage } = useChatContext()
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState("")
  const [isSaving, setIsSaving] = useState(false)

  async function handleSave() {
    if (!name.trim()) return
    setIsSaving(true)
    try {
      await saveMessage(messageId, name.trim())
      toast.success("Query saved")
      setShowForm(false)
      setName("")
    } catch {
      toast.error("Failed to save query")
    } finally {
      setIsSaving(false)
    }
  }

  return (
    <div className="mt-1.5">
      {!showForm ? (
        <button
          onClick={() => setShowForm(true)}
          className="opacity-0 group-hover:opacity-100 transition-opacity"
          title={isSaved ? "Query saved" : "Save query"}
          aria-label="Save query"
        >
          <Star
            className={cn(
              "size-3.5",
              isSaved
                ? "fill-amber-400 text-amber-400"
                : "text-muted-foreground hover:text-amber-400"
            )}
          />
        </button>
      ) : (
        <div className="flex items-center gap-1.5">
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Query name…"
            autoFocus
            onKeyDown={(e) => {
              if (e.key === "Enter") handleSave()
              if (e.key === "Escape") setShowForm(false)
            }}
            className="h-6 rounded border border-border bg-background px-2 text-xs focus:outline-none focus:ring-1 focus:ring-ring/50"
          />
          <button
            onClick={handleSave}
            disabled={!name.trim() || isSaving}
            className="rounded bg-primary px-2 py-0.5 text-[10px] font-medium text-primary-foreground disabled:opacity-50"
          >
            {isSaving ? "…" : "Save"}
          </button>
          <button
            onClick={() => setShowForm(false)}
            className="text-[10px] text-muted-foreground hover:text-foreground"
          >
            Cancel
          </button>
        </div>
      )}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Message bubble
// ---------------------------------------------------------------------------

export function ChatMessageBubble({ message }: { message: ChatMessage }) {
  const isUser = message.role === "user"
  const [activeAction, setActiveAction] = useState<NLSuggestedAction | null>(null)
  const [expandedSources, setExpandedSources] = useState(false)

  async function handleActionConfirm(action: NLSuggestedAction) {
    const res = await fetch("/api/proxy/nl/actions/execute", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action_id: action.id, payload: action.payload }),
    })
    if (!res.ok) {
      const errData = await res.json().catch(() => ({}))
      throw new Error(errData.detail ?? "Action failed")
    }
    const data = await res.json()
    toast.success(data.status === "queued" ? "Action queued" : "Action applied", {
      description: action.label,
    })
    setActiveAction(null)
  }

  return (
    <>
      <div
        className={cn(
          "group flex items-start gap-2.5 px-4 py-1.5",
          isUser ? "flex-row-reverse" : "flex-row"
        )}
      >
        {/* Avatar */}
        {!isUser && (
          <div className="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
            <Sparkles className="size-3.5" />
          </div>
        )}

        <div
          className={cn(
            "flex max-w-[80%] flex-col gap-1",
            isUser ? "items-end" : "items-start"
          )}
        >
          {/* Label */}
          {!isUser && (
            <span className="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
              Apiloom Brain
            </span>
          )}

          {/* Bubble */}
          <div
            className={cn(
              "rounded-xl px-3 py-2 text-sm leading-relaxed",
              isUser
                ? "rounded-tr-sm bg-primary text-primary-foreground"
                : "rounded-tl-sm bg-muted text-foreground"
            )}
          >
            {message.content}
          </div>

          {/* Confidence pill (assistant only) */}
          {!isUser && message.confidence !== undefined && message.query_type && (
            <ConfidencePill
              confidence={message.confidence}
              queryType={message.query_type}
            />
          )}

          {/* Suggested actions */}
          {!isUser &&
            message.suggested_actions &&
            message.suggested_actions.length > 0 && (
              <div className="w-full space-y-1">
                <p className="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
                  Suggested actions
                </p>
                {message.suggested_actions.map((action) => (
                  <button
                    key={action.id}
                    onClick={() => setActiveAction(action)}
                    className="flex w-full items-center gap-2 rounded-lg border border-border bg-background px-2.5 py-1.5 text-left text-xs hover:bg-muted transition-colors"
                  >
                    <RiskDot level={action.risk_level} />
                    <span className="flex-1">{action.label}</span>
                    <ChevronRight className="size-3 shrink-0 text-muted-foreground" />
                  </button>
                ))}
              </div>
            )}

          {/* Sources */}
          {!isUser && message.sources && message.sources.length > 0 && (
            <div>
              <button
                onClick={() => setExpandedSources((prev) => !prev)}
                className="flex items-center gap-0.5 text-[10px] text-muted-foreground hover:text-foreground"
              >
                <ChevronDown
                  className={cn(
                    "size-3 transition-transform",
                    expandedSources ? "" : "-rotate-90"
                  )}
                />
                Sources ({message.sources.length})
              </button>
              {expandedSources && (
                <div className="mt-1 flex flex-wrap gap-1">
                  {message.sources.slice(0, 3).map((source, i) => (
                    <span
                      key={i}
                      className="rounded-md bg-muted/50 px-1.5 py-0.5 text-[10px] text-muted-foreground"
                    >
                      {source}
                    </span>
                  ))}
                  {message.sources.length > 3 && !expandedSources && (
                    <span className="text-[10px] text-muted-foreground">
                      +{message.sources.length - 3} more
                    </span>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Save button (assistant only) */}
          {!isUser && (
            <SaveButton messageId={message.id} isSaved={message.saved ?? false} />
          )}

          {/* Timestamp (visible on hover) */}
          <span className="text-[10px] text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">
            {formatTime(message.timestamp)}
          </span>
        </div>
      </div>

      {/* Action preview modal */}
      <ActionPreviewModal
        action={activeAction}
        onClose={() => setActiveAction(null)}
        onConfirm={handleActionConfirm}
      />
    </>
  )
}
