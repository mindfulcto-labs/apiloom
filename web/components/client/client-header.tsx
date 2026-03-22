"use client"

import { usePathname, useRouter } from "next/navigation"
import { LogOut } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useAuthStore } from "@/lib/stores/auth-store"
import { ClientMobileSidebar } from "./client-sidebar"
import { useBranding } from "./branding-provider"

const BREADCRUMB_MAP: Record<string, string> = {
  "/catalog": "API Catalog",
  "/keys": "My Keys",
  "/usage": "Usage",
  "/org": "Organization",
  "/org/settings": "Organization / Settings",
  "/org/teams": "Organization / Teams",
  "/org/members": "Organization / Members",
  "/getting-started": "Getting Started",
}

function getBreadcrumb(pathname: string): string {
  // Exact match first
  if (BREADCRUMB_MAP[pathname]) return BREADCRUMB_MAP[pathname]

  // Check prefix match (e.g., /catalog/api_auth_01 -> "API Catalog / Details")
  for (const [path, label] of Object.entries(BREADCRUMB_MAP)) {
    if (pathname.startsWith(`${path}/`)) return `${label} / Details`
  }

  return "Developer Portal"
}

export function ClientHeader() {
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const { logoUrl } = useBranding()
  const router = useRouter()
  const pathname = usePathname()

  function handleLogout() {
    logout()
    router.push("/login")
  }

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-4 border-b border-border bg-background/95 px-4 supports-backdrop-filter:backdrop-blur-sm">
      <div className="flex items-center gap-3">
        <ClientMobileSidebar />
        {logoUrl && (
          <img
            src={logoUrl}
            alt="Org logo"
            className="h-8 w-8 rounded object-cover"
          />
        )}
        <span className="text-sm font-medium text-foreground">
          {getBreadcrumb(pathname)}
        </span>
      </div>

      <div className="flex-1" />

      <div className="flex items-center gap-3">
        {user && (
          <div className="flex items-center gap-2">
            <div className="flex h-7 w-7 items-center justify-center rounded-full bg-primary/10 text-primary text-xs font-medium">
              {user.name
                .split(" ")
                .map((n) => n[0])
                .join("")}
            </div>
            <span className="hidden sm:inline text-sm text-muted-foreground">
              {user.name}
            </span>
          </div>
        )}
        <Button variant="ghost" size="sm" onClick={handleLogout}>
          <LogOut className="size-4 mr-1.5" />
          <span className="text-xs">Logout</span>
        </Button>
      </div>
    </header>
  )
}
