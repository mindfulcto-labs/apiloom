"use client"

import { cn } from "@/lib/utils"

interface ReadinessGaugeProps {
  score: number
  className?: string
}

function scoreColor(score: number): string {
  if (score >= 80) return "text-emerald-500"
  if (score >= 50) return "text-amber-500"
  return "text-red-500"
}

function strokeColor(score: number): string {
  if (score >= 80) return "stroke-emerald-500"
  if (score >= 50) return "stroke-amber-500"
  return "stroke-red-500"
}

function scoreLabel(score: number): string {
  if (score >= 80) return "Good"
  if (score >= 50) return "Needs Work"
  return "At Risk"
}

export function ReadinessGauge({ score, className }: ReadinessGaugeProps) {
  const radius = 70
  const strokeWidth = 10
  const circumference = 2 * Math.PI * radius
  const dashOffset = circumference - (score / 100) * circumference

  return (
    <div className={cn("flex flex-col items-center gap-2", className)}>
      <div className="relative">
        <svg
          width="180"
          height="180"
          viewBox="0 0 180 180"
          className="-rotate-90"
        >
          {/* Background circle */}
          <circle
            cx="90"
            cy="90"
            r={radius}
            fill="none"
            stroke="currentColor"
            strokeWidth={strokeWidth}
            className="text-muted/20"
          />
          {/* Progress arc */}
          <circle
            cx="90"
            cy="90"
            r={radius}
            fill="none"
            strokeWidth={strokeWidth}
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={dashOffset}
            className={cn("transition-all duration-700", strokeColor(score))}
          />
        </svg>
        {/* Center text */}
        <div className="absolute inset-0 flex flex-col items-center justify-center">
          <span
            className={cn(
              "text-4xl font-bold tabular-nums",
              scoreColor(score)
            )}
          >
            {score}
          </span>
          <span className="text-xs text-muted-foreground">/ 100</span>
        </div>
      </div>
      <div className="text-center">
        <p className="text-sm font-medium">Readiness Score</p>
        <p
          className={cn("text-xs font-medium", scoreColor(score))}
        >
          {scoreLabel(score)}
        </p>
      </div>
    </div>
  )
}
