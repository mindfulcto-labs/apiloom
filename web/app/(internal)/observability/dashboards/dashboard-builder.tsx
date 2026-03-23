"use client"

import { useState, useCallback } from "react"
import { Plus, X, Save } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import type { Dashboard, WidgetConfig, WidgetType } from "@/lib/api/obs-types"
import { WIDGET_REGISTRY, ALL_WIDGET_TYPES } from "./widget-registry"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function uid(): string {
  return Math.random().toString(36).slice(2, 10)
}

function nextPosition(widgets: WidgetConfig[]): { col: number; row: number } {
  if (widgets.length === 0) return { col: 0, row: 0 }
  const lastRow = Math.max(...widgets.map((w) => w.row + w.h))
  return { col: 0, row: lastRow }
}

// ---------------------------------------------------------------------------
// Add-widget picker dialog
// ---------------------------------------------------------------------------

interface AddWidgetDialogProps {
  open: boolean
  onOpenChange: (v: boolean) => void
  onAdd: (type: WidgetType) => void
}

function AddWidgetDialog({ open, onOpenChange, onAdd }: AddWidgetDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40">
        <div className="bg-card border rounded-lg shadow-lg w-full max-w-lg p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-base font-semibold">Add Widget</h2>
            <button
              onClick={() => onOpenChange(false)}
              className="text-muted-foreground hover:text-foreground"
              aria-label="Close"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3">
            {ALL_WIDGET_TYPES.map((type) => {
              const meta = WIDGET_REGISTRY[type]
              return (
                <button
                  key={type}
                  onClick={() => {
                    onAdd(type)
                    onOpenChange(false)
                  }}
                  className="text-left p-3 rounded-lg border hover:border-primary hover:bg-accent transition-colors"
                >
                  <div className="font-medium text-sm">{meta.label}</div>
                  <div className="text-[11px] text-muted-foreground mt-0.5">{meta.description}</div>
                </button>
              )
            })}
          </div>
        </div>
      </div>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Dashboard builder
// ---------------------------------------------------------------------------

interface DashboardBuilderProps {
  dashboard: Dashboard
  onSave: (updated: Partial<Dashboard> & { id: string }) => Promise<void>
  isSaving?: boolean
}

export default function DashboardBuilder({ dashboard, onSave, isSaving }: DashboardBuilderProps) {
  const [name, setName] = useState(dashboard.name)
  const [widgets, setWidgets] = useState<WidgetConfig[]>(dashboard.widgets ?? [])
  const [addOpen, setAddOpen] = useState(false)
  const [dirty, setDirty] = useState(false)

  const markDirty = useCallback(() => setDirty(true), [])

  const handleAddWidget = useCallback(
    (type: WidgetType) => {
      const meta = WIDGET_REGISTRY[type]
      const pos = nextPosition(widgets)
      const newWidget: WidgetConfig = {
        ...meta.defaultConfig,
        id: uid(),
        col: pos.col,
        row: pos.row,
      }
      setWidgets((prev) => [...prev, newWidget])
      markDirty()
    },
    [widgets, markDirty]
  )

  const handleRemoveWidget = useCallback((id: string) => {
    setWidgets((prev) => prev.filter((w) => w.id !== id))
    setDirty(true)
  }, [])

  const handleSave = async () => {
    await onSave({ id: dashboard.id, name, widgets })
    setDirty(false)
  }

  return (
    <div className="flex flex-col gap-4 h-full">
      {/* Toolbar */}
      <div className="flex items-center gap-3 flex-wrap">
        <Input
          value={name}
          onChange={(e) => {
            setName(e.target.value)
            markDirty()
          }}
          className="h-8 w-56 text-sm font-medium"
          aria-label="Dashboard name"
        />
        <div className="flex items-center gap-2 ml-auto">
          {dirty && (
            <span className="text-xs text-muted-foreground">Unsaved changes</span>
          )}
          <Button size="sm" variant="outline" onClick={() => setAddOpen(true)}>
            <Plus className="h-3.5 w-3.5 mr-1" />
            Add Widget
          </Button>
          <Button size="sm" onClick={handleSave} disabled={!dirty || isSaving}>
            <Save className="h-3.5 w-3.5 mr-1" />
            {isSaving ? "Saving…" : "Save"}
          </Button>
        </div>
      </div>

      {/* 12-column grid */}
      {widgets.length === 0 ? (
        <div className="flex-1 flex flex-col items-center justify-center border-2 border-dashed rounded-lg text-muted-foreground gap-3">
          <p className="text-sm">No widgets yet</p>
          <Button size="sm" variant="outline" onClick={() => setAddOpen(true)}>
            <Plus className="h-3.5 w-3.5 mr-1" />
            Add your first widget
          </Button>
        </div>
      ) : (
        <div
          className="grid grid-cols-12 gap-3 auto-rows-[120px] flex-1 content-start"
        >
          {widgets.map((w) => {
            const meta = WIDGET_REGISTRY[w.type]
            if (!meta) return null
            const { Component } = meta
            return (
              <div
                key={w.id}
                className="relative rounded-lg border bg-card overflow-hidden group"
                style={{
                  gridColumn: `span ${Math.min(w.w, 12)}`,
                  gridRow: `span ${Math.max(w.h, 1)}`,
                }}
              >
                {/* Widget header */}
                <div className="absolute top-0 left-0 right-0 flex items-center justify-between px-2 py-1 z-10 bg-card/80 backdrop-blur-sm border-b">
                  <span className="text-[11px] font-medium truncate">{w.title}</span>
                  <button
                    onClick={() => handleRemoveWidget(w.id)}
                    className="opacity-0 group-hover:opacity-100 transition-opacity text-muted-foreground hover:text-destructive ml-2"
                    aria-label="Remove widget"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>

                {/* Widget content */}
                <div className="absolute inset-0 pt-7">
                  <Component config={w} />
                </div>
              </div>
            )
          })}
        </div>
      )}

      {/* Add widget picker */}
      {addOpen && (
        <AddWidgetDialog
          open={addOpen}
          onOpenChange={setAddOpen}
          onAdd={handleAddWidget}
        />
      )}
    </div>
  )
}
