"use client"

import { useState, useCallback } from "react"
import { HelpCircle } from "lucide-react"
import { HelpPanel } from "./help-panel"

type HelpButtonProps = {
  onRestartTour?: () => void
}

export function HelpButton({ onRestartTour }: HelpButtonProps) {
  const [open, setOpen] = useState(false)
  const toggle = useCallback(() => setOpen((prev) => !prev), [])
  const close = useCallback(() => setOpen(false), [])

  return (
    <>
      <button
        onClick={toggle}
        className="fixed bottom-6 right-6 z-30 flex size-10 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition-transform hover:scale-105 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        aria-label="Toggle help panel"
        aria-expanded={open}
        data-tour="help-button"
      >
        <HelpCircle className="size-5" />
      </button>
      <HelpPanel open={open} onClose={close} onRestartTour={onRestartTour} />
    </>
  )
}
