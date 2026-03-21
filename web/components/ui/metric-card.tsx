import * as React from "react"
import { type LucideIcon, TrendingUp, TrendingDown, Minus } from "lucide-react"

import { cn } from "@/lib/utils"
import { Card, CardContent } from "@/components/ui/card"

interface MetricCardProps {
  title: string
  value: string | number
  description?: string
  trend?: {
    value: number
    direction: "up" | "down" | "flat"
  }
  icon?: LucideIcon
  className?: string
}

const trendConfig = {
  up: { Icon: TrendingUp, color: "text-success" },
  down: { Icon: TrendingDown, color: "text-destructive" },
  flat: { Icon: Minus, color: "text-muted-foreground" },
} as const

function MetricCard({
  title,
  value,
  description,
  trend,
  icon: IconComponent,
  className,
}: MetricCardProps) {
  return (
    <Card className={cn("relative", className)}>
      <CardContent className="pt-0">
        {/* Icon — top right */}
        {IconComponent && (
          <div className="absolute right-4 top-4">
            <IconComponent className="h-4 w-4 text-muted-foreground" />
          </div>
        )}

        {/* Title */}
        <p className="text-sm font-medium text-muted-foreground">{title}</p>

        {/* Value */}
        <p className="mt-1 text-2xl font-bold tracking-tight">{value}</p>

        {/* Trend + description */}
        {(trend || description) && (
          <div className="mt-1 flex items-center gap-2">
            {trend && (
              <span
                className={cn(
                  "inline-flex items-center gap-1 text-xs font-medium",
                  trendConfig[trend.direction].color
                )}
              >
                {React.createElement(trendConfig[trend.direction].Icon, {
                  className: "h-3 w-3",
                })}
                {trend.value > 0 ? "+" : ""}
                {trend.value}%
              </span>
            )}
            {description && (
              <span className="text-xs text-muted-foreground">
                {description}
              </span>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

export { MetricCard }
export type { MetricCardProps }
