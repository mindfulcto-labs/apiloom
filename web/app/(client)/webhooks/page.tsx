"use client"

import { useState, useCallback } from "react"
import { useRouter } from "next/navigation"
import { formatDistanceToNow } from "date-fns"
import { toast } from "sonner"
import {
  Plus,
  Trash2,
  Copy,
  Check,
  AlertTriangle,
  AlertCircle,
  Webhook,
  Loader2,
  Play,
  CheckCircle,
  XCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Card, CardContent } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  useWebhookEndpoints,
  useCreateWebhookEndpoint,
  useDeleteWebhookEndpoint,
} from "@/lib/api/hooks"

// ---------------------------------------------------------------------------
// Webhook test result type
// ---------------------------------------------------------------------------

interface WebhookTestResult {
  delivered: boolean
  status_code: number
  response_ms: number
  error_msg?: string
}

async function testWebhook(id: string): Promise<WebhookTestResult> {
  const res = await fetch(`/api/v1/portal/webhooks/${id}/test`, {
    method: "POST",
    credentials: "include",
  })
  if (!res.ok) throw new Error(`Test failed: ${res.statusText}`)
  return res.json()
}
import { WEBHOOK_EVENT_TYPES } from "@/lib/api/types"
import type { ClientWebhookEndpoint } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// One-time secret display dialog (pattern from keys/page.tsx)
// ---------------------------------------------------------------------------

