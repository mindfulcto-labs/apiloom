"use client"

import { useEffect } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Sidebar } from "./sidebar"
import { Header } from "./header"
import { ErrorBoundary } from "@/components/ui/error-boundary"
import { ChatProvider } from "@/components/chat/chat-provider"
import { ChatPanel } from "@/components/chat/chat-panel"
import { NotificationProvider } from "@/components/notifications/notification-provider"
import { AnnouncementBanner } from "@/components/notifications/announcement-banner"
import { useAuthStore } from "@/lib/stores/auth-store"
import { useThemeStore } from "@/lib/stores/theme-store"

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30 * 1000,
      retry: 1,
    },
  },
})

export function PortalLayout({ children }: { children: React.ReactNode }) {
  const hydrate = useAuthStore((s) => s.hydrate)
  const theme = useThemeStore((s) => s.theme)

  // Hydrate auth from cookie on mount
  useEffect(() => {
    hydrate()
  }, [hydrate])

  // Sync theme class on html element
  useEffect(() => {
    const root = document.documentElement
    root.classList.remove("dark", "light")
    root.classList.add(theme)
  }, [theme])

  return (
    <QueryClientProvider client={queryClient}>
      <NotificationProvider>
        <ChatProvider>
          <div className="flex h-screen overflow-hidden bg-background">
            <Sidebar />
            <div className="flex flex-1 flex-col overflow-hidden">
              <Header />
              <AnnouncementBanner />
              <main className="flex-1 overflow-y-auto p-6">
                <ErrorBoundary>{children}</ErrorBoundary>
              </main>
            </div>
            <ChatPanel />
          </div>
        </ChatProvider>
      </NotificationProvider>
    </QueryClientProvider>
  )
}
