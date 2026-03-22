"use client"

import { useRouter } from "next/navigation"
import { Bell, DollarSign, Shield, AlertTriangle } from "lucide-react"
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
  usage: AlertTriangle,
} as const

const priorityBorder: Record<string, string> = {
  critical: "border-l-2 border-l-red-500",
  high: "border-l-2 border-l-amber-500",
}

export function NotificationItem({ notification, onMarkRead }: NotificationItemProps) {
  const router = useRouter()
  const Icon = categoryIcons[notification.category as keyof typeof categoryIcons] ?? Bell
  // API may return "is_read" or "read" depending on endpoint
  const isRead = notification.read || !!(notification as unknown as { is_read?: boolean }).is_read

  function handleClick() {
    if (!isRead) {
      onMarkRead(notification.id)
    }
    if (notification.action_url) {
      router.push(notification.action_url)
    }
  }

  return (
    <button
      type="button"
      onClick={handleClick}
      className={cn(
        "flex w-full items-start gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/50",
        !isRead && "bg-muted/30",
        priorityBorder[notification.priority]
      )}
    >
      <div className="mt-0.5 flex-shrink-0">
        <Icon className="size-4 text-muted-foreground" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <span className={cn("text-sm font-medium", !isRead && "text-foreground")}>
            {notification.title}
          </span>
          {!isRead && (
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