function SecretDisplayDialog({
  endpoint,
  onClose,
}: {
  endpoint: ClientWebhookEndpoint | null
  onClose: () => void
}) {
  const [copied, setCopied] = useState(false)

  const handleCopy = useCallback(async () => {
    if (!endpoint?.secret) return
    await navigator.clipboard.writeText(endpoint.secret)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }, [endpoint?.secret])

  return (
    <Dialog open={!!endpoint} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Webhook Signing Secret</DialogTitle>
          <DialogDescription>
            Copy this secret now. It will not be shown again.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <Input
              readOnly
              value={endpoint?.secret ?? ""}
              className="font-mono text-xs"
            />
            <Button size="sm" variant="outline" onClick={handleCopy}>
              {copied ? (
                <Check className="size-4 text-emerald-500" />
              ) : (
                <Copy className="size-4" />
              )}
            </Button>
          </div>
          <div className="flex items-start gap-2 rounded-md border border-destructive/30 bg-destructive/5 p-3">
            <AlertTriangle className="size-4 text-destructive shrink-0 mt-0.5" />
            <p className="text-xs text-destructive">
              This secret will not be shown again. Use it to verify webhook
              signatures (HMAC-SHA256).
            </p>
          </div>
        </div>
        <DialogFooter>
          <Button onClick={onClose}>Done</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Delete confirm dialog
// ---------------------------------------------------------------------------

function DeleteConfirmDialog({
  open,
  onConfirm,
  onCancel,
  isPending,
}: {
  open: boolean
  onConfirm: () => void
  onCancel: () => void
  isPending?: boolean
}) {
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onCancel()}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Delete Endpoint</DialogTitle>
          <DialogDescription>
            This will permanently remove the webhook endpoint and all its
            delivery history. Any events sent to this URL will stop.
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
          <Button
            variant="destructive"
            onClick={onConfirm}
            disabled={isPending}
          >
            {isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              "Delete"
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Create endpoint dialog
// ---------------------------------------------------------------------------

function CreateEndpointDialog({
  open,
  onOpenChange,
  onCreate,
  isPending,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreate: (url: string, events: string[], description: string) => void
  isPending?: boolean
}) {
  const [url, setUrl] = useState("")
  const [description, setDescription] = useState("")
  const [selectedEvents, setSelectedEvents] = useState<Set<string>>(new Set())

  function handleToggleEvent(event: string) {
    setSelectedEvents((prev) => {
      const next = new Set(prev)
      if (next.has(event)) {
        next.delete(event)
      } else {
        next.add(event)
      }
      return next
    })
  }

  function handleToggleAll() {
    if (selectedEvents.size === WEBHOOK_EVENT_TYPES.length) {
      setSelectedEvents(new Set())
    } else {
      setSelectedEvents(new Set(WEBHOOK_EVENT_TYPES))
    }
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!url.trim() || selectedEvents.size === 0) return
    onCreate(url.trim(), Array.from(selectedEvents), description.trim())
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Register Webhook Endpoint</DialogTitle>
          <DialogDescription>
            Receive real-time notifications when events occur.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="webhook-url">URL</Label>
            <Input
              id="webhook-url"
              type="url"
              required
              placeholder="https://example.com/webhook"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="webhook-desc">Description (optional)</Label>
            <Input
              id="webhook-desc"
              placeholder="What this endpoint is used for"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <Label>Event Types</Label>
              <button
                type="button"
                onClick={handleToggleAll}
                className="text-xs text-primary hover:underline"
              >
                {selectedEvents.size === WEBHOOK_EVENT_TYPES.length
                  ? "Deselect All"
                  : "Select All"}
              </button>
            </div>
            <div className="max-h-48 overflow-y-auto rounded-md border border-border p-2 space-y-1">
              {WEBHOOK_EVENT_TYPES.map((event) => (
                <label
                  key={event}
                  className="flex items-center gap-2 rounded px-2 py-1.5 text-sm hover:bg-muted cursor-pointer"
                >
                  <input
                    type="checkbox"
                    checked={selectedEvents.has(event)}
                    onChange={() => handleToggleEvent(event)}
                    className="size-3.5 rounded border-border"
                  />
                  <span className="font-mono text-xs">{event}</span>
                </label>
              ))}
            </div>
            {selectedEvents.size === 0 && (
              <p className="text-xs text-muted-foreground">
                Select at least one event type.
              </p>
            )}
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              disabled={
                !url.trim() || selectedEvents.size === 0 || isPending
              }
            >
              {isPending ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                "Create Endpoint"
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Endpoint card
// ---------------------------------------------------------------------------

function EndpointCard({
  endpoint,
  onDelete,
  onClick,
}: {
  endpoint: ClientWebhookEndpoint
  onDelete: (id: string) => void
  onClick: (id: string) => void
}) {
  const [testing, setTesting] = useState(false)
  const [testResult, setTestResult] = useState<WebhookTestResult | null>(null)

  async function handleTest(e: React.MouseEvent) {
    e.stopPropagation()
    setTesting(true)
    setTestResult(null)
    try {
      const result = await testWebhook(endpoint.id)
      setTestResult(result)
    } catch (err) {
      setTestResult({
        delivered: false,
        status_code: 0,
        response_ms: 0,
        error_msg: err instanceof Error ? err.message : "Unknown error",
      })
    } finally {
      setTesting(false)
    }
  }

  return (
    <Card
      className="cursor-pointer transition-colors hover:bg-muted/30"
      onClick={() => onClick(endpoint.id)}
    >
      <CardContent className="flex items-center justify-between p-4">
        <div className="flex items-center gap-4 min-w-0">
          <div className="min-w-0 space-y-1">
            <div className="flex items-center gap-2">
              <code className="text-sm font-mono truncate max-w-[260px]">
                {endpoint.url}
              </code>
              <span
                className={`inline-block h-2 w-2 rounded-full shrink-0 ${
                  endpoint.active ? "bg-emerald-500" : "bg-red-500"
                }`}
              />
            </div>
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <Badge variant="secondary" className="text-[10px]">
                {endpoint.events.length} event
                {endpoint.events.length !== 1 ? "s" : ""}
              </Badge>
              <span>
                Created{" "}
                {formatDistanceToNow(new Date(endpoint.created_at), {
                  addSuffix: true,
                })}
              </span>
              {testResult && (
                <span className="flex items-center gap-1">
                  {testResult.delivered ? (
                    <CheckCircle className="size-3 text-emerald-500" />
                  ) : (
                    <XCircle className="size-3 text-destructive" />
                  )}
                  <span
                    className={
                      testResult.delivered
                        ? "text-emerald-600"
                        : "text-destructive"
                    }
                  >
                    {testResult.delivered
                      ? `Delivered (${testResult.status_code}) in ${testResult.response_ms}ms`
                      : `Failed: ${testResult.error_msg ?? "unknown error"}`}
                  </span>
                </span>
              )}
            </div>
          </div>
        </div>
        <div className="flex items-center gap-1 shrink-0">
          <Button
            size="sm"
            variant="outline"
            className="h-7 gap-1 text-xs"
            disabled={testing}
            onClick={handleTest}
          >
            {testing ? (
              <Loader2 className="size-3 animate-spin" />
            ) : (
              <Play className="size-3" />
            )}
            Test
          </Button>
          <Button
            size="sm"
            variant="ghost"
            className="text-muted-foreground hover:text-destructive"
            onClick={(e) => {
              e.stopPropagation()
              onDelete(endpoint.id)
            }}
          >
            <Trash2 className="size-4" />
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------------------------------------------------------------------------
// Webhooks page
// ---------------------------------------------------------------------------

export default function WebhooksPage() {
  const router = useRouter()
  const { data, isLoading, error } = useWebhookEndpoints()
  const createMutation = useCreateWebhookEndpoint()
  const deleteMutation = useDeleteWebhookEndpoint()

  const endpoints = data?.data ?? []

  const [showCreate, setShowCreate] = useState(false)
  const [newEndpoint, setNewEndpoint] = useState<ClientWebhookEndpoint | null>(
    null
  )
  const [deleteId, setDeleteId] = useState<string | null>(null)

  function handleCreate(
    url: string,
    events: string[],
    description: string
  ) {
    createMutation.mutate(
      { url, events, description },
      {
        onSuccess: (ep) => {
          setShowCreate(false)
          setNewEndpoint(ep)
          toast.success("Webhook endpoint created")
        },
        onError: (err) => {
          toast.error(`Failed to create endpoint: ${err.message}`)
        },
      }
    )
  }

  function handleDelete() {
    if (!deleteId) return
    deleteMutation.mutate(deleteId, {
      onSuccess: () => {
        setDeleteId(null)
        toast.success("Webhook endpoint deleted")
      },
      onError: (err) => {
        toast.error(`Failed to delete endpoint: ${err.message}`)
      },
    })
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center gap-3 py-24">
        <AlertCircle className="size-8 text-destructive" />
        <p className="text-sm text-muted-foreground">
          Failed to load webhook endpoints. Please try again later.
        </p>
        <p className="text-xs text-muted-foreground font-mono">
          {error.message}
        </p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Webhooks
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Manage webhook endpoints for event notifications
          </p>
        </div>
        <Button onClick={() => setShowCreate(true)}>
          <Plus className="size-4 mr-1.5" />
          Register Endpoint
        </Button>
      </div>

      {/* Endpoint list */}
      {endpoints.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <Webhook className="size-10 text-muted-foreground" />
            <div className="text-center space-y-1">
              <p className="text-sm font-medium text-foreground">
                No webhook endpoints
              </p>
              <p className="text-sm text-muted-foreground">
                Register an endpoint to receive real-time event notifications.
              </p>
            </div>
            <Button onClick={() => setShowCreate(true)}>
              Register Endpoint
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-3">
          {endpoints.map((ep) => (
            <EndpointCard
              key={ep.id}
              endpoint={ep}
              onDelete={(id) => setDeleteId(id)}
              onClick={(id) => router.push(`/webhooks/${id}`)}
            />
          ))}
        </div>
      )}

      {/* Create dialog */}
      <CreateEndpointDialog
        open={showCreate}
        onOpenChange={setShowCreate}
        onCreate={handleCreate}
        isPending={createMutation.isPending}
      />

      {/* Secret display (one-time) */}
      <SecretDisplayDialog
        endpoint={newEndpoint}
        onClose={() => setNewEndpoint(null)}
      />

      {/* Delete confirm */}
      <DeleteConfirmDialog
        open={!!deleteId}
        onConfirm={handleDelete}
        onCancel={() => setDeleteId(null)}
        isPending={deleteMutation.isPending}
      />
    </div>
  )
}
