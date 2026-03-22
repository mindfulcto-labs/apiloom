"use client"

import { X, Info, AlertTriangle, CheckCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useNotificationContext } from "./notification-provider"
import { cn } from "@/lib/utils"

const typeConfig = {
  info: {
    icon: Info,
    className: "bg-blue-50 border-blue-200 text-blue-900 dark:bg-blue-950/50 dark:border-blue-800 dark:text-blue-200",
  },
  warning: {
    icon: AlertTriangle,
    className: "bg-amber-50 border-amber-200 text-amber-900 dark:bg-amber-950/50 dark:border-amber-800 dark:text-amber-200",
  },
  success: {
    icon: CheckCircle,
    className: "bg-green-50 border-green-200 text-green-900 dark:bg-green-950/50 dark:border-green-800 dark:text-green-200",
  },
} as const

export function AnnouncementBanner() {
  const { activeAnnouncements, dismissAnnouncement } = useNotificationContext()

  if (activeAnnouncements.length === 0) return null

  return (
    <div className="flex flex-col">
      {activeAnnouncements.map((announcement) => {
        const config = typeConfig[announcement.type] ?? typeConfig.info
        const Icon = config.icon

        return (
          <div
            key={announcement.id}
            className={cn(
              "flex items-center gap-3 border-b px-4 py-2.5",
              config.className
            )}
          >
            <Icon className="size-4 flex-shrink-0" />
            <div className="min-w-0 flex-1">
              <span className="text-sm font-medium">{announcement.title}</span>
              {announcement.message && (
                <span className="ml-2 text-sm opacity-80">{announcement.message}</span>
              )}
            </div>
            <Button
              variant="ghost"
              size="icon-sm"
              className="size-6 flex-shrink-0 hover:bg-black/10 dark:hover:bg-white/10"
              onClick={() => dismissAnnouncement(announcement.id)}
            >
              <X className="size-3.5" />
              <span className="sr-only">Dismiss</span>
            </Button>
          </div>
        )
      })}
    </div>
  )
}
