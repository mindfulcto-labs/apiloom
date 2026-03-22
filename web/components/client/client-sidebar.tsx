"use client"

import { usePathname } from "next/navigation"
import Link from "next/link"
import { PanelLeftClose, PanelLeft, Menu } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { useSidebarStore } from "@/lib/stores/sidebar-store"
import { CLIENT_SIDEBAR_NAV } from "./client-sidebar-nav"

function NavItems({ collapsed }: { collapsed: boolean }) {
  const pathname = usePathname()

  return (
    <nav className="flex flex-col gap-1 px-2">
      {CLIENT_SIDEBAR_NAV.map((item) => {
        const isActive =
          pathname === item.href || pathname.startsWith(`${item.href}/`)
        const Icon = item.icon

        return (
          <Link
            key={item.href}
            href={item.href}
            className={cn(
              "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors duration-150",
              "hover:bg-accent/50 hover:text-accent-foreground",
              isActive && "bg-accent text-accent-foreground",
              !isActive && "text-muted-foreground",
              collapsed && "justify-center px-2"
            )}
            title={collapsed ? item.label : undefined}
          >
            <Icon className="size-4 shrink-0" />
            {!collapsed && <span className="flex-1">{item.label}</span>}
          </Link>
        )
      })}
    </nav>
  )
}

function SidebarLogo({ collapsed }: { collapsed: boolean }) {
  return (
    <div className="flex h-14 items-center border-b border-border px-4">
      <Link href="/catalog" className="flex items-center gap-2">
        <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary text-primary-foreground font-bold text-sm">
          FG
        </div>
        {!collapsed && (
          <div className="flex flex-col">
            <span className="font-heading text-base font-semibold leading-tight text-foreground">
              FlexGateway
            </span>
            <span className="text-[10px] text-muted-foreground leading-tight">
              Developer Portal
            </span>
          </div>
        )}
      </Link>
    </div>
  )
}

export function ClientSidebar() {
  const { isCollapsed, toggle } = useSidebarStore()

  return (
    <aside
      className={cn(
        "hidden xl:flex flex-col border-r border-border bg-sidebar text-sidebar-foreground transition-[width] duration-200 ease-in-out",
        isCollapsed ? "w-[60px]" : "w-[240px]"
      )}
    >
      <SidebarLogo collapsed={isCollapsed} />
      <div className="flex-1 overflow-y-auto py-3">
        <NavItems collapsed={isCollapsed} />
      </div>
      <div className="border-t border-border p-2">
        <Button
          variant="ghost"
          size="sm"
          onClick={toggle}
          className={cn(
            "w-full",
            isCollapsed ? "justify-center px-2" : "justify-start"
          )}
        >
          {isCollapsed ? (
            <PanelLeft className="size-4" />
          ) : (
            <>
              <PanelLeftClose className="size-4 mr-2" />
              <span className="text-xs text-muted-foreground">Collapse</span>
            </>
          )}
        </Button>
      </div>
    </aside>
  )
}

export function ClientMobileSidebar() {
  return (
    <Sheet>
      <SheetTrigger
        render={
          <Button variant="ghost" size="icon-sm" className="xl:hidden" />
        }
      >
        <Menu className="size-4" />
        <span className="sr-only">Toggle menu</span>
      </SheetTrigger>
      <SheetContent side="left" className="w-[240px] p-0">
        <SheetTitle className="sr-only">Navigation</SheetTitle>
        <SidebarLogo collapsed={false} />
        <div className="py-3">
          <NavItems collapsed={false} />
        </div>
      </SheetContent>
    </Sheet>
  )
}
