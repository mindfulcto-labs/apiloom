"use client"

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"
import { usePathname } from "next/navigation"
import { apiClient } from "@/lib/api/client"
import type {
  NLQueryHistoryEntry,
  NLSavedQuery,
  NLSuggestedAction,
} from "@/lib/api/types"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface ChatMessage {
  id: string
  role: "user" | "assistant"
  content: string
  timestamp: Date
  sources?: string[]
  // Extended fields for NL interface (Plan 03)
  turn_id?: string
  suggested_actions?: NLSuggestedAction[]
  confidence?: number
  query_type?: "graph" | "metric" | "hybrid"
  saved?: boolean
}

interface ChatContextValue {
  messages: ChatMessage[]
  isOpen: boolean
  isLoading: boolean
  currentPage: string
  toggleChat: () => void
  closeChat: () => void
  sendMessage: (text: string) => Promise<void>
  clearMessages: () => void
  saveMessage: (messageId: string, name: string) => Promise<void>
  history: NLQueryHistoryEntry[]
  savedQueries: NLSavedQuery[]
  loadHistory: () => void
}

const ChatContext = createContext<ChatContextValue | null>(null)

// ---------------------------------------------------------------------------
// localStorage helpers
// ---------------------------------------------------------------------------

const MAX_HISTORY = 50

function getHistoryKey(orgId: string): string {
  return `apiloom:nl:history:${orgId}`
}

function getSavedKey(orgId: string): string {
  return `apiloom:nl:saved:${orgId}`
}

function loadLocalHistory(orgId: string): NLQueryHistoryEntry[] {
  if (typeof window === "undefined") return []
  try {
    const raw = localStorage.getItem(getHistoryKey(orgId)) ?? "[]"
    return JSON.parse(raw) as NLQueryHistoryEntry[]
  } catch {
    return []
  }
}

function saveLocalHistory(orgId: string, entries: NLQueryHistoryEntry[]): void {
  try {
    localStorage.setItem(getHistoryKey(orgId), JSON.stringify(entries))
  } catch {
    // localStorage may be unavailable
  }
}

function loadLocalSaved(orgId: string): NLSavedQuery[] {
  if (typeof window === "undefined") return []
  try {
    const raw = localStorage.getItem(getSavedKey(orgId)) ?? "[]"
    return JSON.parse(raw) as NLSavedQuery[]
  } catch {
    return []
  }
}

