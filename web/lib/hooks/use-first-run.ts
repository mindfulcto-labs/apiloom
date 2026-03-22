"use client"

import { useMemo, useCallback } from "react"
import { useRoutes, useConsumers } from "@/lib/api/hooks"

// ---------------------------------------------------------------------------
// First-run detection and onboarding checklist
// ---------------------------------------------------------------------------

export interface ChecklistItem {
  id: string
  label: string
  description: string
  href: string
  completed: boolean
}

const LS_WIZARD_DISMISSED = "fg-onboarding-dismissed"
const LS_CHECKLIST_DISMISSED = "fg-checklist-dismissed"
const LS_VISITED_TRAFFIC = "fg-visited-traffic"

function isLocalStorageTrue(key: string): boolean {
  if (typeof window === "undefined") return false
  return localStorage.getItem(key) === "true"
}

export function useFirstRun() {
  const { data: routesData, isLoading: routesLoading } = useRoutes()
  const { data: consumersData, isLoading: consumersLoading } = useConsumers()

  const routeCount = routesData?.data?.length ?? 0
  const consumerCount = consumersData?.data?.length ?? 0
  const isLoading = routesLoading || consumersLoading

  // First-run = no routes exist and wizard not dismissed
  const wizardDismissed = isLocalStorageTrue(LS_WIZARD_DISMISSED)
  const checklistDismissed = isLocalStorageTrue(LS_CHECKLIST_DISMISSED)
  const visitedTraffic = isLocalStorageTrue(LS_VISITED_TRAFFIC)

  const isFirstRun = !isLoading && routeCount === 0 && !wizardDismissed

  const checklist: ChecklistItem[] = useMemo(
    () => [
      {
        id: "import-apis",
        label: "Import APIs",
        description: "Add your first API route to the gateway",
        href: "/routes",
        completed: routeCount > 0,
      },
      {
        id: "create-consumer",
        label: "Create a consumer",
        description: "Set up an API consumer to manage access",
        href: "/consumers",
        completed: consumerCount > 0,
      },
      {
        id: "generate-key",
        label: "Generate an API key",
        description: "Create an API key for a consumer",
        href: "/consumers",
        // Count > 0 consumers as proxy for keys since we cannot
        // cheaply check nested key data from list hooks
        completed: consumerCount > 0,
      },
      {
        id: "view-traffic",
        label: "View traffic",
        description: "Check out the real-time traffic dashboard",
        href: "/traffic",
        completed: visitedTraffic,
      },
    ],
    [routeCount, consumerCount, visitedTraffic]
  )

  const completedCount = checklist.filter((i) => i.completed).length
  const progress = checklist.length > 0
    ? Math.round((completedCount / checklist.length) * 100)
    : 0

  const dismissWizard = useCallback(() => {
    localStorage.setItem(LS_WIZARD_DISMISSED, "true")
    // Force re-render by dispatching storage event
    window.dispatchEvent(new Event("storage"))
  }, [])

  const dismissChecklist = useCallback(() => {
    localStorage.setItem(LS_CHECKLIST_DISMISSED, "true")
    window.dispatchEvent(new Event("storage"))
  }, [])

  const markTrafficVisited = useCallback(() => {
    localStorage.setItem(LS_VISITED_TRAFFIC, "true")
  }, [])

  return {
    isFirstRun,
    isLoading,
    wizardDismissed,
    checklistDismissed,
    dismissWizard,
    dismissChecklist,
    checklist,
    completedCount,
    progress,
    markTrafficVisited,
  }
}
