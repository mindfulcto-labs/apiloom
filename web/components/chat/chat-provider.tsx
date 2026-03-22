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

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface ChatMessage {
  id: string
  role: "user" | "assistant"
  content: string
  timestamp: Date
  sources?: string[]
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
}

const ChatContext = createContext<ChatContextValue | null>(null)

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

  const currentPage = pageNameFromPath(pathname)

  const toggleChat = useCallback(() => setIsOpen((prev) => !prev), [])
  const closeChat = useCallback(() => setIsOpen(false), [])
  const clearMessages = useCallback(() => setMessages([]), [])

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

      try {
        const response = await apiClient.graph.query({
          query: trimmed,
          context: { page: pathname },
        })

        const assistantMsg: ChatMessage = {
          id: generateId(),
          role: "assistant",
          content: response.answer,
          timestamp: new Date(),
          sources: response.sources,
        }

        setMessages((prev) => [...prev, assistantMsg])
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
    [pathname]
  )

  // Keyboard shortcut: Cmd+. (Mac) or Ctrl+. to toggle chat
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
