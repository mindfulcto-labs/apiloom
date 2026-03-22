"use client"

import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  type ReactNode,
} from "react"
import { disableContextMenu } from "@/lib/security/context-menu"
import { sanitizeInput, detectPromptInjection } from "@/lib/security/sanitize"

interface SecurityContextValue {
  /** Sanitize user input (strip HTML, encode entities, enforce max length) */
  sanitize: (input: string) => string
  /** Check if input contains prompt injection patterns */
  checkInjection: (input: string) => boolean
  /** CSRF token read from the __csrf cookie */
  csrfToken: string
}

const SecurityContext = createContext<SecurityContextValue | null>(null)

function readCsrfCookie(): string {
  if (typeof document === "undefined") return ""
  const match = document.cookie.match(/(?:^|;\s*)__csrf=([^;]*)/)
  return match ? decodeURIComponent(match[1]) : ""
}

export function SecurityProvider({ children }: { children: ReactNode }) {
  useEffect(() => {
    const cleanup = disableContextMenu()
    return cleanup
  }, [])

  const value = useMemo<SecurityContextValue>(
    () => ({
      sanitize: sanitizeInput,
      checkInjection: detectPromptInjection,
      csrfToken: readCsrfCookie(),
    }),
    []
  )

  return (
    <SecurityContext.Provider value={value}>
      {children}
    </SecurityContext.Provider>
  )
}

/**
 * Access security utilities from any client component.
 * Must be used within a SecurityProvider.
 */
export function useSecurityContext(): SecurityContextValue {
  const ctx = useContext(SecurityContext)
  if (!ctx) {
    throw new Error("useSecurityContext must be used within SecurityProvider")
  }
  return ctx
}
