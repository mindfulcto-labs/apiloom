"use client"

import * as React from "react"
import { Upload, FileText, AlertTriangle, Check, Loader2 } from "lucide-react"
import { toast } from "sonner"

import type {
  ImportPreviewResponse,
  ImportRouteSpec,
  ImportBackendSpec,
} from "@/lib/api/types"
import { useImportPreview, useImportApply } from "@/lib/api/hooks"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Checkbox } from "@/components/ui/checkbox"
import { Label } from "@/components/ui/label"

// ---------------------------------------------------------------------------
// Import Wizard — 3-step dialog for OpenAPI import
// ---------------------------------------------------------------------------

type Step = "upload" | "preview" | "confirm"

interface ImportWizardProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ImportWizard({ open, onOpenChange }: ImportWizardProps) {
  const [step, setStep] = React.useState<Step>("upload")
  const [file, setFile] = React.useState<File | null>(null)
  const [prefix, setPrefix] = React.useState("")
  const [preview, setPreview] = React.useState<ImportPreviewResponse | null>(null)
  const [selectedRoutes, setSelectedRoutes] = React.useState<Set<number>>(new Set())
  const [selectedBackends, setSelectedBackends] = React.useState<Set<number>>(new Set())

  const previewMutation = useImportPreview()
  const applyMutation = useImportApply()

  // Reset state when dialog closes
  React.useEffect(() => {
    if (!open) {
      setStep("upload")
      setFile(null)
      setPrefix("")
      setPreview(null)
      setSelectedRoutes(new Set())
      setSelectedBackends(new Set())
    }
  }, [open])

  // --- Step 1: Upload ---

