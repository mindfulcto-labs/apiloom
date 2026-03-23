"use client"

import * as React from "react"
import { Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { toast } from "sonner"

const TRUST_LEVELS = ["untrusted", "basic", "elevated", "admin"] as const
type TrustLevel = (typeof TRUST_LEVELS)[number]

interface PolicyFormProps {
  onSubmit: () => void
}

export function PolicyForm({ onSubmit }: PolicyFormProps) {
  const [callerID, setCallerID] = React.useState("")
  const [targetID, setTargetID] = React.useState("")
  const [minTrustLevel, setMinTrustLevel] = React.useState<TrustLevel>("basic")
  const [capabilities, setCapabilities] = React.useState("")
  const [loading, setLoading] = React.useState(false)
  const [errors, setErrors] = React.useState<Record<string, string>>({})

  const validate = (): boolean => {
    const newErrors: Record<string, string> = {}
    const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
    if (!uuidRegex.test(callerID)) newErrors.callerID = "Must be a valid UUID"
    if (!uuidRegex.test(targetID)) newErrors.targetID = "Must be a valid UUID"
    setErrors(newErrors)
    return Object.keys(newErrors).length === 0
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!validate()) return
    setLoading(true)
    try {
      const allowed = capabilities.trim()
        ? capabilities.split(",").map((s) => s.trim()).filter(Boolean)
        : null

      const res = await fetch("/api/proxy?url=/api/v1/a2a/policies", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Organization-ID": "00000000-0000-0000-0000-000000000001",
        },
        body: JSON.stringify({
          caller_id: callerID,
          target_id: targetID,
          min_trust_level: minTrustLevel,
          allowed_capabilities: allowed,
        }),
      })

      if (!res.ok) {
        const err = await res.json().catch(() => ({ detail: "Unknown error" }))
        toast.error(err.detail ?? "Failed to create policy")
        return
      }

      toast.success("Trust policy created")
      setCallerID("")
      setTargetID("")
      setMinTrustLevel("basic")
      setCapabilities("")
      onSubmit()
    } catch {
      toast.error("Network error")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-sm">Add Trust Policy</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="text-xs text-muted-foreground">Caller Agent ID (UUID)</label>
            <Input
              value={callerID}
              onChange={(e) => setCallerID(e.target.value)}
              placeholder="11111111-..."
              className="mt-1 font-mono text-xs"
            />
            {errors.callerID && <p className="text-red-500 text-xs mt-1">{errors.callerID}</p>}
          </div>

          <div>
            <label className="text-xs text-muted-foreground">Target Agent ID (UUID)</label>
            <Input
              value={targetID}
              onChange={(e) => setTargetID(e.target.value)}
              placeholder="22222222-..."
              className="mt-1 font-mono text-xs"
            />
            {errors.targetID && <p className="text-red-500 text-xs mt-1">{errors.targetID}</p>}
          </div>

          <div>
            <label className="text-xs text-muted-foreground">Minimum Trust Level</label>
            <Select value={minTrustLevel} onValueChange={(v) => setMinTrustLevel(v as TrustLevel)}>
              <SelectTrigger className="mt-1">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {TRUST_LEVELS.map((level) => (
                  <SelectItem key={level} value={level}>
                    <span className="capitalize">{level}</span>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div>
            <label className="text-xs text-muted-foreground">
              Allowed Capabilities (comma-separated, empty = all)
            </label>
            <Input
              value={capabilities}
              onChange={(e) => setCapabilities(e.target.value)}
              placeholder="search, execute, read"
              className="mt-1 text-xs"
            />
          </div>

          <Button type="submit" size="sm" className="w-full" disabled={loading}>
            {loading && <Loader2 className="h-3 w-3 mr-2 animate-spin" />}
            Create Policy
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
