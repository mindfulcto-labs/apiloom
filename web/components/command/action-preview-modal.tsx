"use client"

import { useState } from "react"
import { AlertTriangle, Loader2, X } from "lucide-react"
import { toast } from "sonner"
import type { NLSuggestedAction } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

interface ActionPreviewModalProps {
  action: NLSuggestedAction | null
  onClose: () => void
  onConfirm: (action: NLSuggestedAction) => Promise<void>
}

// ---------------------------------------------------------------------------
// Risk badge
// ---------------------------------------------------------------------------

function RiskBadge({ level }: { level: NLSuggestedAction["risk_level"] }) {
  const styles =
    level === "low"
      ? "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400"
      : level === "medium"
        ? "bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-400"
        : "bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400"

  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ${styles}`}
    >
      {level === "high" && <AlertTriangle className="size-3" />}
      {level.charAt(0).toUpperCase() + level.slice(1)} risk
    </span>
  )
}

// ---------------------------------------------------------------------------
// JSON formatter
// ---------------------------------------------------------------------------

function JSONBlock({ data }: { data: Record<string, unknown> }) {
  return (
    <pre className="overflow-auto rounded-md bg-muted p-3 text-xs leading-relaxed text-foreground">
      {JSON.stringify(data, null, 2)}
    </pre>
  )
}

// ---------------------------------------------------------------------------
// ActionPreviewModal
// ---------------------------------------------------------------------------

export function ActionPreviewModal({
  action,
  onClose,
  onConfirm,
}: ActionPreviewModalProps) {
  const [confirmText, setConfirmText] = useState("")
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (!action) return null

  const isHighRisk = action.risk_level === "high"
  const confirmEnabled = !isHighRisk || confirmText === "CONFIRM"

  async function handleConfirm() {
    if (!confirmEnabled || isLoading || !action) return

    const currentAction = action
    setIsLoading(true)
    setError(null)

    try {
      await onConfirm(currentAction)
      toast.success("Action applied", { description: currentAction.label })
      setConfirmText("")
      onClose()
    } catch (e) {
      const msg =
        e instanceof Error ? e.message : "Something went wrong — please try again"
      setError(msg)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <>
      {/* Backdrop */}
      <div
        className="fixed inset-0 z-[60] bg-black/60 backdrop-blur-sm"
        onClick={onClose}
        aria-hidden="true"
      />

      {/* Modal */}
      <div
        className="fixed left-1/2 top-1/2 z-[70] w-full max-w-2xl -translate-x-1/2 -translate-y-1/2 rounded-xl border border-border bg-background shadow-2xl"
        role="dialog"
        aria-modal="true"
        aria-label={`Preview action: ${action.label}`}
      >
        {/* Header */}
        <div className="flex items-start justify-between gap-4 border-b border-border px-5 py-4">
          <div className="space-y-1">
            <h2 className="text-sm font-semibold">{action.label}</h2>
            <RiskBadge level={action.risk_level} />
          </div>
          <button
            onClick={onClose}
            className="shrink-0 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
            aria-label="Close"
          >
            <X className="size-4" />
          </button>
        </div>

        {/* Body: diff view */}
        <div className="space-y-4 px-5 py-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <p className="mb-1.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                Before
              </p>
              <JSONBlock data={action.undo_payload as Record<string, unknown>} />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-semibold uppercase tracking-wider text-primary">
                After
              </p>
              <JSONBlock data={action.payload as Record<string, unknown>} />
            </div>
          </div>

          {/* High-risk confirmation gate */}
          {isHighRisk && (
            <div className="rounded-lg border border-red-200 bg-red-50 p-3 dark:border-red-900/50 dark:bg-red-950/20">
              <p className="mb-2 text-xs font-medium text-red-700 dark:text-red-400">
                This is a high-risk action. Type{" "}
                <span className="font-mono font-bold">CONFIRM</span> to proceed.
              </p>
              <input
                type="text"
                value={confirmText}
                onChange={(e) => setConfirmText(e.target.value)}
                placeholder="Type CONFIRM"
                autoFocus
                className="w-full rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm font-mono placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-red-400 dark:border-red-800 dark:bg-background"
              />
            </div>
          )}

          {/* Inline error */}
          {error && (
            <p className="rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive">
              {error}
            </p>
          )}
        </div>

        {/* Footer */}
        <div className="flex justify-end gap-2 border-t border-border px-5 py-3">
          <button
            onClick={onClose}
            disabled={isLoading}
            className="rounded-md px-4 py-1.5 text-sm text-muted-foreground hover:bg-muted disabled:opacity-50"
          >
            Cancel
          </button>
          <button
            onClick={handleConfirm}
            disabled={!confirmEnabled || isLoading}
            className="flex items-center gap-1.5 rounded-md bg-primary px-4 py-1.5 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isLoading && <Loader2 className="size-3.5 animate-spin" />}
            {isLoading ? "Applying…" : "Confirm"}
          </button>
        </div>
      </div>
    </>
  )
}
