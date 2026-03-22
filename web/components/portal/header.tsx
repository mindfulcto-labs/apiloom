"use client"

import { Bell, Sparkles } from "lucide-react"
import { Button } from "@/components/ui/button"
import { CommandPalette } from "./command-palette"
import { OrgSwitcher } from "./org-switcher"
import { UserMenu } from "./user-menu"
import { MobileSidebar } from "./sidebar"
import { ThemeToggle } from "@/components/theme-toggle"
import { useChatContext } from "@/components/chat/chat-provider"

export function Header() {
  const { isOpen, toggleChat } = useChatContext()

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-4 border-b border-border bg-background/95 px-4 supports-backdrop-filter:backdrop-blur-sm">
      {/* Left: mobile menu + breadcrumb placeholder */}
      <div className="flex items-center gap-3">
        <MobileSidebar />
      </div>

      {/* Center: search trigger */}
      <div className="flex flex-1 justify-center">
        <div className="w-full max-w-sm">
          <CommandPalette />
        </div>
      </div>

      {/* Right: notifications, org, user */}
      <div className="flex items-center gap-1">
        <ThemeToggle />
        <Button
          variant="ghost"
          size="icon-sm"
          onClick={toggleChat}
          className={isOpen ? "bg-accent text-accent-foreground" : ""}
          aria-label="Toggle Apiloom Brain chat"
          aria-expanded={isOpen}
        >
          <Sparkles className="size-4" />
        </Button>
        <Button variant="ghost" size="icon-sm" className="relative">
          <Bell className="size-4" />
          <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-primary" />
          <span className="sr-only">Notifications</span>
        </Button>
        <OrgSwitcher />
        <UserMenu />
      </div>
    </header>
  )
}
