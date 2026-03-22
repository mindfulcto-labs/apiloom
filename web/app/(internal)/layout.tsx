"use client"

import { useState, useCallback } from "react"
import { PortalLayout } from "@/components/portal/portal-layout"
import { HelpButton } from "@/components/help/help-button"
import { OnboardingTour } from "@/components/onboarding/onboarding-tour"

export default function InternalLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const [restartTour, setRestartTour] = useState(false)
  const requestRestart = useCallback(() => setRestartTour(true), [])
  const handleRestarted = useCallback(() => setRestartTour(false), [])

  return (
    <PortalLayout>
      {children}
      <HelpButton onRestartTour={requestRestart} />
      <OnboardingTour
        restartRequested={restartTour}
        onRestartHandled={handleRestarted}
      />
    </PortalLayout>
  )
}
