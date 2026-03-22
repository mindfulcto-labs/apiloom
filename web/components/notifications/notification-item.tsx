"use client"

import { Bell, DollarSign, Shield } from "lucide-react"
import { cn } from "@/lib/utils"
import type { Notification } from "@/lib/api/types"
import { formatDistanceToNow } from "date-fns"

interface NotificationItemProps {
  notification: Notification
  onMarkRead: (id: string) => void
}

const categoryIcons = {
  security: Shield,
  billing: DollarSign,
  system: Bell,
} as const

const priorityBorder: Record<string, string> = {
  critical: "border-l-2 border-l-red-500",
  high: "border-l-2 border-l-amber-500",
}

export function NotificationItem({ notification, onMarkRead }: NotificationItemProps) {
  const Icon = categoryIcons[notification.category] ?? Bell

  function handleClick() {
    if (!notification.read) {
      onMarkRead(notification.id)
    }
    if (notification.action_url) {
      window.location.href = notification.action_url
    }
  }

  return (
    <button
      type="button"
      onClick={handleClick}
      className={cn(
        "flex w-full items-start gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/50",
        !notification.read && "bg-muted/30",
        priorityBorder[notification.priority]
      )}
    >
      <div className="mt-0.5 flex-shrink-0">
        <Icon className="size-4 text-muted-foreground" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <span className={cn("text-sm font-medium", !notification.read && "text-foreground")}>
            {notification.title}
          </span>
          {!notification.read && (
            <span className="size-1.5 flex-shrink-0 rounded-full bg-primary" />
          )}
        </div>
        <p className="mt-0.5 line-clamp-2 text-xs text-muted-foreground">
          {notification.message}
        </p>
        <span className="mt-1 block text-xs text-muted-foreground/70">
          {formatDistanceToNow(new Date(notification.created_at), { addSuffix: true })}
        </span>
      </div>
    </button>
  )
}