  function handleFileSelect(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0]
    if (f) setFile(f)
  }

  function handleDrop(e: React.DragEvent) {
    e.preventDefault()
    const f = e.dataTransfer.files[0]
    if (f) setFile(f)
  }

  function handleUpload() {
    if (!file) return
    previewMutation.mutate(
      { file, prefix: prefix || undefined },
      {
        onSuccess: (data) => {
          setPreview(data)
          // Select all by default
          setSelectedRoutes(new Set(data.routes.map((_, i) => i)))
          setSelectedBackends(new Set(data.backends.map((_, i) => i)))
          setStep("preview")
        },
        onError: (err) => {
          toast.error(err.detail || "Failed to parse spec")
        },
      }
    )
  }

  // --- Step 2: Preview ---

  function toggleRoute(idx: number) {
    setSelectedRoutes((prev) => {
      const next = new Set(prev)
      if (next.has(idx)) next.delete(idx)
      else next.add(idx)
      return next
    })
  }

  function toggleBackend(idx: number) {
    setSelectedBackends((prev) => {
      const next = new Set(prev)
      if (next.has(idx)) next.delete(idx)
      else next.add(idx)
      return next
    })
  }

  function selectAllRoutes() {
    if (!preview) return
    setSelectedRoutes(new Set(preview.routes.map((_, i) => i)))
  }

  function deselectAllRoutes() {
    setSelectedRoutes(new Set())
  }

  function handleConfirm() {
    setStep("confirm")
  }

  // --- Step 3: Apply ---

  function handleApply() {
    if (!preview) return

    const routes: ImportRouteSpec[] = preview.routes.filter((_, i) => selectedRoutes.has(i))
    const backends: ImportBackendSpec[] = preview.backends.filter((_, i) => selectedBackends.has(i))

    applyMutation.mutate(
      { routes, backends, prefix: prefix || undefined },
      {
        onSuccess: (data) => {
          toast.success(
            `Imported ${data.created} resource(s)` +
              (data.skipped > 0 ? ` (${data.skipped} already existed)` : "")
          )
          onOpenChange(false)
        },
        onError: (err) => {
          toast.error(err.detail || "Import failed")
        },
      }
    )
  }

  // --- Helpers ---

  function extractRouteInfo(route: ImportRouteSpec) {
    const cfg = route.config as Record<string, unknown>
    return {
      method: (cfg.method as string) || "?",
      endpoint: (cfg.endpoint as string) || "?",
    }
  }

  function extractBackendUrl(backend: ImportBackendSpec) {
    const cfg = backend.config as Record<string, unknown>
    return (cfg.url as string) || "?"
  }

  const totalSelected = selectedRoutes.size + selectedBackends.size

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Upload className="h-5 w-5 text-primary" />
            Import OpenAPI Spec
          </DialogTitle>
          <DialogDescription>
            {step === "upload" && "Upload an OpenAPI 3.x specification file to import routes and backends."}
            {step === "preview" && "Review the parsed routes and backends. Uncheck any you do not want to import."}
            {step === "confirm" && "Confirm import. Selected resources will be created in the gateway."}
          </DialogDescription>
        </DialogHeader>

        {/* Step 1: Upload */}
        {step === "upload" && (
          <div className="space-y-4">
            <div
              className="flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-border p-8 transition-colors hover:border-primary/50"
              onDragOver={(e) => e.preventDefault()}
              onDrop={handleDrop}
            >
              {file ? (
                <>
                  <FileText className="h-8 w-8 text-primary" />
                  <p className="text-sm font-medium">{file.name}</p>
                  <p className="text-xs text-muted-foreground">
                    {(file.size / 1024).toFixed(1)} KB
                  </p>
                </>
              ) : (
                <>
                  <Upload className="h-8 w-8 text-muted-foreground" />
                  <p className="text-sm text-muted-foreground">
                    Drag and drop a .yaml, .yml, or .json file here
                  </p>
                </>
              )}
              <label
                htmlFor="import-file-input"
                className="inline-flex h-8 cursor-pointer items-center rounded-md border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
              >
                Browse Files
              </label>
              <input
                id="import-file-input"
                type="file"
                accept=".yaml,.yml,.json"
                className="hidden"
                onChange={handleFileSelect}
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="import-prefix">Route name prefix (optional)</Label>
              <Input
                id="import-prefix"
                placeholder='e.g., "payments-"'
                value={prefix}
                onChange={(e) => setPrefix(e.target.value)}
              />
            </div>

            <div className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button
                onClick={handleUpload}
                disabled={!file || previewMutation.isPending}
              >
                {previewMutation.isPending ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    Parsing...
                  </>
                ) : (
                  "Parse Spec"
                )}
              </Button>
            </div>
          </div>
        )}

        {/* Step 2: Preview */}
        {step === "preview" && preview && (
          <div className="space-y-4">
            {/* Warnings */}
            {preview.warnings && preview.warnings.length > 0 && (
              <div className="flex items-start gap-2 rounded-lg border border-yellow-200 bg-yellow-50 p-3 dark:border-yellow-900 dark:bg-yellow-950/30">
                <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-yellow-600 dark:text-yellow-500" />
                <div className="space-y-1 text-sm text-yellow-800 dark:text-yellow-200">
                  {preview.warnings.map((w, i) => (
                    <p key={i}>{w}</p>
                  ))}
                </div>
              </div>
            )}

            {/* Backends */}
            {preview.backends.length > 0 && (
              <div className="space-y-2">
                <h4 className="text-sm font-medium">
                  Backends ({selectedBackends.size}/{preview.backends.length})
                </h4>
                <div className="max-h-32 overflow-y-auto rounded-lg border border-border">
                  {preview.backends.map((b, i) => (
                    <div
                      key={i}
                      className="flex items-center gap-3 border-b border-border px-3 py-2 last:border-0"
                    >
                      <Checkbox
                        checked={selectedBackends.has(i)}
                        onCheckedChange={() => toggleBackend(i)}
                      />
                      <span className="text-sm font-medium">{b.name}</span>
                      <span className="text-xs text-muted-foreground">
                        {extractBackendUrl(b)}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* Routes */}
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <h4 className="text-sm font-medium">
                  Routes ({selectedRoutes.size}/{preview.routes.length})
                </h4>
                <div className="flex gap-2">
                  <button
                    type="button"
                    className="text-xs text-primary hover:underline"
                    onClick={selectAllRoutes}
                  >
                    Select All
                  </button>
                  <button
                    type="button"
                    className="text-xs text-muted-foreground hover:underline"
                    onClick={deselectAllRoutes}
                  >
                    Deselect All
                  </button>
                </div>
              </div>
              <div className="max-h-64 overflow-y-auto rounded-lg border border-border">
                {preview.routes.map((r, i) => {
                  const { method, endpoint } = extractRouteInfo(r)
                  return (
                    <div
                      key={i}
                      className="flex items-center gap-3 border-b border-border px-3 py-2 last:border-0"
                    >
                      <Checkbox
                        checked={selectedRoutes.has(i)}
                        onCheckedChange={() => toggleRoute(i)}
                      />
                      <Badge variant="outline" className="font-mono text-xs">
                        {method}
                      </Badge>
                      <span className="text-sm font-mono text-muted-foreground">
                        {endpoint}
                      </span>
                      <span className="ml-auto text-xs text-muted-foreground">
                        {r.name}
                      </span>
                    </div>
                  )
                })}
              </div>
            </div>

            <div className="flex justify-between">
              <Button variant="outline" onClick={() => setStep("upload")}>
                Back
              </Button>
              <Button onClick={handleConfirm} disabled={totalSelected === 0}>
                Continue ({totalSelected} selected)
              </Button>
            </div>
          </div>
        )}

        {/* Step 3: Confirm */}
        {step === "confirm" && preview && (
          <div className="space-y-4">
            <div className="rounded-lg border border-border p-4 space-y-2">
              <div className="flex items-center gap-2">
                <Check className="h-4 w-4 text-primary" />
                <span className="text-sm font-medium">
                  {selectedRoutes.size} route(s) to import
                </span>
              </div>
              <div className="flex items-center gap-2">
                <Check className="h-4 w-4 text-primary" />
                <span className="text-sm font-medium">
                  {selectedBackends.size} backend(s) to import
                </span>
              </div>
              {prefix && (
                <p className="text-xs text-muted-foreground">
                  Route name prefix: &ldquo;{prefix}&rdquo;
                </p>
              )}
            </div>

            {applyMutation.isError && (
              <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                {applyMutation.error?.detail || "Import failed"}
              </div>
            )}

            <div className="flex justify-between">
              <Button variant="outline" onClick={() => setStep("preview")}>
                Back
              </Button>
              <Button onClick={handleApply} disabled={applyMutation.isPending}>
                {applyMutation.isPending ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    Importing...
                  </>
                ) : (
                  "Import"
                )}
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
