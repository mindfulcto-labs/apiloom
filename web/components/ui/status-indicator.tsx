import { cn } from "@/lib/utils"

type Status = "healthy" | "degraded" | "down" | "unknown"

interface StatusIndicatorProps {
  status: Status
  label?: string
  size?: "sm" | "md"
  className?: string
}

const statusColors: Record<Status, string> = {
  healthy: "bg-[#22C55E]",
  degraded: "bg-[#F59E0B]",
  down: "bg-[#EF4444]",
  unknown: "bg-[#A1A1AA]",
}

const dotSizes = {
  sm: "h-2 w-2",
  md: "h-2.5 w-2.5",
} as const

const labelSizes = {
  sm: "text-xs",
  md: "text-sm",
} as const

function StatusIndicator({
  status,
  label,
  size = "md",
  className,
}: StatusIndicatorProps) {
  return (
    <span className={cn("inline-flex items-center gap-2", className)}>
      <span
        className={cn(
          "shrink-0 rounded-full",
          dotSizes[size],
          statusColors[status],
          status === "healthy" && "animate-pulse"
        )}
      />
      {label && (
        <span className={cn("text-foreground", labelSizes[size])}>{label}</span>
      )}
    </span>
  )
}

export { StatusIndicator }
export type { StatusIndicatorProps, Status }
