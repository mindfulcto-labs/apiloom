"use client"

import { Sparkles } from "lucide-react"
import { cn } from "@/lib/utils"
import type { ChatMessage } from "./chat-provider"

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
// Message bubble
// ---------------------------------------------------------------------------

function formatTime(date: Date): string {
  return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
}

export function ChatMessageBubble({ message }: { message: ChatMessage }) {
  const isUser = message.role === "user"

  return (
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

        {/* Sources */}
        {message.sources && message.sources.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {message.sources.map((source, i) => (
              <span
                key={i}
                className="rounded-md bg-muted/50 px-1.5 py-0.5 text-[10px] text-muted-foreground"
              >
                {source}
              </span>
            ))}
          </div>
        )}

        {/* Timestamp (visible on hover) */}
        <span className="text-[10px] text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">
          {formatTime(message.timestamp)}
        </span>
      </div>
    </div>
  )
}
