"use client"

import { useCallback, useEffect, useRef, useState } from "react"
import { useRouter } from "next/navigation"
import { Command } from "cmdk"
import { Loader2, Search, ChevronRight, Sparkles, ArrowUpRight } from "lucide-react"
import { toast } from "sonner"
import { useCommandPalette } from "./command-palette-provider"
import { ActionPreviewModal } from "./action-preview-modal"
import type { NLQueryResponse, NLSuggestedAction } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// localStorage history helpers
// ---------------------------------------------------------------------------

const MAX_HISTORY = 50

interface HistoryEntry {
  id: string
  question: string
  created_at: string
}

function loadHistory(): HistoryEntry[] {
  if (typeof window === "undefined") return []
  try {
    const raw = localStorage.getItem("apiloom:nl:history") ?? "[]"
    return JSON.parse(raw) as HistoryEntry[]
  } catch {
    return []
  }
}

function saveToHistory(question: string): void {
  try {
    const entries = loadHistory()
    const newEntry: HistoryEntry = {
      id: `h_${Date.now()}`,
      question,
      created_at: new Date().toISOString(),
    }
    const updated = [newEntry, ...entries].slice(0, MAX_HISTORY)
    localStorage.setItem("apiloom:nl:history", JSON.stringify(updated))
  } catch {
    // localStorage may be unavailable in some environments
  }
}

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface EntityResult {
  id: string
  name: string
  type: "route" | "consumer"
  path: string
}

type PaletteMode = "idle" | "search" | "nl-loading" | "nl-answer"

// ---------------------------------------------------------------------------
// Risk dot helper
// ---------------------------------------------------------------------------

function RiskDot({ level }: { level: NLSuggestedAction["risk_level"] }) {
  const color =
    level === "low"
      ? "bg-green-500"
      : level === "medium"
        ? "bg-amber-500"
        : "bg-red-500"
  return <span className={`inline-block size-2 rounded-full shrink-0 ${color}`} />
}

// ---------------------------------------------------------------------------
// ConfidenceBadge helper
// ---------------------------------------------------------------------------

function ConfidenceBadge({ confidence, queryType }: { confidence: number; queryType: string }) {
  const pct = Math.round(confidence * 100)
  const color =
    pct >= 80
      ? "text-green-600 dark:text-green-400"
      : pct >= 50
        ? "text-amber-600 dark:text-amber-400"
        : "text-red-600 dark:text-red-400"
  return (
    <span className={`text-xs font-medium ${color}`}>
      {pct}% · {queryType} query
    </span>
  )
}

// ---------------------------------------------------------------------------
// CommandPalette
// ---------------------------------------------------------------------------

