"use client"

import { useState, useCallback } from "react"
import Link from "next/link"
import { formatDistanceToNow } from "date-fns"
import {
  KeyRound,
  RotateCw,
  Ban,
  Copy,
  Check,
  AlertTriangle,
  Plus,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { MOCK_PUBLISHED_APIS, useClientStore } from "@/lib/api/mock-catalog"
import { ScopeSelector } from "@/components/client/scope-selector"
import type { ClientAPIKey } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// One-time key display dialog
// ---------------------------------------------------------------------------

function KeyDisplayDialog({
  keyData,
  onClose,
}: {
  keyData: ClientAPIKey | null
  onClose: () => void
}) {
  const [copied, setCopied] = useState(false)

  const handleCopy = useCallback(async () => {
    if (!keyData?.full_key) return
    await navigator.clipboard.writeText(keyData.full_key)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }, [keyData?.full_key])

  return (
    <Dialog open={!!keyData} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Your New API Key</DialogTitle>
          <DialogDescription>
            Copy this key now. It will not be shown again.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          {keyData?.type === "production" && (
            <div className="flex items-start gap-2 rounded-md border border-amber-500/30 bg-amber-500/5 p-3">
              <AlertTriangle className="size-4 text-amber-500 shrink-0 mt-0.5" />
              <p className="text-xs text-amber-500">
                Production keys have higher rate limits. Keep this key secure
                and never expose it in client-side code.
              </p>
            </div>
          )}
          <div className="flex items-center gap-2">
            <Input
              readOnly
              value={keyData?.full_key ?? ""}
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
              This key will not be shown again. Store it securely.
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
// Confirm dialog
// ---------------------------------------------------------------------------

function ConfirmDialog({
  open,
  title,
  description,
  confirmLabel,
  onConfirm,
  onCancel,
  variant = "destructive",
}: {
  open: boolean
  title: string
  description: string
  confirmLabel: string
  onConfirm: () => void
  onCancel: () => void
  variant?: "destructive" | "default"
}) {
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onCancel()}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
          <Button
            variant={variant === "destructive" ? "destructive" : "default"}
            onClick={onConfirm}
          >
            {confirmLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Key row component
// ---------------------------------------------------------------------------

function KeyRow({
  keyItem,
  onRotate,
  onRevoke,
}: {
  keyItem: ClientAPIKey
  onRotate: (id: string) => void
  onRevoke: (id: string) => void
}) {
  return (
    <div className="flex items-center justify-between py-3 px-4 border-b border-border last:border-b-0">
      <div className="flex items-center gap-4 min-w-0">
        <code className="text-xs font-mono text-foreground truncate">
          {keyItem.key_prefix}
        </code>
        <Badge
          variant={keyItem.type === "test" ? "info" : "warning"}
          className="shrink-0"
        >
          {keyItem.type}
        </Badge>
        {keyItem.permissions && keyItem.permissions.length > 0 && (
          <Badge variant="outline" className="shrink-0 text-xs">
            {keyItem.permissions.length} scope{keyItem.permissions.length !== 1 ? "s" : ""}
          </Badge>
        )}
        {keyItem.is_active ? (
          <span className="flex items-center gap-1.5 text-xs">
            <span className="inline-block h-2 w-2 rounded-full bg-emerald-500" />
            Active
          </span>
        ) : (
          <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <span className="inline-block h-2 w-2 rounded-full bg-red-500" />
            Revoked
          </span>
        )}
      </div>
      <div className="flex items-center gap-3 shrink-0">
        <span className="text-xs text-muted-foreground hidden sm:inline">
          {formatDistanceToNow(new Date(keyItem.created_at), {
            addSuffix: true,
          })}
        </span>
        {keyItem.is_active && (
          <>
            <Button
              size="sm"
              variant="outline"
              onClick={() => onRotate(keyItem.id)}
            >
              <RotateCw className="size-3.5 mr-1" />
              Rotate
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="text-destructive hover:text-destructive"
              onClick={() => onRevoke(keyItem.id)}
            >
              <Ban className="size-3.5 mr-1" />
              Revoke
            </Button>
          </>
        )}
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Keys page
// ---------------------------------------------------------------------------

export default function KeysPage() {
  const clientKeys = useClientStore((s) => s.clientKeys)
  const subscriptions = useClientStore((s) => s.subscriptions)
  const generateKey = useClientStore((s) => s.generateKey)
  const rotateKey = useClientStore((s) => s.rotateKey)
  const revokeKey = useClientStore((s) => s.revokeKey)

  const [newKey, setNewKey] = useState<ClientAPIKey | null>(null)
  const [confirmAction, setConfirmAction] = useState<{
    type: "rotate" | "revoke"
    keyId: string
  } | null>(null)
  const [createDialog, setCreateDialog] = useState<{
    open: boolean
    type: "test" | "production"
  }>({ open: false, type: "test" })
  const [createScopes, setCreateScopes] = useState<string[]>([])
  const [showScopes, setShowScopes] = useState(false)

  const hasSubscriptions = subscriptions.some((s) => s.status === "active")
  const testKeys = clientKeys.filter((k) => k.type === "test")
  const prodKeys = clientKeys.filter((k) => k.type === "production")

  function openCreateDialog(type: "test" | "production") {
    setCreateDialog({ open: true, type })
    setCreateScopes([])
    setShowScopes(false)
  }

  function handleCreateKey() {
    const key = generateKey(createDialog.type)
    // Attach permissions to the key in the store
    if (createScopes.length > 0) {
      key.permissions = createScopes
    }
    setNewKey(key)
    setCreateDialog({ open: false, type: "test" })
  }

  function handleConfirm() {
    if (!confirmAction) return
    if (confirmAction.type === "rotate") {
      const key = rotateKey(confirmAction.keyId)
      if (key) setNewKey(key)
    } else {
      revokeKey(confirmAction.keyId)
    }
    setConfirmAction(null)
  }

  if (!hasSubscriptions) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            API Keys
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Manage your test and production keys
          </p>
        </div>
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <KeyRound className="size-10 text-muted-foreground" />
            <div className="text-center space-y-1">
              <p className="text-sm font-medium text-foreground">
                No subscriptions yet
              </p>
              <p className="text-sm text-muted-foreground">
                Subscribe to an API first to generate keys.
              </p>
            </div>
            <Link href="/catalog">
              <Button>Browse API Catalog</Button>
            </Link>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          API Keys
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Manage your test and production keys
        </p>
      </div>

      {/* Test keys section */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between pb-3">
          <CardTitle className="text-base">Test Keys</CardTitle>
          <Button size="sm" onClick={() => openCreateDialog("test")}>
            <Plus className="size-3.5 mr-1" />
            Generate Test Key
          </Button>
        </CardHeader>
        <CardContent className="p-0">
          {testKeys.length === 0 ? (
            <div className="py-8 text-center text-sm text-muted-foreground">
              No test keys yet. Generate one to start testing.
            </div>
          ) : (
            testKeys.map((k) => (
              <KeyRow
                key={k.id}
                keyItem={k}
                onRotate={(id) =>
                  setConfirmAction({ type: "rotate", keyId: id })
                }
                onRevoke={(id) =>
                  setConfirmAction({ type: "revoke", keyId: id })
                }
              />
            ))
          )}
        </CardContent>
      </Card>

      {/* Production keys section */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between pb-3">
          <CardTitle className="text-base">Production Keys</CardTitle>
          <Button size="sm" onClick={() => openCreateDialog("production")}>
            <Plus className="size-3.5 mr-1" />
            Generate Production Key
          </Button>
        </CardHeader>
        <CardContent className="p-0">
          {prodKeys.length === 0 ? (
            <div className="py-8 text-center text-sm text-muted-foreground">
              No production keys yet.
            </div>
          ) : (
            prodKeys.map((k) => (
              <KeyRow
                key={k.id}
                keyItem={k}
                onRotate={(id) =>
                  setConfirmAction({ type: "rotate", keyId: id })
                }
                onRevoke={(id) =>
                  setConfirmAction({ type: "revoke", keyId: id })
                }
              />
            ))
          )}
        </CardContent>
      </Card>

      {/* One-time key display */}
      <KeyDisplayDialog keyData={newKey} onClose={() => setNewKey(null)} />

      {/* Key creation dialog */}
      <Dialog
        open={createDialog.open}
        onOpenChange={(open) => {
          if (!open) setCreateDialog({ open: false, type: "test" })
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>
              Create {createDialog.type === "test" ? "Test" : "Production"} Key
            </DialogTitle>
            <DialogDescription>
              {createDialog.type === "production"
                ? "Production keys have higher rate limits. Keep them secure."
                : "Test keys are for development and testing purposes."}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4">
            <div className="flex items-center gap-2">
              <span className="text-sm text-muted-foreground">Type:</span>
              <Badge
                variant={createDialog.type === "test" ? "info" : "warning"}
              >
                {createDialog.type}
              </Badge>
            </div>

            <div>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="text-xs px-0 text-muted-foreground hover:text-foreground"
                onClick={() => setShowScopes(!showScopes)}
              >
                {showScopes ? "Hide" : "Restrict"} Permissions
                {createScopes.length > 0 && ` (${createScopes.length})`}
              </Button>
              {showScopes && (
                <div className="mt-2">
                  <ScopeSelector
                    apis={MOCK_PUBLISHED_APIS}
                    value={createScopes}
                    onChange={setCreateScopes}
                  />
                </div>
              )}
            </div>
          </div>

          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setCreateDialog({ open: false, type: "test" })}
            >
              Cancel
            </Button>
            <Button onClick={handleCreateKey}>Create Key</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Confirm dialog */}
      {confirmAction && (
        <ConfirmDialog
          open
          title={
            confirmAction.type === "rotate" ? "Rotate Key" : "Revoke Key"
          }
          description={
            confirmAction.type === "rotate"
              ? "This will deactivate the current key and generate a new one. Any services using the old key will stop working."
              : "This will permanently deactivate this key. Any services using it will stop working immediately."
          }
          confirmLabel={
            confirmAction.type === "rotate" ? "Rotate" : "Revoke"
          }
          onConfirm={handleConfirm}
          onCancel={() => setConfirmAction(null)}
        />
      )}
    </div>
  )
}
