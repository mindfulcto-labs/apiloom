"use client"

import * as React from "react"
import { AlertCircle, Check, Copy } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"

// ---------------------------------------------------------------------------
// JSON Editor — syntax-highlighted textarea with validation
// ---------------------------------------------------------------------------

interface JsonEditorProps {
  value: Record<string, unknown>
  onChange: (value: Record<string, unknown>) => void
  readOnly?: boolean
}

export function JsonEditor({ value, onChange, readOnly }: JsonEditorProps) {
  const [text, setText] = React.useState(() =>
    JSON.stringify(value, null, 2)
  )
  const [error, setError] = React.useState<string | null>(null)
  const [copied, setCopied] = React.useState(false)

  // Sync external value changes into textarea
  React.useEffect(() => {
    setText(JSON.stringify(value, null, 2))
    setError(null)
  }, [value])

  function handleChange(e: React.ChangeEvent<HTMLTextAreaElement>) {
    const raw = e.target.value
    setText(raw)

    try {
      const parsed = JSON.parse(raw)
      setError(null)
      onChange(parsed)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  async function handleCopy() {
    await navigator.clipboard.writeText(text)
    setCopied(true)
    toast.success("JSON copied to clipboard")
    setTimeout(() => setCopied(false), 2000)
  }

  const lineCount = text.split("\n").length

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          {error ? (
            <div className="flex items-center gap-1.5 text-xs text-destructive">
              <AlertCircle className="h-3 w-3" />
              Invalid JSON: {error}
            </div>
          ) : (
            <div className="text-xs text-muted-foreground">
              {lineCount} lines
            </div>
          )}
        </div>
        <Button
          variant="ghost"
          size="sm"
          onClick={handleCopy}
          className="h-7 text-xs"
        >
          {copied ? (
            <Check className="mr-1 h-3 w-3" />
          ) : (
            <Copy className="mr-1 h-3 w-3" />
          )}
          {copied ? "Copied" : "Copy"}
        </Button>
      </div>

      <textarea
        value={text}
        onChange={handleChange}
        readOnly={readOnly}
        spellCheck={false}
        className="min-h-[400px] w-full resize-y rounded-md border border-input bg-muted/50 p-4 font-mono text-sm leading-relaxed text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
      />
    </div>
  )
}