export function CommandPalette() {
  const { isOpen, close, prefill } = useCommandPalette()
  const router = useRouter()

  const [inputValue, setInputValue] = useState("")
  const [mode, setMode] = useState<PaletteMode>("idle")
  const [entities, setEntities] = useState<EntityResult[]>([])
  const [nlResult, setNlResult] = useState<NLQueryResponse | null>(null)
  const [nlError, setNlError] = useState<string | null>(null)
  const [turnId, setTurnId] = useState<string | null>(null)
  const [activeAction, setActiveAction] = useState<NLSuggestedAction | null>(null)
  const [history, setHistory] = useState<HistoryEntry[]>([])
  const [expandedAnswer, setExpandedAnswer] = useState(false)
  const [expandedSources, setExpandedSources] = useState(false)

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const abortRef = useRef<AbortController | null>(null)

  // Load history when palette opens.
  useEffect(() => {
    if (isOpen) {
      setHistory(loadHistory())
    }
  }, [isOpen])

  // Apply prefill when palette opens with a pre-filled query.
  useEffect(() => {
    if (isOpen && prefill) {
      setInputValue(prefill)
    }
  }, [isOpen, prefill])

  // Reset state when closed.
  useEffect(() => {
    if (!isOpen) {
      setInputValue("")
      setMode("idle")
      setEntities([])
      setNlResult(null)
      setNlError(null)
      setExpandedAnswer(false)
      setExpandedSources(false)
    }
  }, [isOpen])

  // Entity search: debounced on input change.
  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current)
    if (abortRef.current) abortRef.current.abort()

    const trimmed = inputValue.trim()

    if (!trimmed) {
      setMode("idle")
      setEntities([])
      return
    }

    // Short text -> entity search mode
    setMode("search")

    debounceRef.current = setTimeout(async () => {
      const controller = new AbortController()
      abortRef.current = controller

      try {
        const [routeRes, consumerRes] = await Promise.all([
          fetch(`/api/proxy/routes?q=${encodeURIComponent(trimmed)}&limit=5`, {
            signal: controller.signal,
          }),
          fetch(`/api/proxy/consumers?q=${encodeURIComponent(trimmed)}&limit=5`, {
            signal: controller.signal,
          }),
        ])

        const results: EntityResult[] = []

        if (routeRes.ok) {
          const data = await routeRes.json()
          const routes = data.data ?? data
          for (const r of routes) {
            results.push({ id: r.id, name: r.name, type: "route", path: `/portal/routes/${r.id}` })
          }
        }
        if (consumerRes.ok) {
          const data = await consumerRes.json()
          const consumers = data.data ?? data
          for (const c of consumers) {
            results.push({ id: c.id, name: c.name, type: "consumer", path: `/portal/consumers/${c.id}` })
          }
        }

        setEntities(results)
      } catch (e) {
        if ((e as Error).name !== "AbortError") {
          setEntities([])
        }
      }
    }, 300)
  }, [inputValue])

  const runNLQuery = useCallback(async (question: string) => {
    const trimmed = question.trim()
    if (!trimmed) return

    setMode("nl-loading")
    setNlResult(null)
    setNlError(null)

    try {
      const body: Record<string, unknown> = { question: trimmed }
      if (turnId) body.turn_id = turnId

      const res = await fetch("/api/proxy/nl/query", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      })

      if (!res.ok) {
        const errData = await res.json().catch(() => ({}))
        setNlError(errData.detail ?? "Something went wrong — try again")
        setMode("nl-answer")
        return
      }

      const data: NLQueryResponse = await res.json()
      setNlResult(data)
      setTurnId(data.turn_id)
      setMode("nl-answer")
      saveToHistory(trimmed)
      setHistory(loadHistory())
    } catch {
      setNlError("Network error — please try again")
      setMode("nl-answer")
    }
  }, [turnId])

  const handleSelect = useCallback((path: string) => {
    router.push(path)
    close()
  }, [router, close])

  const handleActionConfirm = useCallback(async (action: NLSuggestedAction) => {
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
    close()
  }, [close])

  if (!isOpen) return null

  const trimmedInput = inputValue.trim()
  const recentHistory = history.slice(0, 5)

  return (
    <>
      <div
        className="fixed inset-0 z-50 bg-black/50 backdrop-blur-sm"
        onClick={close}
        aria-hidden="true"
      />

      <div
        className="fixed left-1/2 top-[15%] z-50 w-full max-w-2xl -translate-x-1/2 rounded-xl border border-border bg-background shadow-2xl"
        role="dialog"
        aria-modal="true"
        aria-label="Command palette"
      >
        <Command
          className="flex flex-col overflow-hidden"
          onKeyDown={(e) => {
            if (e.key === "Escape") {
              e.preventDefault()
              close()
            }
          }}
          shouldFilter={false}
        >
          {/* Input */}
          <div className="flex items-center gap-2 border-b border-border px-4 py-3">
            <Search className="size-4 shrink-0 text-muted-foreground" />
            <Command.Input
              value={inputValue}
              onValueChange={setInputValue}
              placeholder="Search entities or ask a question…"
              aria-label="Search entities or ask a question"
              className="flex-1 bg-transparent text-sm outline-none placeholder:text-muted-foreground"
              onKeyDown={(e) => {
                if (e.key === "Enter" && trimmedInput) {
                  e.preventDefault()
                  runNLQuery(trimmedInput)
                }
              }}
            />
            {mode === "nl-loading" && (
              <Loader2 className="size-4 shrink-0 animate-spin text-muted-foreground" />
            )}
            <kbd className="rounded border border-border bg-muted px-1.5 py-0.5 text-[10px] font-mono text-muted-foreground">
              ESC
            </kbd>
          </div>

          <Command.List className="max-h-[500px] overflow-y-auto p-2">
            {/* Idle mode: recent history + quick actions */}
            {mode === "idle" && (
              <>
                {recentHistory.length > 0 && (
                  <Command.Group heading="Recent queries">
                    {recentHistory.map((entry) => (
                      <Command.Item
                        key={entry.id}
                        onSelect={() => {
                          setInputValue(entry.question)
                          runNLQuery(entry.question)
                        }}
                        className="flex cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-sm hover:bg-muted aria-selected:bg-muted"
                      >
                        <Sparkles className="size-3.5 shrink-0 text-muted-foreground" />
                        <span className="truncate text-muted-foreground">{entry.question}</span>
                      </Command.Item>
                    ))}
                  </Command.Group>
                )}

                <Command.Group heading="Quick navigation">
                  {[
                    { label: "Go to Dashboard", path: "/portal/dashboard" },
                    { label: "Go to Routes", path: "/portal/routes" },
                    { label: "Go to Consumers", path: "/portal/consumers" },
                    { label: "Go to Intelligence Graph", path: "/portal/intelligence" },
                  ].map((item) => (
                    <Command.Item
                      key={item.path}
                      onSelect={() => handleSelect(item.path)}
                      className="flex cursor-pointer items-center justify-between rounded-lg px-3 py-2 text-sm hover:bg-muted aria-selected:bg-muted"
                    >
                      <span>{item.label}</span>
                      <ArrowUpRight className="size-3.5 text-muted-foreground" />
                    </Command.Item>
                  ))}
                </Command.Group>
              </>
            )}

            {/* Search mode: entity results */}
            {mode === "search" && (
              <>
                {entities.length > 0 && (
                  <>
                    {entities.filter((e) => e.type === "route").length > 0 && (
                      <Command.Group heading="Routes">
                        {entities
                          .filter((e) => e.type === "route")
                          .map((e) => (
                            <Command.Item
                              key={e.id}
                              onSelect={() => handleSelect(e.path)}
                              className="flex cursor-pointer items-center justify-between rounded-lg px-3 py-2 text-sm hover:bg-muted aria-selected:bg-muted"
                            >
                              <span>{e.name}</span>
                              <ChevronRight className="size-3.5 text-muted-foreground" />
                            </Command.Item>
                          ))}
                      </Command.Group>
                    )}
                    {entities.filter((e) => e.type === "consumer").length > 0 && (
                      <Command.Group heading="Consumers">
                        {entities
                          .filter((e) => e.type === "consumer")
                          .map((e) => (
                            <Command.Item
                              key={e.id}
                              onSelect={() => handleSelect(e.path)}
                              className="flex cursor-pointer items-center justify-between rounded-lg px-3 py-2 text-sm hover:bg-muted aria-selected:bg-muted"
                            >
                              <span>{e.name}</span>
                              <ChevronRight className="size-3.5 text-muted-foreground" />
                            </Command.Item>
                          ))}
                      </Command.Group>
                    )}
                  </>
                )}

                {/* "Ask AI" prompt at the bottom */}
                <Command.Group>
                  <Command.Item
                    onSelect={() => runNLQuery(trimmedInput)}
                    className="flex cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-sm text-primary hover:bg-muted aria-selected:bg-muted"
                  >
                    <Sparkles className="size-3.5 shrink-0" />
                    <span>→ Ask AI: {trimmedInput}</span>
                  </Command.Item>
                </Command.Group>
              </>
            )}

            {/* NL loading */}
            {mode === "nl-loading" && (
              <div className="flex items-center gap-2 px-3 py-8 text-sm text-muted-foreground">
                <Loader2 className="size-4 animate-spin" />
                <span>Thinking…</span>
              </div>
            )}

            {/* NL answer */}
            {mode === "nl-answer" && (
              <div className="space-y-3 px-1 py-2">
                {nlError ? (
                  <p className="px-2 text-sm text-destructive">{nlError}</p>
                ) : nlResult ? (
                  <>
                    {/* Answer text */}
                    <div className="rounded-lg bg-muted/50 px-3 py-2.5">
                      <ConfidenceBadge
                        confidence={nlResult.confidence}
                        queryType={nlResult.query_type}
                      />
                      <p className="mt-1 text-sm leading-relaxed">
                        {expandedAnswer
                          ? nlResult.answer
                          : nlResult.answer.slice(0, 200)}
                        {nlResult.answer.length > 200 && (
                          <button
                            onClick={() => setExpandedAnswer((prev) => !prev)}
                            className="ml-1 text-xs font-medium text-primary hover:underline"
                          >
                            {expandedAnswer ? "Show less" : "Read more"}
                          </button>
                        )}
                      </p>
                    </div>

                    {/* Sources */}
                    {nlResult.sources && nlResult.sources.length > 0 && (
                      <div className="px-1">
                        <button
                          onClick={() => setExpandedSources((prev) => !prev)}
                          className="text-xs font-medium text-muted-foreground hover:text-foreground"
                        >
                          {expandedSources ? "Hide" : "Show"} sources (
                          {nlResult.sources.length})
                        </button>
                        {expandedSources && (
                          <div className="mt-1 flex flex-wrap gap-1">
                            {nlResult.sources
                              .slice(0, expandedSources ? undefined : 3)
                              .map((s) => (
                                <span
                                  key={s}
                                  className="rounded-md bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                                >
                                  {s}
                                </span>
                              ))}
                          </div>
                        )}
                      </div>
                    )}

                    {/* Suggested actions */}
                    {nlResult.suggested_actions.length > 0 && (
                      <div className="px-1">
                        <p className="mb-1.5 text-xs font-medium text-muted-foreground">
                          Suggested actions
                        </p>
                        <div className="space-y-1">
                          {nlResult.suggested_actions.map((action) => (
                            <button
                              key={action.id}
                              onClick={() => setActiveAction(action)}
                              className="flex w-full items-center gap-2 rounded-lg border border-border bg-background px-3 py-2 text-left text-sm hover:bg-muted transition-colors"
                            >
                              <RiskDot level={action.risk_level} />
                              <span className="flex-1">{action.label}</span>
                              <ChevronRight className="size-3.5 shrink-0 text-muted-foreground" />
                            </button>
                          ))}
                        </div>
                      </div>
                    )}
                  </>
                ) : null}
              </div>
            )}
          </Command.List>

          {/* Footer hint */}
          <div className="border-t border-border px-4 py-2">
            <p className="text-[10px] text-muted-foreground">
              Press{" "}
              <kbd className="rounded border border-border bg-muted px-1 py-0.5 font-mono">
                Enter
              </kbd>{" "}
              to ask AI ·{" "}
              <kbd className="rounded border border-border bg-muted px-1 py-0.5 font-mono">
                Esc
              </kbd>{" "}
              to close
            </p>
          </div>
        </Command>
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
