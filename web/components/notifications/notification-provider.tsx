"use client"

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"
import { useUnreadCount, useActiveAnnouncements, useDismissAnnouncement } from "@/lib/api/hooks"
import type { Announcement } from "@/lib/api/types"

const DISMISSED_KEY = "apiloom:dismissed-announcements"

function getDismissedIds(): Set<string> {
  try {
    const raw = localStorage.getItem(DISMISSED_KEY)
    return raw ? new Set(JSON.parse(raw) as string[]) : new Set()
  } catch {
    return new Set()
  }
}

function saveDismissedIds(ids: Set<string>) {
  localStorage.setItem(DISMISSED_KEY, JSON.stringify([...ids]))
}

interface NotificationContextValue {
  unreadCount: number
  announcements: Announcement[]
  activeAnnouncements: Announcement[]
  dismissAnnouncement: (id: string) => void
}

const NotificationContext = createContext<NotificationContextValue | null>(null)

export function NotificationProvider({ children }: { children: ReactNode }) {
  const { data: unreadData } = useUnreadCount()
  const { data: announcements } = useActiveAnnouncements()
  const dismissMutation = useDismissAnnouncement()
  const [dismissedIds, setDismissedIds] = useState<Set<string>>(new Set())

  useEffect(() => {
    setDismissedIds(getDismissedIds())
  }, [])

  const activeAnnouncements = (announcements ?? []).filter(
    (a) => !dismissedIds.has(a.id)
  )

  const dismissAnnouncement = useCallback(
    (id: string) => {
      setDismissedIds((prev) => {
        const next = new Set(prev)
        next.add(id)
        saveDismissedIds(next)
        return next
      })
      dismissMutation.mutate(id)
    },
    [dismissMutation]
  )

  return (
    <NotificationContext.Provider
      value={{
        unreadCount: unreadData?.count ?? 0,
        announcements: announcements ?? [],
        activeAnnouncements,
        dismissAnnouncement,
      }}
    >
      {children}
    </NotificationContext.Provider>
  )
}

export function useNotificationContext() {
  const ctx = useContext(NotificationContext)
  if (!ctx) {
    throw new Error("useNotificationContext must be used within NotificationProvider")
  }
  return ctx
}
