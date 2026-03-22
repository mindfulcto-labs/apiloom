"use client"

import { useState, useRef, useEffect, useCallback } from "react"
import { Bell, CheckCheck } from "lucide-react"
import { Button } from "@/components/ui/button"
import { NotificationItem } from "./notification-item"
import { useNotificationContext } from "./notification-provider"
import { useNotifications, useMarkRead, useMarkAllRead } from "@/lib/api/hooks"
import { cn } from "@/lib/utils"
import type { NotificationCategory } from "@/lib/api/types"

const CATEGORIES = [
  { key: "all" as const, label: "All" },
  { key: "system" as const, label: "System" },
  { key: "billing" as const, label: "Billing" },
  { key: "security" as const, label: "Security" },
]

export function NotificationDropdown() {
  const [open, setOpen] = useState(false)
  const [activeTab, setActiveTab] = useState<"all" | NotificationCategory>("all")
  const panelRef = useRef<HTMLDivElement>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)

  const { unreadCount } = useNotificationContext()
  const { data: notifications } = useNotifications({ limit: 20 })
  const markRead = useMarkRead()
  const markAllRead = useMarkAllRead()

  const handleClickOutside = useCallback((e: MouseEvent) => {
    if (
      panelRef.current &&
      !panelRef.current.contains(e.target as Node) &&
      triggerRef.current &&
      !triggerRef.current.contains(e.target as Node)
    ) {
      setOpen(false)
    }
  }, [])

  useEffect(() => {
    if (open) {
      document.addEventListener("mousedown", handleClickOutside)
      return () => document.removeEventListener("mousedown", handleClickOutside)
    }
  }, [open, handleClickOutside])

  const filtered =
    notifications?.data?.filter(
      (n) => activeTab === "all" || n.category === activeTab
    ) ?? []

  const badgeText = unreadCount > 9 ? "9+" : String(unreadCount)

  return (
    <div className="relative">
      <Button
        ref={triggerRef}
        variant="ghost"
        size="icon-sm"
        className="relative"
        onClick={() => setOpen((prev) => !prev)}
      >
        <Bell className="size-4" />
        {unreadCount > 0 && (
          <span className="absolute -right-0.5 -top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-medium text-destructive-foreground">
            {badgeText}
          </span>
        )}
        <span className="sr-only">Notifications</span>
      </Button>

      {open && (
        <div
          ref={panelRef}
          className="absolute right-0 top-full z-50 mt-2 w-96 rounded-lg border border-border bg-background shadow-lg"
        >
          {/* Header */}
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h3 className="text-sm font-semibold">Notifications</h3>
            {unreadCount > 0 && (
              <Button
                variant="ghost"
                size="sm"
                className="h-auto gap-1.5 px-2 py-1 text-xs text-muted-foreground"
                onClick={() => markAllRead.mutate()}
              >
                <CheckCheck className="size-3" />
                Mark all read
              </Button>
            )}
          </div>

          {/* Category tabs */}
          <div className="flex border-b border-border px-2">
            {CATEGORIES.map((cat) => (
              <button
                key={cat.key}
                type="button"
                onClick={() => setActiveTab(cat.key)}
                className={cn(
                  "px-3 py-2 text-xs font-medium transition-colors",
                  activeTab === cat.key
                    ? "border-b-2 border-primary text-foreground"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {cat.label}
              </button>
            ))}
          </div>

          {/* Notification list */}
          <div className="max-h-[400px] overflow-y-auto">
            {filtered.length === 0 ? (
              <div className="px-4 py-8 text-center text-sm text-muted-foreground">
                No {activeTab === "all" ? "" : `${activeTab} `}notifications
              </div>
            ) : (
              <div className="divide-y divide-border">
                {filtered.map((n) => (
                  <NotificationItem
                    key={n.id}
                    notification={n}
                    onMarkRead={(id) => markRead.mutate(id)}
                  />
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
