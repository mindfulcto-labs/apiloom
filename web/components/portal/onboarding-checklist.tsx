"use client"

import { useState, useEffect } from "react"
import Link from "next/link"
import { Check, Circle, X } from "lucide-react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { useFirstRun } from "@/lib/hooks/use-first-run"

// ---------------------------------------------------------------------------
// Onboarding Checklist — dashboard widget tracking setup progress
// ---------------------------------------------------------------------------

export function OnboardingChecklist() {
  const {
    checklist,
    progress,
    completedCount,
    checklistDismissed,
    dismissChecklist,
    isLoading,
  } = useFirstRun()

  // Local dismiss state for immediate UI feedback
  const [dismissed, setDismissed] = useState(false)

  useEffect(() => {
    setDismissed(checklistDismissed)
  }, [checklistDismissed])

  // Hide when all complete, dismissed, or still loading
  if (isLoading || dismissed || progress === 100) return null

  function handleDismiss() {
    setDismissed(true)
    dismissChecklist()
  }

  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between space-y-0">
        <CardTitle className="text-base">Getting Started</CardTitle>
        <Button
          variant="ghost"
          size="icon-sm"
          onClick={handleDismiss}
          aria-label="Dismiss checklist"
        >
          <X className="h-4 w-4" />
        </Button>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* Progress bar */}
        <div className="space-y-1">
          <div className="flex items-center justify-between text-xs text-muted-foreground">
            <span>
              {completedCount} of {checklist.length} complete
            </span>
            <span>{progress}%</span>
          </div>
          <div className="h-2 w-full rounded-full bg-muted">
            <div
              className="h-2 rounded-full bg-primary transition-all duration-300"
              style={{ width: `${progress}%` }}
            />
          </div>
        </div>

        {/* Checklist items */}
        <div className="space-y-2">
          {checklist.map((item) => (
            <Link
              key={item.id}
              href={item.href}
              className="flex items-center gap-3 rounded-lg border border-border p-3 transition-colors hover:bg-muted/50"
            >
              {item.completed ? (
                <div className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-primary/20 text-primary">
                  <Check className="h-3 w-3" />
                </div>
              ) : (
                <Circle className="h-5 w-5 shrink-0 text-muted-foreground/40" />
              )}
              <div className="flex-1">
                <p
                  className={`text-sm font-medium ${
                    item.completed ? "text-muted-foreground line-through" : ""
                  }`}
                >
                  {item.label}
                </p>
                <p className="text-xs text-muted-foreground">
                  {item.description}
                </p>
              </div>
            </Link>
          ))}
        </div>
      </CardContent>
    </Card>
  )
}
