"use client"

import { useEffect, useRef, useState } from "react"
import { Clock, Sparkles, X } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { useChatContext } from "./chat-provider"
import { ChatMessageBubble, ChatMessageLoading } from "./chat-message"
import { ChatInput } from "./chat-input"
import { QueryHistoryPanel } from "./query-history-panel"

// ---------------------------------------------------------------------------
// Example prompts shown when chat is empty
// ---------------------------------------------------------------------------

const EXAMPLE_PROMPTS = [
  "What routes have the highest error rate?",
  "Show me consumers with expiring API keys",
  "Which backends are experiencing high latency?",
  "What changed in the last 24 hours?",
  "Are there any anomalies in traffic patterns?",
]

// ---------------------------------------------------------------------------
// Panel
// ---------------------------------------------------------------------------

export function ChatPanel() {
  const {
    messages,
    isOpen,
    isLoading,
    currentPage,
    closeChat,
    sendMessage,
  } = useChatContext()

  const scrollRef = useRef<HTMLDivElement>(null)
  const [showHistory, setShowHistory] = useState(false)

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    const el = scrollRef.current
    if (el) {
      el.scrollTop = el.scrollHeight
    }
  }, [messages, isLoading])

  function handleSelectQuery(question: string) {
    setShowHistory(false)
    sendMessage(question)
  }

  return (
    <>
      {/* Backdrop (mobile) */}
      {isOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/20 lg:hidden"
          onClick={closeChat}
          aria-hidden="true"
        />
      )}

      {/* Panel */}
      <aside
        className={cn(
          "fixed right-0 top-14 z-50 flex h-[calc(100vh-3.5rem)] w-[400px] flex-col",
          "border-l border-border bg-background shadow-lg",
          "transition-transform duration-300 ease-in-out",
          "lg:w-[480px]",
          isOpen ? "translate-x-0" : "translate-x-full"
        )}
        aria-label="Apiloom Brain chat"
        role="complementary"
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <div className="flex items-center gap-2">
            <div className="flex size-7 items-center justify-center rounded-full bg-primary/10 text-primary">
              <Sparkles className="size-4" />
            </div>
            <h2 className="font-heading text-sm font-semibold">
              Apiloom Brain
            </h2>
          </div>
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon-sm"
              onClick={() => setShowHistory((prev) => !prev)}
              title="Query history"
            >
              <Clock className="size-4" />
              <span className="sr-only">Query history</span>
            </Button>
            <Button variant="ghost" size="icon-sm" onClick={closeChat}>
              <X className="size-4" />
              <span className="sr-only">Close chat</span>
            </Button>
          </div>
        </div>

        {/* Messages (relative for history overlay positioning) */}
        <div ref={scrollRef} className="relative flex-1 overflow-y-auto py-3">
          {messages.length === 0 && !isLoading ? (
            <EmptyState onPromptClick={sendMessage} />
          ) : (
            <>
              {messages.map((msg) => (
                <ChatMessageBubble key={msg.id} message={msg} />
              ))}
              {isLoading && <ChatMessageLoading />}
            </>
          )}

          {/* History overlay */}
          {showHistory && (
            <QueryHistoryPanel
              onClose={() => setShowHistory(false)}
              onSelectQuery={handleSelectQuery}
            />
          )}
        </div>

        {/* Context hint */}
        <div className="px-4 pb-1">
          <span className="text-[11px] text-muted-foreground">
            Asking about: {currentPage}
          </span>
        </div>

        {/* Input */}
        <ChatInput onSend={sendMessage} isLoading={isLoading} />
      </aside>
    </>
  )
}

// ---------------------------------------------------------------------------
// Empty state with example prompts
// ---------------------------------------------------------------------------

function EmptyState({
  onPromptClick,
}: {
  onPromptClick: (text: string) => void
}) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-6 px-6">
      <div className="flex flex-col items-center gap-2 text-center">
        <div className="flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
          <Sparkles className="size-6" />
        </div>
        <h3 className="font-heading text-sm font-semibold">
          Ask Apiloom Brain
        </h3>
        <p className="text-xs text-muted-foreground">
          Ask questions about your API infrastructure. I can analyze routes,
          backends, consumers, traffic, and more.
        </p>
      </div>

      <div className="flex w-full flex-col gap-2">
        {EXAMPLE_PROMPTS.map((prompt) => (
          <button
            key={prompt}
            onClick={() => onPromptClick(prompt)}
            className={cn(
              "w-full rounded-lg border border-border bg-background px-3 py-2.5 text-left text-xs",
              "text-muted-foreground transition-colors",
              "hover:border-primary/30 hover:bg-muted hover:text-foreground"
            )}
          >
            {prompt}
          </button>
        ))}
      </div>

      <p className="text-[10px] text-muted-foreground">
        Press{" "}
        <kbd className="rounded border border-border bg-muted px-1 py-0.5 text-[10px] font-mono">
          Cmd+.
        </kbd>{" "}
        to toggle chat
      </p>
    </div>
  )
}
