"use client"

import * as React from "react"
import {
  Settings,
  Shield,
  Bell,
  Code2,
  Braces,
  FormInput,
  Save,
  RotateCcw,
  Activity,
} from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { Badge } from "@/components/ui/badge"
import { useAuthStore } from "@/lib/stores/auth-store"
import { hasPermission } from "@/lib/auth/types"
import {
  useSettingsStore,
  type GatewaySettings,
} from "@/lib/stores/settings-store"

import { GeneralTab } from "./general-tab"
import { SecurityTab } from "./security-tab"
import { NotificationsTab } from "./notifications-tab"
import { ApiTab } from "./api-tab"
import { JsonEditor } from "./json-editor"
import { OtelExportConfig } from "@/components/settings/OtelExportConfig"

// ---------------------------------------------------------------------------
// View mode toggle
// ---------------------------------------------------------------------------

type ViewMode = "form" | "json"

// ---------------------------------------------------------------------------
// Settings Page
// ---------------------------------------------------------------------------

export default function SettingsPage() {
  const user = useAuthStore((s) => s.user)
  const canWrite = user ? hasPermission(user.role, "settings:write") : false

  const { settings, isDirty, updateSection, replaceSettings, resetToDefaults, markClean } =
    useSettingsStore()

  const [viewMode, setViewMode] = React.useState<ViewMode>("form")
  const [activeTab, setActiveTab] = React.useState("general")

  // Save handler (mock — just marks clean and shows toast)
  function handleSave() {
    markClean()
    toast.success("Settings saved successfully")
  }

  // Reset handler
  function handleReset() {
    resetToDefaults()
    toast.info("Settings reset to defaults")
  }

  // JSON change handler — update entire settings from JSON editor
  function handleJsonChange(value: Record<string, unknown>) {
    try {
      replaceSettings(value as unknown as GatewaySettings)
    } catch {
      // Invalid shape — ignore until user fixes it
    }
  }

  // Extract section for current tab as JSON
  function getCurrentSectionJson(): Record<string, unknown> {
    const section = settings[activeTab as keyof GatewaySettings]
    return section as unknown as Record<string, unknown>
  }

  // Update section from JSON editor
  function handleSectionJsonChange(value: Record<string, unknown>) {
    const key = activeTab as keyof GatewaySettings
    updateSection(key, value as Partial<GatewaySettings[typeof key]>)
  }

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Settings</h1>
          <p className="text-muted-foreground">
            Configure your gateway instance
          </p>
        </div>

        <div className="flex items-center gap-2">
          {/* View mode toggle */}
          <div className="flex items-center rounded-md border bg-muted p-0.5">
            <Button
              variant={viewMode === "form" ? "default" : "ghost"}
              size="sm"
              onClick={() => setViewMode("form")}
              className="h-7 gap-1.5 px-2.5 text-xs"
            >
              <FormInput className="h-3.5 w-3.5" />
              Form
            </Button>
            <Button
              variant={viewMode === "json" ? "default" : "ghost"}
              size="sm"
              onClick={() => setViewMode("json")}
              className="h-7 gap-1.5 px-2.5 text-xs"
            >
              <Braces className="h-3.5 w-3.5" />
              JSON
            </Button>
          </div>

          {/* Dirty indicator */}
          {isDirty && (
            <Badge variant="outline" className="text-amber-600 border-amber-300">
              Unsaved changes
            </Badge>
          )}

          {/* Actions */}
          {canWrite && (
            <>
              <Button
                variant="outline"
                size="sm"
                onClick={handleReset}
              >
                <RotateCcw className="mr-1.5 h-3.5 w-3.5" />
                Reset
              </Button>
              <Button
                size="sm"
                onClick={handleSave}
                disabled={!isDirty}
              >
                <Save className="mr-1.5 h-3.5 w-3.5" />
                Save Changes
              </Button>
            </>
          )}
        </div>
      </div>

      {/* Tabs */}
      <Tabs
        value={activeTab}
        onValueChange={(val) => {
          if (typeof val === "string") setActiveTab(val)
        }}
      >
        <TabsList>
          <TabsTrigger value="general" className="gap-1.5">
            <Settings className="h-3.5 w-3.5" />
            General
          </TabsTrigger>
          <TabsTrigger value="security" className="gap-1.5">
            <Shield className="h-3.5 w-3.5" />
            Security
          </TabsTrigger>
          <TabsTrigger value="notifications" className="gap-1.5">
            <Bell className="h-3.5 w-3.5" />
            Notifications
          </TabsTrigger>
          <TabsTrigger value="api" className="gap-1.5">
            <Code2 className="h-3.5 w-3.5" />
            API
          </TabsTrigger>
          <TabsTrigger value="observability" className="gap-1.5">
            <Activity className="h-3.5 w-3.5" />
            Observability
          </TabsTrigger>
        </TabsList>

        {/* General */}
        <TabsContent value="general">
          <Card>
            <CardHeader>
              <CardTitle>General Settings</CardTitle>
              <CardDescription>
                Core gateway configuration including name, URL, timeouts, and
                operational mode.
              </CardDescription>
            </CardHeader>
            <CardContent>
              {viewMode === "form" ? (
                <GeneralTab
                  values={settings.general}
                  onChange={(v) => updateSection("general", v)}
                  readOnly={!canWrite}
                />
              ) : (
                <JsonEditor
                  value={getCurrentSectionJson()}
                  onChange={handleSectionJsonChange}
                  readOnly={!canWrite}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Security */}
        <TabsContent value="security">
          <Card>
            <CardHeader>
              <CardTitle>Security Settings</CardTitle>
              <CardDescription>
                CORS, rate limiting, TLS, HSTS, and IP allowlists.
              </CardDescription>
            </CardHeader>
            <CardContent>
              {viewMode === "form" ? (
                <SecurityTab
                  values={settings.security}
                  onChange={(v) => updateSection("security", v)}
                  readOnly={!canWrite}
                />
              ) : (
                <JsonEditor
                  value={getCurrentSectionJson()}
                  onChange={handleSectionJsonChange}
                  readOnly={!canWrite}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Notifications */}
        <TabsContent value="notifications">
          <Card>
            <CardHeader>
              <CardTitle>Notification Settings</CardTitle>
              <CardDescription>
                Configure alerts for error rates, latency, downtime, and daily
                digests.
              </CardDescription>
            </CardHeader>
            <CardContent>
              {viewMode === "form" ? (
                <NotificationsTab
                  values={settings.notifications}
                  onChange={(v) => updateSection("notifications", v)}
                  readOnly={!canWrite}
                />
              ) : (
                <JsonEditor
                  value={getCurrentSectionJson()}
                  onChange={handleSectionJsonChange}
                  readOnly={!canWrite}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* API */}
        <TabsContent value="api">
          <Card>
            <CardHeader>
              <CardTitle>API Settings</CardTitle>
              <CardDescription>
                Version, pagination, logging, metrics, and feature flags.
              </CardDescription>
            </CardHeader>
            <CardContent>
              {viewMode === "form" ? (
                <ApiTab
                  values={settings.api}
                  onChange={(v) => updateSection("api", v)}
                  readOnly={!canWrite}
                />
              ) : (
                <JsonEditor
                  value={getCurrentSectionJson()}
                  onChange={handleSectionJsonChange}
                  readOnly={!canWrite}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>
        {/* Observability */}
        <TabsContent value="observability">
          <OtelExportConfig />
        </TabsContent>
      </Tabs>
    </div>
  )
}
