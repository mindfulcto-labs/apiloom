"use client"

import { useRef, useState, type KeyboardEvent } from "react"
import { ArrowUp } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

interface ChatInputProps {
  onSend: (text: string) => void
  isLoading: boolean
}

export function ChatInput({ onSend, isLoading }: ChatInputProps) {
  const [value, setValue] = useState("")
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  function handleSend() {
    const trimmed = value.trim()
    if (!trimmed || isLoading) return
    onSend(trimmed)
    setValue("")
    // Reset textarea height
    if (textareaRef.current) {
      textareaRef.current.style.height = "auto"
    }
  }

  function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  function handleInput() {
    const el = textareaRef.current
    if (!el) return
    el.style.height = "auto"
    // Max 4 lines (~80px)
    el.style.height = `${Math.min(el.scrollHeight, 80)}px`
  }

  const hasContent = value.trim().length > 0

  return (
    <div className="flex items-end gap-2 border-t border-border p-3">
      <textarea
        ref={textareaRef}
        value={value}
        onChange={(e) => {
          setValue(e.target.value)
          handleInput()
        }}
        onKeyDown={handleKeyDown}
        placeholder="Ask Apiloom Brain..."
        disabled={isLoading}
        rows={1}
        className={cn(
          "flex-1 resize-none rounded-lg border border-border bg-background px-3 py-2 text-sm",
          "placeholder:text-muted-foreground",
          "focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring/50",
          "disabled:cursor-not-allowed disabled:opacity-50"
        )}
      />
      <Button
        size="icon-sm"
        onClick={handleSend}
        disabled={!hasContent || isLoading}
        className="shrink-0"
      >
        <ArrowUp className="size-4" />
        <span className="sr-only">Send message</span>
      </Button>
    </div>
  )
}
