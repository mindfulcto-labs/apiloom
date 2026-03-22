"use client"

import { useEffect } from "react"
import { useRouter, usePathname } from "next/navigation"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { ClientSidebar } from "./client-sidebar"
import { ClientHeader } from "./client-header"
import { BrandingProvider } from "./branding-provider"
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

export function ClientLayout({ children }: { children: React.ReactNode }) {
  const hydrate = useAuthStore((s) => s.hydrate)
  const user = useAuthStore((s) => s.user)
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated)
  const theme = useThemeStore((s) => s.theme)
  const router = useRouter()
  const pathname = usePathname()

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

  // Redirect non-client users to internal portal, unauthenticated to login
  useEffect(() => {
    // Wait for hydration to complete (user will be null initially)
    const session = document.cookie.includes("fg-session")
    if (!isAuthenticated && !session) {
      router.push(`/login?from=${encodeURIComponent(pathname)}`)
      return
    }
    if (user && user.role !== "client") {
      router.push("/dashboard")
    }
  }, [user, isAuthenticated, router, pathname])

  return (
    <QueryClientProvider client={queryClient}>
      <BrandingProvider>
        <div className="flex h-screen overflow-hidden bg-background">
          <ClientSidebar />
          <div className="flex flex-1 flex-col overflow-hidden">
            <ClientHeader />
            <main className="flex-1 overflow-y-auto p-6">{children}</main>
          </div>
        </div>
      </BrandingProvider>
    </QueryClientProvider>
  )
}
