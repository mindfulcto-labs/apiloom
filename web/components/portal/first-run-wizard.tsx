"use client"

import { useState, useEffect } from "react"
import Link from "next/link"
import { Rocket, Terminal, Users, BarChart3 } from "lucide-react"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { useFirstRun } from "@/lib/hooks/use-first-run"

// ---------------------------------------------------------------------------
// First-Run Wizard — shown once when gateway has no routes
// ---------------------------------------------------------------------------

const steps = [
  {
    icon: Terminal,
    title: "Import your APIs",
    description: "Use the CLI to import your OpenAPI specs:",
    code: "fgctl import openapi ./spec.yaml",
  },
  {
    icon: Users,
    title: "Create consumers",
    description: "Set up API consumers and issue keys for access control.",
    href: "/consumers",
    linkText: "Go to Consumers",
  },
  {
    icon: BarChart3,
    title: "Monitor traffic",
    description: "Watch real-time request metrics and error rates.",
    href: "/traffic",
    linkText: "Go to Traffic",
  },
]

export function FirstRunWizard() {
  const { isFirstRun, isLoading, dismissWizard } = useFirstRun()
  const [open, setOpen] = useState(false)

  // Show the dialog when first-run is detected
  useEffect(() => {
    if (!isLoading && isFirstRun) {
      setOpen(true)
    }
  }, [isFirstRun, isLoading])

  function handleDismiss() {
    setOpen(false)
    dismissWizard()
  }

  if (isLoading || !isFirstRun) return null

  return (
    <Dialog open={open} onOpenChange={(value) => {
      if (!value) handleDismiss()
      else setOpen(value)
    }}>
      <DialogContent className="sm:max-w-lg" showCloseButton={false}>
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Rocket className="h-5 w-5 text-primary" />
            Welcome to FlexGateway
          </DialogTitle>
          <DialogDescription>
            Get started in three steps. You can always come back to this later.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          {steps.map((step, i) => (
            <div
              key={i}
              className="flex items-start gap-3 rounded-lg border border-border p-3"
            >
              <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                <step.icon className="h-4 w-4" />
              </div>
              <div className="flex-1 space-y-1">
                <p className="text-sm font-medium">
                  Step {i + 1}: {step.title}
                </p>
                <p className="text-sm text-muted-foreground">
                  {step.description}
                </p>
                {step.code && (
                  <code className="mt-1 block rounded bg-muted px-2 py-1 text-xs font-mono">
                    {step.code}
                  </code>
                )}
                {step.href && (
                  <Link
                    href={step.href}
                    className="mt-1 inline-block text-sm text-primary hover:underline"
                    onClick={handleDismiss}
                  >
                    {step.linkText}
                  </Link>
                )}
              </div>
            </div>
          ))}
        </div>

        <div className="flex items-center justify-between pt-2">
          <button
            type="button"
            className="text-sm text-muted-foreground hover:text-foreground"
            onClick={handleDismiss}
          >
            Skip
          </button>
          <Button onClick={handleDismiss}>Get Started</Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