function saveLocalSavedQuery(orgId: string, query: NLSavedQuery): NLSavedQuery[] {
  const existing = loadLocalSaved(orgId)
  const updated = [query, ...existing]
  try {
    localStorage.setItem(getSavedKey(orgId), JSON.stringify(updated))
  } catch {
    // localStorage may be unavailable
  }
  return updated
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function generateId(): string {
  return `msg_${Date.now()}_${Math.random().toString(36).slice(2, 9)}`
}

/** Derive a human-readable page name from a pathname. */
function pageNameFromPath(pathname: string): string {
  const segments = pathname.replace(/^\/portal\/?/, "").split("/").filter(Boolean)
  if (segments.length === 0) return "Dashboard"
  return segments
    .map((s) => s.charAt(0).toUpperCase() + s.slice(1).replace(/-/g, " "))
    .join(" / ")
}

// ---------------------------------------------------------------------------
// Provider
// ---------------------------------------------------------------------------

export function ChatProvider({ children }: { children: ReactNode }) {
  const pathname = usePathname()
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [isOpen, setIsOpen] = useState(false)
  const [isLoading, setIsLoading] = useState(false)
  const [history, setHistory] = useState<NLQueryHistoryEntry[]>([])
  const [savedQueries, setSavedQueries] = useState<NLSavedQuery[]>([])

  // Derive org ID from auth store (use "default" as fallback for pre-auth).
  const orgId = "default"

  const currentPage = pageNameFromPath(pathname)

  const toggleChat = useCallback(() => setIsOpen((prev) => !prev), [])
  const closeChat = useCallback(() => setIsOpen(false), [])
  const clearMessages = useCallback(() => setMessages([]), [])

  // Load history and saved queries from localStorage on mount.
  const loadHistory = useCallback(() => {
    setHistory(loadLocalHistory(orgId))
    setSavedQueries(loadLocalSaved(orgId))
  }, [orgId])

  useEffect(() => {
    loadHistory()
  }, [loadHistory])

  const sendMessage = useCallback(
    async (text: string) => {
      const trimmed = text.trim()
      if (!trimmed) return

      const userMsg: ChatMessage = {
        id: generateId(),
        role: "user",
        content: trimmed,
        timestamp: new Date(),
      }

      setMessages((prev) => [...prev, userMsg])
      setIsLoading(true)

      // Find turn_id from last assistant message for multi-turn threading.
      let turnId: string | undefined
      setMessages((prev) => {
        const lastAssistant = [...prev].reverse().find((m) => m.role === "assistant")
        if (lastAssistant?.turn_id) {
          turnId = lastAssistant.turn_id
        }
        return prev
      })

      try {
        const response = await apiClient.nl.query({
          question: trimmed,
          context: { page: pathname },
          turn_id: turnId,
        })

        const assistantMsg: ChatMessage = {
          id: generateId(),
          role: "assistant",
          content: response.answer,
          timestamp: new Date(),
          sources: response.sources,
          turn_id: response.turn_id,
          suggested_actions: response.suggested_actions,
          confidence: response.confidence,
          query_type: response.query_type,
        }

        setMessages((prev) => [...prev, assistantMsg])

        // Persist to localStorage history.
        const historyEntry: NLQueryHistoryEntry = {
          id: generateId(),
          question: trimmed,
          answer: response,
          created_at: new Date().toISOString(),
        }
        const existing = loadLocalHistory(orgId)
        const updated = [historyEntry, ...existing].slice(0, MAX_HISTORY)
        saveLocalHistory(orgId, updated)
        setHistory(updated)
      } catch (err) {
        const errorMsg: ChatMessage = {
          id: generateId(),
          role: "assistant",
          content:
            err instanceof Error
              ? `Sorry, I encountered an error: ${err.message}`
              : "Sorry, something went wrong. Please try again.",
          timestamp: new Date(),
        }
        setMessages((prev) => [...prev, errorMsg])
      } finally {
        setIsLoading(false)
      }
    },
    [pathname, orgId]
  )

  const saveMessage = useCallback(
    async (messageId: string, name: string) => {
      // Find the question before this assistant message.
      let question = ""
      setMessages((prev) => {
        const idx = prev.findIndex((m) => m.id === messageId)
        if (idx > 0) {
          const prevMsg = prev[idx - 1]
          if (prevMsg.role === "user") {
            question = prevMsg.content
          }
        }
        return prev
      })

      if (!question) return

      try {
        const saved = await apiClient.nl.saveQuery({ name, question })
        // Also persist to localStorage.
        const updated = saveLocalSavedQuery(orgId, saved)
        setSavedQueries(updated)

        // Mark message as saved.
        setMessages((prev) =>
          prev.map((m) => (m.id === messageId ? { ...m, saved: true } : m))
        )
      } catch {
        // Silently fail — toast shown by caller
      }
    },
    [orgId]
  )

  // Keyboard shortcut: Cmd+. (Mac) or Ctrl+. to toggle chat.
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === "." && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        toggleChat()
      }
    }
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [toggleChat])

  return (
    <ChatContext.Provider
      value={{
        messages,
        isOpen,
        isLoading,
        currentPage,
        toggleChat,
        closeChat,
        sendMessage,
        clearMessages,
        saveMessage,
        history,
        savedQueries,
        loadHistory,
      }}
    >
      {children}
    </ChatContext.Provider>
  )
}

// ---------------------------------------------------------------------------
// Hook
// ---------------------------------------------------------------------------

export function useChatContext(): ChatContextValue {
  const ctx = useContext(ChatContext)
  if (!ctx) {
    throw new Error("useChatContext must be used within a ChatProvider")
  }
  return ctx
}
