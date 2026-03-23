"use client"

import { useEffect, useRef } from "react"
import { usePathname } from "next/navigation"
import { X, ExternalLink } from "lucide-react"
import { Button } from "@/components/ui/button"
import { getHelpContent } from "./help-content"

type HelpPanelProps = {
  open: boolean
  onClose: () => void
  onRestartTour?: () => void
}

export function HelpPanel({ open, onClose, onRestartTour }: HelpPanelProps) {
  const pathname = usePathname()
  const panelRef = useRef<HTMLDivElement>(null)
  const content = getHelpContent(pathname)

  // Close on Escape
  useEffect(() => {
    if (!open) return
    function handleKey(e: KeyboardEvent) {
      if (e.key === "Escape") onClose()
    }
    document.addEventListener("keydown", handleKey)
    return () => document.removeEventListener("keydown", handleKey)
  }, [open, onClose])

  return (
    <>
      {/* Backdrop */}
      {open && (
        <div
          className="fixed inset-0 z-40 bg-black/20"
          onClick={onClose}
          aria-hidden="true"
        />
      )}

      {/* Panel */}
      <div
        ref={panelRef}
        className={`fixed right-0 top-0 z-50 h-full w-80 border-l border-border bg-background shadow-xl transition-transform duration-200 ease-in-out ${
          open ? "translate-x-0" : "translate-x-full"
        }`}
        role="dialog"
        aria-label="Help panel"
        aria-hidden={!open}
      >
        <div className="flex h-full flex-col">
          {/* Header */}
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h2 className="text-sm font-semibold">{content.title}</h2>
            <Button
              variant="ghost"
              size="icon-sm"
              onClick={onClose}
              aria-label="Close help panel"
            >
              <X className="size-4" />
            </Button>
          </div>

          {/* Body */}
          <div className="flex-1 overflow-y-auto px-4 py-4 space-y-5">
            <p className="text-sm text-muted-foreground leading-relaxed">
              {content.description}
            </p>

            <div>
              <h3 className="text-xs font-medium uppercase tracking-wider text-muted-foreground mb-2">
                Tips
              </h3>
              <ol className="space-y-2">
                {content.tips.map((tip, i) => (
                  <li key={i} className="flex gap-2 text-sm leading-relaxed">
                    <span className="shrink-0 text-muted-foreground">
                      {i + 1}.
                    </span>
                    <span>{tip}</span>
                  </li>
                ))}
              </ol>
            </div>

            {content.docsLink && (
              <a
                href={content.docsLink}
                className="inline-flex items-center gap-1.5 text-sm text-primary hover:underline"
              >
                <ExternalLink className="size-3.5" />
                View Documentation
              </a>
            )}
          </div>

          {/* Footer */}
          <div className="border-t border-border px-4 py-3 space-y-2">
            {onRestartTour && (
              <Button
                variant="outline"
                size="sm"
                className="w-full"
                onClick={() => {
                  onRestartTour()
                  onClose()
                }}
              >
                Restart Onboarding Tour
              </Button>
            )}
            <div className="flex flex-col gap-1">
              <a
                href="/docs"
                className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
              >
                <ExternalLink className="size-3" />
                Documentation
              </a>
              <a
                href="/docs/faq"
                className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
              >
                <ExternalLink className="size-3" />
                FAQ
              </a>
              <a
                href="https://discord.gg/apiloom"
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
              >
                <ExternalLink className="size-3" />
                Discord Community
              </a>
              <a
                href="https://github.com/cto-venkat/apiloom/discussions"
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
              >
                <ExternalLink className="size-3" />
                GitHub Discussions
              </a>
            </div>
            <p className="text-xs text-muted-foreground text-center">
              Press Esc to close
            </p>
          </div>
        </div>
      </div>
    </>
  )
}
