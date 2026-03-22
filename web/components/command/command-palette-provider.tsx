"use client"

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"

// ---------------------------------------------------------------------------
// Context
// ---------------------------------------------------------------------------

interface CommandPaletteContextValue {
  isOpen: boolean
  open: () => void
  close: () => void
  toggle: () => void
  prefillQuery: (text: string) => void
  prefill: string | null
}

const CommandPaletteContext = createContext<CommandPaletteContextValue | null>(null)

// ---------------------------------------------------------------------------
// Provider
// ---------------------------------------------------------------------------

export function CommandPaletteProvider({ children }: { children: ReactNode }) {
  const [isOpen, setIsOpen] = useState(false)
  const [prefill, setPrefill] = useState<string | null>(null)

  const open = useCallback(() => setIsOpen(true), [])
  const close = useCallback(() => {
    setIsOpen(false)
    // Do not clear prefill on close so CommandPalette can read it once.
  }, [])
  const toggle = useCallback(() => setIsOpen((prev) => !prev), [])

  const prefillQuery = useCallback((text: string) => {
    setPrefill(text)
    setIsOpen(true)
  }, [])

  // Keyboard shortcut: Cmd+K (Mac) or Ctrl+K — open/toggle command palette.
  // Additionally, "/" key opens palette when no input is focused.
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === "k" && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        toggle()
        return
      }

      if (e.key === "/") {
        const tag = (document.activeElement as HTMLElement)?.tagName?.toUpperCase()
        if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return
        e.preventDefault()
        open()
      }
    }
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [toggle, open])

  return (
    <CommandPaletteContext.Provider
      value={{ isOpen, open, close, toggle, prefillQuery, prefill }}
    >
      {children}
    </CommandPaletteContext.Provider>
  )
}

// ---------------------------------------------------------------------------
// Hook
// ---------------------------------------------------------------------------

export function useCommandPalette(): CommandPaletteContextValue {
  const ctx = useContext(CommandPaletteContext)
  if (!ctx) {
    throw new Error("useCommandPalette must be used within a CommandPaletteProvider")
  }
  return ctx
}
