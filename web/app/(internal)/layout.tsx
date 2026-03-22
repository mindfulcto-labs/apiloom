"use client"

import { useState, useCallback } from "react"
import { PortalLayout } from "@/components/portal/portal-layout"
import { HelpButton } from "@/components/help/help-button"
import { OnboardingTour } from "@/components/onboarding/onboarding-tour"
import { CommandPaletteProvider } from "@/components/command/command-palette-provider"
import { CommandPalette } from "@/components/command/command-palette"

export default function InternalLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const [restartTour, setRestartTour] = useState(false)
  const requestRestart = useCallback(() => setRestartTour(true), [])
  const handleRestarted = useCallback(() => setRestartTour(false), [])

  return (
    <CommandPaletteProvider>
      <PortalLayout>
        {children}
        <HelpButton onRestartTour={requestRestart} />
        <OnboardingTour
          restartRequested={restartTour}
          onRestartHandled={handleRestarted}
        />
      </PortalLayout>
      <CommandPalette />
    </CommandPaletteProvider>
  )
}
