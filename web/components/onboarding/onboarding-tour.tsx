"use client"

import { useState, useEffect, useCallback, useRef } from "react"
import { usePathname } from "next/navigation"
import { Button } from "@/components/ui/button"
import { TOUR_STEPS } from "./tour-steps"

const STORAGE_KEY = "apiloom_tour_completed"

type SpotlightRect = {
  top: number
  left: number
  width: number
  height: number
}

type OnboardingTourProps = {
  restartRequested: boolean
  onRestartHandled: () => void
}

export function OnboardingTour({
  restartRequested,
  onRestartHandled,
}: OnboardingTourProps) {
  const pathname = usePathname()
  const [active, setActive] = useState(false)
  const [step, setStep] = useState(0)
  const [rect, setRect] = useState<SpotlightRect | null>(null)
  const rafRef = useRef<number>(0)

  // Check if tour should start
  useEffect(() => {
    if (pathname !== "/dashboard") return
    const completed = localStorage.getItem(STORAGE_KEY)
    if (!completed) {
      // Slight delay so the page renders first
      const timer = setTimeout(() => setActive(true), 600)
      return () => clearTimeout(timer)
    }
  }, [pathname])

  // Handle restart requests
  useEffect(() => {
    if (restartRequested) {
      localStorage.removeItem(STORAGE_KEY)
      setStep(0)
      setActive(true)
      onRestartHandled()
    }
  }, [restartRequested, onRestartHandled])

  // Position the spotlight around the current target
  const positionSpotlight = useCallback(() => {
    if (!active) return
    const currentStep = TOUR_STEPS[step]
    if (!currentStep) return
    const el = document.querySelector(currentStep.target)
    if (el) {
      const r = el.getBoundingClientRect()
      const padding = 6
      setRect({
        top: r.top - padding,
        left: r.left - padding,
        width: r.width + padding * 2,
        height: r.height + padding * 2,
      })
    } else {
      setRect(null)
    }
    rafRef.current = requestAnimationFrame(positionSpotlight)
  }, [active, step])

  useEffect(() => {
    if (active) {
      rafRef.current = requestAnimationFrame(positionSpotlight)
    }
    return () => {
      if (rafRef.current) cancelAnimationFrame(rafRef.current)
    }
  }, [active, positionSpotlight])

  const dismiss = useCallback(() => {
    localStorage.setItem(STORAGE_KEY, "true")
    setActive(false)
    setStep(0)
  }, [])

  const next = useCallback(() => {
    if (step < TOUR_STEPS.length - 1) {
      setStep((s) => s + 1)
    } else {
      dismiss()
    }
  }, [step, dismiss])

  if (!active) return null

  const currentStep = TOUR_STEPS[step]
  const isLast = step === TOUR_STEPS.length - 1

  // Tooltip positioning based on placement
  const tooltipStyle: React.CSSProperties = {}
  if (rect) {
    switch (currentStep.placement) {
      case "right":
        tooltipStyle.top = rect.top
        tooltipStyle.left = rect.left + rect.width + 12
        break
      case "left":
        tooltipStyle.top = rect.top
        tooltipStyle.right = window.innerWidth - rect.left + 12
        break
      case "bottom":
        tooltipStyle.top = rect.top + rect.height + 12
        tooltipStyle.left = rect.left
        break
      case "top":
        tooltipStyle.bottom = window.innerHeight - rect.top + 12
        tooltipStyle.left = rect.left
        break
    }
  }

  return (
    <div className="fixed inset-0 z-[100]" aria-label="Onboarding tour">
      {/* Dark overlay with spotlight cutout via clip-path */}
      <svg className="absolute inset-0 size-full">
        <defs>
          <mask id="tour-spotlight">
            <rect width="100%" height="100%" fill="white" />
            {rect && (
              <rect
                x={rect.left}
                y={rect.top}
                width={rect.width}
                height={rect.height}
                rx={8}
                fill="black"
              />
            )}
          </mask>
        </defs>
        <rect
          width="100%"
          height="100%"
          fill="rgba(0,0,0,0.6)"
          mask="url(#tour-spotlight)"
        />
      </svg>

      {/* Spotlight border ring */}
      {rect && (
        <div
          className="absolute rounded-lg ring-2 ring-primary ring-offset-2 ring-offset-transparent pointer-events-none"
          style={{
            top: rect.top,
            left: rect.left,
            width: rect.width,
            height: rect.height,
          }}
        />
      )}

      {/* Tooltip card */}
      <div
        className="absolute z-[101] w-72 rounded-lg border border-border bg-background p-4 shadow-xl"
        style={tooltipStyle}
      >
        <div className="mb-1 flex items-center justify-between">
          <h3 className="text-sm font-semibold">{currentStep.title}</h3>
          <span className="text-xs text-muted-foreground">
            {step + 1}/{TOUR_STEPS.length}
          </span>
        </div>
        <p className="mb-4 text-sm text-muted-foreground leading-relaxed">
          {currentStep.content}
        </p>
        <div className="flex items-center justify-between">
          <Button variant="ghost" size="sm" onClick={dismiss}>
            Skip Tour
          </Button>
          <Button size="sm" onClick={next}>
            {isLast ? "Get Started" : "Next"}
          </Button>
        </div>
      </div>
    </div>
  )
}
