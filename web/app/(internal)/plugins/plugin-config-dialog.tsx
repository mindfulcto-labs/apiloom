"use client"

import * as React from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

export interface Plugin {
  id: string
  name: string
  display_name: string
  description: string
  enabled: boolean
  priority: number
  config: Record<string, unknown>
  config_schema?: Record<string, unknown>
}

// ---------------------------------------------------------------------------
// PluginConfigDialog
// ---------------------------------------------------------------------------

interface PluginConfigDialogProps {
  plugin: Plugin | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSave: (pluginId: string, config: Record<string, unknown>) => void
  canWrite: boolean
}

export function PluginConfigDialog({
  plugin,
  open,
  onOpenChange,
  onSave,
  canWrite,
}: PluginConfigDialogProps) {
  const [configText, setConfigText] = React.useState("")
  const [parseError, setParseError] = React.useState<string | null>(null)

  // Sync config text when plugin changes
  React.useEffect(() => {
    if (plugin) {
      setConfigText(JSON.stringify(plugin.config, null, 2))
      setParseError(null)
    }
  }, [plugin])

  function handleSave() {
    if (!plugin) return

    try {
      const parsed = JSON.parse(configText) as Record<string, unknown>
      setParseError(null)
      onSave(plugin.id, parsed)
      onOpenChange(false)
      toast.success(`${plugin.display_name} configuration saved`)
    } catch (err) {
      const message = err instanceof Error ? err.message : "Invalid JSON"
      setParseError(message)
      toast.error("Invalid JSON: " + message)
    }
  }

  function handleReset() {
    if (!plugin) return
    // Reset to current saved config
    setConfigText(JSON.stringify(plugin.config, null, 2))
    setParseError(null)
    toast.info("Configuration reset to current values")
  }

  if (!plugin) return null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Configure {plugin.display_name}</DialogTitle>
          <DialogDescription>{plugin.description}</DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <label className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
              Configuration (JSON)
            </label>
            {!canWrite && (
              <span className="text-xs text-amber-500">Read-only</span>
            )}
          </div>

          <textarea
            value={configText}
            onChange={(e) => {
              setConfigText(e.target.value)
              setParseError(null)
            }}
            disabled={!canWrite}
            rows={12}
            className="w-full rounded-md border border-border bg-muted p-3 font-mono text-xs outline-none focus:border-ring focus:ring-2 focus:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-60"
            spellCheck={false}
          />

          {parseError && (
            <p className="text-xs text-destructive">Parse error: {parseError}</p>
          )}
        </div>

        <DialogFooter>
          {canWrite && (
            <>
              <Button variant="outline" size="sm" onClick={handleReset}>
                Reset to Defaults
              </Button>
              <Button size="sm" onClick={handleSave}>
                Save Configuration
              </Button>
            </>
          )}
          {!canWrite && (
            <Button variant="outline" size="sm" onClick={() => onOpenChange(false)}>
              Close
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
