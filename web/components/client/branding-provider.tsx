"use client"

import { createContext, useContext, type ReactNode } from "react"
import { useOrgStore } from "@/lib/api/mock-org"

interface BrandingContext {
  logoUrl: string | undefined
  accentColor: string | undefined
}

const BrandingCtx = createContext<BrandingContext>({
  logoUrl: undefined,
  accentColor: undefined,
})

export function useBranding() {
  return useContext(BrandingCtx)
}

export function BrandingProvider({ children }: { children: ReactNode }) {
  const logoUrl = useOrgStore((s) => s.org.logo_url)
  const accentColor = useOrgStore((s) => s.org.accent_color)

  return (
    <BrandingCtx.Provider value={{ logoUrl, accentColor }}>
      <div
        style={
          accentColor
            ? ({ "--accent-brand": accentColor } as React.CSSProperties)
            : undefined
        }
      >
        {children}
      </div>
    </BrandingCtx.Provider>
  )
}
